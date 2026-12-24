package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/theopenbee/openbee/internal/api"
	"github.com/theopenbee/openbee/internal/infra/auth"
	"github.com/theopenbee/openbee/internal/routes"
	"go.uber.org/zap"

	ai "github.com/theopenbee/openbee/internal/ai"
	"github.com/theopenbee/openbee/internal/ai/pluginengine"
	"github.com/theopenbee/openbee/internal/domain/bee"
	"github.com/theopenbee/openbee/internal/domain/command"
	"github.com/theopenbee/openbee/internal/domain/enginecfg"
	"github.com/theopenbee/openbee/internal/domain/env"
	"github.com/theopenbee/openbee/internal/domain/execution"
	"github.com/theopenbee/openbee/internal/domain/localchat"
	"github.com/theopenbee/openbee/internal/domain/msgingest"
	"github.com/theopenbee/openbee/internal/domain/observation"
	"github.com/theopenbee/openbee/internal/domain/pluginmgr"
	"github.com/theopenbee/openbee/internal/domain/session"
	"github.com/theopenbee/openbee/internal/domain/storage"
	"github.com/theopenbee/openbee/internal/domain/task"
	"github.com/theopenbee/openbee/internal/domain/uiaction"
	"github.com/theopenbee/openbee/internal/domain/worker"
	"github.com/theopenbee/openbee/internal/infra/buildinfo"
	"github.com/theopenbee/openbee/internal/infra/config"
	"github.com/theopenbee/openbee/internal/infra/logger"
	"github.com/theopenbee/openbee/internal/infra/media"
	"github.com/theopenbee/openbee/internal/infra/model"
	"github.com/theopenbee/openbee/internal/infra/store"
	"github.com/theopenbee/openbee/internal/platform"
	"github.com/theopenbee/openbee/internal/platform/local"
	"github.com/theopenbee/openbee/internal/plugin"
	"github.com/theopenbee/openbee/internal/plugin/catalog"
	"github.com/theopenbee/openbee/internal/rpc"
	"github.com/theopenbee/openbee/internal/tokenstat"
	"github.com/theopenbee/openbee/internal/webui"
)

const phaseEvery = 2 * time.Second

// App holds all wired-up components and runs the server.
type App struct {
	db        *sql.DB
	server    *routes.Server
	localHub  *local.SSEHub
	runners   []func(ctx context.Context)
	plugins   *pluginmgr.Manager
	addr      string
	ln        net.Listener
	ctx       context.Context
	cancel    context.CancelFunc
}

// Run starts all goroutines, waits for a signal, then shuts down gracefully.
func (a *App) Run() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := a.Serve(ctx); err != nil {
		logger.Error("server error", zap.Error(err))
	}
}

func (a *App) Serve(ctx context.Context) error {
	for _, r := range a.runners {
		go r(a.ctx)
	}

	serverErr := make(chan error, 1)
	go func() {
		logger.Info("OpenBee Core starting", zap.String("addr", a.addr))
		if err := a.server.Serve(a.ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	var err error
	select {
	case <-ctx.Done():
		logger.Info("Shutting down...")
	case err = <-serverErr:
	}
	a.shutdown()
	return err
}

func (a *App) shutdown() {
	a.cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()
	a.localHub.Close()
	if err := a.server.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown error", zap.Error(err))
	}
	if err := a.plugins.Wait(shutdownCtx); err != nil {
		logger.Warn("timed out waiting for plugin channels to stop")
	}
	if err := pluginengine.Wait(shutdownCtx); err != nil {
		logger.Warn("timed out waiting for engine processes to stop")
	}

	a.db.Close()
}

// BuildApp wires all components together. Returns a ready-to-run App.
func BuildApp(cfg config.Config) (*App, error) {
	ln, err := net.Listen("tcp", serverAddr(cfg))
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	a, err := buildApp(ctx, cfg)
	if err != nil {
		cancel()
		ln.Close()
		return nil, err
	}
	a.ln, a.ctx, a.cancel = ln, ctx, cancel
	return a, nil
}

func serverAddr(cfg config.Config) string {
	return fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
}

func buildApp(ctx context.Context, cfg config.Config) (*App, error) {
	if !cfg.Server.Debug {
		gin.SetMode(gin.ReleaseMode)
	}

	db, s, err := buildStores(cfg.Database)
	if err != nil {
		return nil, err
	}

	os.Setenv("OPENBEE_URL", cfg.Bee.RPCBaseURL) //nolint:errcheck
	for _, msg := range cfg.Bee.LegacyWarnings() {
		logger.Warn(msg)
	}

	sendersByPlatform := platform.NewSenderRegistry()
	pluginMgr, err := buildPluginManager(cfg, s, sendersByPlatform)
	if err != nil {
		return nil, err
	}
	pluginMgr.LoadEngines(ctx)
	pluginMgr.LoadAvatars(ctx)
	engineCfg := enginecfg.NewStore(selectedEngine(s.systemConfigStore, cfg.Bee.Engine.Default), cfg.Bee.Engine.Default, pluginMgr.EnabledEngineIDs)

	envSvc, err := env.NewService(s.envConfigStore, cfg.Server.EnvSecret)
	if err != nil {
		return nil, fmt.Errorf("init env service: %w", err)
	}
	mgr := buildWorkerManager(cfg.Bee, s, pluginMgr, engineCfg, envSvc)

	dispatchCh := make(chan task.DispatchTask, 128)

	failureNotifier := task.NewPlatformFailureNotifier(s.msgStore, sendersByPlatform)
	localMediaRoot, err := config.LocalUploadsDir()
	if err != nil {
		logger.Warn("local chat media disabled: cannot resolve uploads dir", zap.Error(err))
	}

	// Local platform — always enabled, separate gateway with short debounce
	localHub := local.NewSSEHub()
	localPub := local.NewEventPublisher(localHub)
	execSvc := execution.New(s.execStore, s.taskStore, pluginMgr)
	phases := local.NewPhaseTracker(localPub, execSvc.Phase, phaseEvery)
	taskObserver := localTaskObserver{pub: localPub, phases: phases}
	localReceiver := local.NewLocalReceiver(64)
	legacyChat := local.NewLegacySession(s.sessionStore, localMediaRoot)
	rawLocalSender := local.NewLocalSender(localPub, localMediaRoot)
	localSender := store.NewLoggingPlatformSenderAdapter(rawLocalSender, s.outboundMsgStore, local.PlatformID)
	sendersByPlatform.Set(local.PlatformID, localSender)
	handoff := localchat.NewHandoff(s.msgStore, s.taskStore, localSender, localPub)

	showsUI := func(id string) bool {
		sender, ok := sendersByPlatform.Get(id)
		return ok && platform.SendsUI(sender)
	}
	feeder, sched := buildBee(cfg.Bee, s, dispatchCh, failureNotifier, pluginMgr, engineCfg, envSvc, localMediaRoot, handoff, taskObserver, showsUI)

	mgr.SetBotNameSource(pluginMgr.BotNameList)
	mgr.SetAvatarSource(pluginMgr)
	mgr.SetStatusObserver(func(id string, status model.WorkerStatus) {
		localPub.WorkerStatus(id, string(status))
	})

	disp := buildDispatcher(s, mgr, dispatchCh, failureNotifier, engineCfg, taskObserver, showsUI)
	beeBusy := command.NewBeeBusyChecker(s.msgStore, s.execStore)
	workerBusy := command.NewWorkerBusyChecker(s.execStore, s.taskStore)
	engineCmdHandler := command.NewEngineCommandHandler(s.workerStore, s.systemConfigStore, sendersByPlatform, mgr, beeBusy, workerBusy, engineCfg)
	clearSvc := session.NewClearService(session.ClearServiceDeps{
		Sessions:      s.sessionStore,
		Tasks:         s.taskStore,
		ExecStopper:   mgr,
		ExecFinalizer: s.execStore,
		Dispatcher:    disp,
		TaskCanceller: disp,
		RunningExecs:  s.execStore,
		EngineCfg:     engineCfg,
	})
	clearCmdHandler := command.NewClearCommandHandler(s.workerStore, clearSvc, sendersByPlatform, s.execStore)
	stopCmdHandler := command.NewStopCommandHandler(feeder, s.msgStore, s.workerStore, clearSvc, sendersByPlatform)
	statusCmdHandler := command.NewStatusCommandHandler(command.StatusCommandDeps{
		Sessions:     s.sessionStore,
		Tasks:        s.taskStore,
		Workers:      s.workerStore,
		Senders:      sendersByPlatform,
		EngineCfg:    engineCfg,
		RunningExecs: s.execStore,
	})
	listCmdHandler := command.NewListCommandHandler(s.workerStore, sendersByPlatform)
	cancelCmdHandler := command.NewCancelCommandHandler(s.taskStore, clearSvc, s.workerStore, sendersByPlatform)
	unknownCmdHandler := command.NewUnknownCommandHandler(sendersByPlatform)
	cmdChain := msgingest.ChainHandlers(engineCmdHandler, clearCmdHandler, stopCmdHandler, statusCmdHandler, listCmdHandler, cancelCmdHandler, unknownCmdHandler)
	ingest := msgingest.New(s.msgStore, cfg.Bee.MessageDebounce, cmdChain)
	localIngest := msgingest.New(s.msgStore, 100*time.Millisecond, cmdChain, msgingest.WithCommandHistory())

	workerChats := localchat.NewChatCleanup(s.localChatStore, clearSvc, s.taskStore)
	beeRPCSrv := rpc.NewBeeServer(s.workerStore, mgr, s.taskStore, s.msgStore, s.outboundMsgStore, sendersByPlatform, clearSvc, s.execStore, s.constraintStore, s.sessionStore, s.observationStore, handoff, workerChats)

	if err := legacyChat.Restore(context.Background(), s.userStore.AdminID); err != nil {
		logger.Error("restore legacy local chat", zap.Error(err))
	}

	// Synchronous startup recovery — must run before goroutines start
	feeder.RecoverFeeding(context.Background())
	sched.RecoverRunning(context.Background())
	if n, err := s.execStore.ResetRunningExecutions(context.Background()); err != nil {
		logger.Error("recover running executions", zap.Error(err))
	} else if n > 0 {
		logger.Info("reset orphaned executions", zap.Int64("count", n))
	}

	storageSvc := buildStorage(cfg.Database, localMediaRoot, s.systemConfigStore)
	tokenSyncer := tokenstat.NewSyncer(db, s.tokenStatsStore, pluginMgr)
	reconciler := task.NewReconciler(s.taskStore, s.execStore, 0)
	runners := []func(ctx context.Context){
		func(ctx context.Context) { ingest.Run(ctx) },
		func(ctx context.Context) { localIngest.Run(ctx) },
		func(ctx context.Context) {
			if err := localReceiver.Start(ctx, localIngest.Dispatch); err != nil {
				logger.Error("local receiver error", zap.Error(err))
			}
		},
		func(ctx context.Context) { feeder.Run(ctx) },
		func(ctx context.Context) { sched.Run(ctx) },
		func(ctx context.Context) { disp.Run(ctx) },
		func(ctx context.Context) { reconciler.Run(ctx) },
		func(ctx context.Context) {
			<-ctx.Done()
			phases.Close()
		},
		func(ctx context.Context) { tokenSyncer.Run(ctx) },
		func(ctx context.Context) { observation.NewPruner(s.observationStore).Run(ctx) },
		func(ctx context.Context) { storageSvc.Run(ctx) },
	}
	runners = append(runners, func(ctx context.Context) {
		pluginMgr.Start(ctx, ingest.Dispatch, ingest.SetPlatformBotNames)
	})

	localChatHandler := api.NewLocalChatHandler(api.LocalChatDeps{
		Receiver:   localReceiver,
		Hub:        localHub,
		Publisher:  localPub,
		Messages:   s.msgStore,
		Outbound:   s.outboundMsgStore,
		Chats:      s.localChatStore,
		Workers:    s.workerStore,
		Clear:      clearSvc,
		Executions: s.execStore,
		MediaRoot:  localMediaRoot,
	})

	srv, err := buildAPIServer(cfg.Server, cfg.Bee.RPC, s, mgr, beeRPCSrv, localChatHandler, workerChats, legacyChat.Claim, cfg.Language, envSvc, engineCfg, pluginMgr, storageSvc, execSvc)
	if err != nil {
		return nil, fmt.Errorf("building API server: %w", err)
	}
	return &App{db: db, server: srv, localHub: localHub, runners: runners, plugins: pluginMgr, addr: serverAddr(cfg)}, nil
}

// appStores groups all store instances for passing to sub-builders.
// Named appStores (not stores) to avoid collision with the store package.
type appStores struct {
	workerStore       *store.WorkerStore
	envConfigStore    *store.EnvConfigStore
	systemConfigStore *store.SystemConfigStore
	execStore         *store.ExecutionStore
	msgStore          *store.MessageStore
	taskStore         *store.TaskStore
	sessionStore      *store.SessionStore
	outboundMsgStore  *store.OutboundMessageStore
	constraintStore   *store.ConstraintStore
	tokenStatsStore   *store.TokenStatsStore
	userStore         *store.UserStore
	pluginSettings    *store.PluginSettingsStore
	localChatStore    *store.LocalChatStore
	observationStore  *store.ObservationStore
}

func buildStores(cfg config.DatabaseConfig) (*sql.DB, appStores, error) {
	db, err := store.InitDB(cfg.Path)
	if err != nil {
		return nil, appStores{}, fmt.Errorf("init database: %w", err)
	}
	return db, appStores{
		workerStore:       store.NewWorkerStore(db),
		envConfigStore:    store.NewEnvConfigStore(db),
		systemConfigStore: store.NewSystemConfigStore(db),
		execStore:         store.NewExecutionStore(db, config.DefaultLogsDir()),
		msgStore:          store.NewMessageStore(db),
		taskStore:         store.NewTaskStore(db),
		sessionStore:      store.NewSessionStore(db),
		outboundMsgStore:  store.NewOutboundMessageStore(db),
		constraintStore:   store.NewConstraintStore(db),
		tokenStatsStore:   store.NewTokenStatsStore(db),
		userStore:         store.NewUserStore(db),
		pluginSettings:    store.NewPluginSettingsStore(db),
		localChatStore:    store.NewLocalChatStore(db),
		observationStore:  store.NewObservationStore(db),
	}, nil
}

func selectedEngine(sysStore *store.SystemConfigStore, configDefault string) string {
	row, found, err := sysStore.Get(context.Background(), model.SystemConfigKeyDefaultEngine)
	if err != nil {
		logger.Warn("failed to load default engine from DB, falling back to config", zap.Error(err))
		return configDefault
	}
	if !found {
		return configDefault
	}
	return row.Value
}

func buildWorkerManager(bc config.BeeConfig, s appStores, engines ai.EngineSource, engineCfg *enginecfg.Store, envSvc *env.Service) *worker.Manager {
	return worker.NewManager(config.DefaultWorkerBaseDir(), bc, s.workerStore, s.execStore, engines, engineCfg, envSvc, s.systemConfigStore)
}

func buildBee(cfg config.BeeConfig, s appStores, dispatchCh chan task.DispatchTask,
	failureNotifier bee.FailureNotifier, engines ai.EngineSource, engineCfg *enginecfg.Store, envSvc *env.Service, localMediaRoot string, handoff *localchat.Handoff, runObserver bee.RunObserver, showsUI func(string) bool) (*bee.Feeder, *task.Scheduler) {
	dynamic := ai.NewDynamicAdapter(engines, engineCfg)
	beeProcess := bee.NewBeeProcess(cfg, dynamic, envSvc, s.systemConfigStore, engineCfg)
	feeder := bee.NewFeeder(s.msgStore, s.taskStore, s.sessionStore, s.execStore, beeProcess, config.DefaultBeeWorkDir(), cfg, engineCfg,
		bee.WithFailureNotifier(failureNotifier),
		bee.WithWorkerDispatch(s.workerStore),
		bee.WithLocalMediaRoot(localMediaRoot),
		bee.WithHandoff(handoff),
		bee.WithRunObserver(runObserver),
		bee.WithUIChats(showsUI))
	sched := task.NewScheduler(s.taskStore, dispatchCh, bee.PollInterval)
	return feeder, sched
}

func buildDispatcher(
	s appStores,
	mgr *worker.Manager,
	dispatchCh chan task.DispatchTask,
	failureNotifier task.FailureNotifier,
	engineCfg *enginecfg.Store,
	observer task.TaskObserver,
	showsUI func(string) bool,
) *task.TaskDispatcher {
	return task.New(mgr, s.taskStore, s.sessionStore, s.execStore, dispatchCh, engineCfg,
		task.WithFailureNotifier(failureNotifier),
		task.WithWorkerLookup(s.workerStore),
		task.WithTaskObserver(observer),
		task.WithStopSettler(mgr),
		task.WithUIChats(showsUI),
	)
}

type localTaskObserver struct {
	pub    *local.EventPublisher
	phases *local.PhaseTracker
}

func (o localTaskObserver) TaskStateChanged(t task.DispatchTask, state string, queuedAhead int, executionID string) {
	o.pub.TaskState(t.SessionKey, t.TaskID, t.WorkerID, state, queuedAhead, executionID)
	o.phases.Track(t.SessionKey, t.TaskID, state, executionID)
}

func (o localTaskObserver) BeeRunStateChanged(sessionKey, executionID string, status model.ExecutionStatus) {
	o.pub.TaskState(sessionKey, executionID, "", string(status), 0, executionID)
	o.phases.Track(sessionKey, executionID, string(status), executionID)
}

func buildAPIServer(serverCfg config.ServerConfig, rpcCfg config.RPCConfig, s appStores, mgr *worker.Manager, beeRPCSrv *rpc.Server, localChat *api.LocalChatHandler, workerChats api.WorkerChatCleaner, claimLegacyChat func(ctx context.Context, userID string) error, language string, envSvc *env.Service, engineCfg *enginecfg.Store, plugins *pluginmgr.Manager, storageSvc *storage.Service, execSvc *execution.Service) (*routes.Server, error) {
	secret := serverCfg.Auth.JWTSecret
	jwtSvc := auth.NewJWTService(secret, serverCfg.Auth.AccessTokenTTL, serverCfg.Auth.RefreshTokenTTL)
	rateLimiter := auth.NewLoginRateLimiter(5, time.Minute)
	authHandler := auth.NewAuthHandler(s.userStore, jwtSvc, rateLimiter)
	authMiddleware := auth.AuthMiddleware(jwtSvc, s.userStore)
	rpcAuthMiddleware := rpc.JWTAuthMiddleware(rpcCfg.TokenSecret)

	return routes.NewServer(routes.ServerParams{
		Workers:           api.NewWorkerHandler(s.workerStore, mgr, workerChats, language),
		Config:            api.NewConfigHandler(language, plugins),
		LocalChat:         localChat,
		Auth:              authHandler,
		Envs:              api.NewEnvHandler(envSvc),
		SystemConfigs:     api.NewSystemConfigHandler(s.systemConfigStore, mgr, engineCfg),
		Storage:           api.NewStorageHandler(storageSvc),
		Setup:             api.NewSetupHandler(s.userStore, jwtSvc, claimLegacyChat),
		Onboarding:        api.NewOnboardingHandler(s.systemConfigStore, plugins),
		Plugins:           api.NewPluginHandler(plugins),
		Avatars:           api.NewAvatarHandler(plugins),
		Version:           api.NewVersionHandler(buildinfo.Version, buildinfo.Bundled),
		Executions:        api.NewExecutionHandler(execSvc),
		BeeRPC:            beeRPCSrv,
		RPCAuthMiddleware: rpcAuthMiddleware,
		StaticFS:          webui.DistFS,
		AuthMiddleware:    authMiddleware,
		PluginsAuth:       auth.PluginsAuth(jwtSvc, s.userStore, rpcCfg.TokenSecret),
	})
}

func buildStorage(dbCfg config.DatabaseConfig, chatUploads string, configs *store.SystemConfigStore) *storage.Service {
	home, err := config.OpenbeeHomeDir()
	if err != nil {
		logger.Warn("storage usage limited: cannot resolve openbee home", zap.Error(err))
	}
	dbPath, err := filepath.Abs(dbCfg.Path)
	if err != nil {
		dbPath = dbCfg.Path
	}
	return storage.New(storage.Paths{
		Home:          home,
		ExecutionLogs: config.DefaultLogsDir(),
		ChannelMedia:  media.NewService().InboundDir(),
		ChatUploads:   chatUploads,
		Workers:       config.DefaultWorkerBaseDir(),
		Plugins:       plugin.DefaultDir(),
		Database:      dbPath,
	}, configs)
}

func buildPluginManager(cfg config.Config, s appStores, senders *platform.SenderRegistry) (*pluginmgr.Manager, error) {
	codec, err := pluginmgr.NewCodec(cfg.Server.EnvSecret, !cfg.Server.EnvSecretGenerated)
	if err != nil {
		return nil, fmt.Errorf("init plugin settings codec: %w", err)
	}
	runtime := plugin.NewRuntimeResolver()
	runtime.OnInstall = func(version, dir string) {
		logger.Info("no usable bun or node found, installing bun for plugins", zap.String("version", version), zap.String("dir", dir))
	}
	registry := plugin.OpenRegistry(plugin.DefaultDir())
	home, _ := os.UserHomeDir()
	return pluginmgr.New(pluginmgr.Deps{
		Registry:  registry,
		Installer: &plugin.Installer{Registry: registry, Runtime: runtime, Run: plugin.ExecRunner},
		Store:     s.pluginSettings,
		Codec:     codec,
		Senders:   senders,
		WrapSender: func(id string, sender platform.PlatformSenderAdapter) platform.PlatformSenderAdapter {
			return store.NewLoggingPlatformSenderAdapter(sender, s.outboundMsgStore, id)
		},
		Factory: pluginmgr.PluginChannelFactory(runtime, media.NewService(), s.taskStore, uiaction.New(s.outboundMsgStore, s.workerStore), s.observationStore, cfg.Language),
		EngineFactory: func(spec pluginengine.Spec) pluginmgr.EngineRunner {
			spec.Runtime = runtime
			return pluginengine.New(spec)
		},
		StateDir: func(id string) string {
			return filepath.Join(home, ".openbee", "."+id)
		},
		WorkerNameTaken: func(name string) (bool, error) {
			return s.workerStore.ExistsByName(name, "")
		},
		Catalog: catalog.NewClient(catalog.Options{
			CachePath: filepath.Join(plugin.DefaultDir(), "catalog.json"),
			Override:  os.Getenv("OPENBEE_PLUGIN_CATALOG"),
		}),
		Version: buildinfo.Version,
		SetupCommand: func(ctx context.Context, man plugin.Manifest, lang string) (*exec.Cmd, error) {
			return plugin.SetupCommand(ctx, runtime, man, lang)
		},
		Language: cfg.Language,
	}), nil
}
