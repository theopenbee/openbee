package rpc

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"

	ai "github.com/theopenbee/openbee/internal/ai"
	"github.com/theopenbee/openbee/internal/domain/command"
	"github.com/theopenbee/openbee/internal/domain/delivery"
	"github.com/theopenbee/openbee/internal/domain/localchat"
	"github.com/theopenbee/openbee/internal/domain/worker"
	"github.com/theopenbee/openbee/internal/infra/auth"
	"github.com/theopenbee/openbee/internal/infra/i18n"
	"github.com/theopenbee/openbee/internal/infra/model"
	"github.com/theopenbee/openbee/internal/infra/store"
	"github.com/theopenbee/openbee/internal/infra/utils"
	"github.com/theopenbee/openbee/internal/platform"
	"github.com/theopenbee/openbee/internal/platform/local"
	"github.com/theopenbee/openbee/internal/uiblock"
)

// CallTool is exported for testing only.
func (s *Server) CallTool(ctx context.Context, name string, args json.RawMessage) (any, error) {
	return s.beeCallTool(ctx, name, args)
}

// workerDisplayName returns the worker's configured name, falling back to the raw ID.
func (s *Server) workerDisplayName(workerID string) string {
	w, err := s.workerStore.GetByID(workerID)
	if err != nil {
		log.Debug("workerDisplayName: store lookup failed, falling back to ID", zap.String("workerID", workerID), zap.Error(err))
		return workerID
	}
	return w.Name
}

// checkWorkerScope enforces per-tool scope restrictions for worker tokens.
// Bee tokens carry no workerID and are always fully trusted — only worker tokens are scope-restricted.
func (s *Server) checkWorkerScope(ctx context.Context, toolName string) error {
	workerID, _ := ctx.Value(CtxWorkerIDKey).(string)
	if workerID == "" {
		return nil
	}
	requiredScope, ok := auth.WorkerToolScope(toolName)
	if !ok {
		return fmt.Errorf("permission denied: %s is not available to workers", toolName)
	}
	if requiredScope == "" {
		return nil
	}
	scopes, _ := ctx.Value(CtxScopesKey).([]string)
	if slices.Contains(scopes, requiredScope) {
		return nil
	}
	return fmt.Errorf("permission denied: scope %s required", requiredScope)
}

func (s *Server) beeCallTool(ctx context.Context, name string, args json.RawMessage) (any, error) {
	if err := s.checkWorkerScope(ctx, name); err != nil {
		return nil, err
	}
	switch name {
	case utils.ListWorkers:
		return s.toolListWorkers(ctx, args)
	case utils.GetWorker:
		return s.toolGetWorker(args)
	case utils.CreateWorker:
		return s.toolCreateWorker(args)
	case utils.UpdateWorker:
		return s.toolUpdateWorker(args)
	case utils.DeleteWorker:
		return s.toolDeleteWorker(ctx, args)
	case utils.ListEngines:
		return s.toolListEngines(ctx), nil
	case utils.ListModels:
		return s.toolListModels(ctx, args)
	case utils.CreateTask:
		return s.toolCreateTask(ctx, args)
	case utils.ListTasks:
		return s.toolListTasks(ctx, args)
	case utils.CancelTask:
		return s.toolCancelTask(ctx, args)
	case utils.SendMessage:
		return s.toolSendMessage(ctx, args)
	case utils.ClearSession:
		return s.toolClearSession(ctx, args)
	case utils.GetWorkerStatus:
		return s.toolGetWorkerStatus(ctx, args)
	case utils.GetSystemOverview:
		return s.toolGetSystemOverview(ctx)
	case utils.SaveConstraint:
		return s.toolSaveConstraint(args)
	case utils.GetConstraint:
		return s.toolGetConstraint(args)
	case utils.DeleteConstraint:
		return s.toolDeleteConstraint(args)
	case utils.ListSessionContexts:
		return s.toolListSessionContexts(ctx, args)
	case utils.ClearWorkerSession:
		return s.toolClearWorkerSession(ctx, args)
	case utils.ListMessages:
		return s.toolListMessages(ctx, args)
	case utils.ListOutboundMessages:
		return s.toolListOutboundMessages(ctx, args)
	case utils.ListObservations:
		return s.toolListObservations(ctx, args)
	case utils.ListObservedChats:
		return s.toolListObservedChats(ctx, args)
	default:
		return nil, fmt.Errorf("unknown tool: %s", name)
	}
}

const (
	ClearReasonActiveTasks     = "active_tasks"
	ClearReasonMultipleWorkers = "multiple_workers"
	ClearReasonNoContext       = "no_context"
)

type workerBrief struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Engine      string `json:"engine"`
}

type ActiveTaskSummary struct {
	TaskID      string `json:"task_id"`
	Instruction string `json:"instruction"`
	Status      string `json:"status"`
}

// buildActiveTasksConfirmation packages the shared confirmation payload that
// clear_session and clear_worker_session return when active tasks block the
// clear. extras are merged into the returned map (e.g. worker_id for the
// worker-scoped variant).
func buildActiveTasksConfirmation(tasks []model.Task, message string, extras map[string]any) map[string]any {
	summaries := make([]ActiveTaskSummary, 0, len(tasks))
	for _, t := range tasks {
		summaries = append(summaries, ActiveTaskSummary{
			TaskID:      t.ID,
			Instruction: t.Instruction,
			Status:      t.Status,
		})
	}
	out := map[string]any{
		"requires_confirmation": true,
		"reason":                ClearReasonActiveTasks,
		"running_tasks":         summaries,
		"message":               message,
	}
	for k, v := range extras {
		out[k] = v
	}
	return out
}

type LinkedWorkerSummary struct {
	WorkerID string `json:"worker_id"`
	Name     string `json:"name"`
}

func (s *Server) toolListWorkers(ctx context.Context, args json.RawMessage) (any, error) {
	var params struct {
		Name     string `json:"name"`
		ID       string `json:"id"`
		Page     int    `json:"page"`
		PageSize int    `json:"page_size"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid args: %w", err)
	}

	page, pageSize, offset := normalizePage(params.Page, params.PageSize, 200)

	filter := store.WorkerFilter{
		Name: params.Name,
		ID:   params.ID,
	}

	workers, total, err := s.workerStore.ListFiltered(ctx, filter, pageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("list workers: %w", err)
	}

	briefs := make([]workerBrief, 0, len(workers))
	for _, w := range workers {
		briefs = append(briefs, workerBrief{ID: w.ID, Name: w.Name, Description: w.Description, Engine: w.Engine})
	}

	return pagedResult(briefs, total, page, pageSize), nil
}

func (s *Server) toolGetWorker(args json.RawMessage) (any, error) {
	var params struct {
		WorkerID string `json:"worker_id"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid args: %w", err)
	}
	if params.WorkerID == "" {
		return nil, fmt.Errorf("worker_id is required")
	}
	w, err := s.workerStore.GetByID(params.WorkerID)
	if err != nil {
		return nil, fmt.Errorf("worker not found: %w", err)
	}
	return w, nil
}

func (s *Server) toolCreateWorker(args json.RawMessage) (any, error) {
	var params struct {
		Name             string            `json:"name"`
		Description      string            `json:"description"`
		Constraints      string            `json:"constraints"`
		WorkDir          string            `json:"work_dir"`
		Engine           string            `json:"engine"`
		PermissionScopes string            `json:"permission_scopes"`
		EngineArgs       map[string]string `json:"engine_args"`
		EngineModels     map[string]string `json:"engine_models"`
		EngineEfforts    map[string]string `json:"engine_efforts"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid args: %w", err)
	}
	if params.Name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if err := s.manager.ValidateEngine(params.Engine); err != nil {
		return nil, err
	}
	if err := auth.ValidatePermissionScopes(params.PermissionScopes); err != nil {
		return nil, err
	}
	var engineArgs string
	if len(params.EngineArgs) > 0 {
		if err := s.manager.ValidateEngineArgs(params.EngineArgs); err != nil {
			return nil, err
		}
		b, err := json.Marshal(params.EngineArgs)
		if err != nil {
			return nil, fmt.Errorf("encode engine_args: %w", err)
		}
		engineArgs = string(b)
	}
	w, err := s.manager.CreateWorker(worker.CreateWorkerParams{
		Name:             params.Name,
		Description:      params.Description,
		Constraints:      params.Constraints,
		WorkDir:          params.WorkDir,
		Engine:           params.Engine,
		PermissionScopes: params.PermissionScopes,
		EngineArgs:       engineArgs,
		EngineModels:     params.EngineModels,
		EngineEfforts:    params.EngineEfforts,
	})
	if err != nil {
		return nil, err
	}
	return w, nil
}

func (s *Server) toolUpdateWorker(args json.RawMessage) (any, error) {
	var params struct {
		WorkerID string `json:"worker_id"`
		worker.UpdateWorkerParams
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid args: %w", err)
	}
	if params.WorkerID == "" {
		return nil, fmt.Errorf("worker_id is required")
	}
	w, err := s.manager.UpdateWorker(params.WorkerID, params.UpdateWorkerParams)
	if err != nil {
		return nil, err
	}
	return w, nil
}

type engineSummary struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Default   bool   `json:"default"`
	BeeModel  string `json:"bee_model"`
	BeeEffort string `json:"bee_effort"`
}

func (s *Server) toolListEngines(ctx context.Context) []engineSummary {
	defaultEngine := s.manager.DefaultEngine()
	beeModels := s.manager.BeeModels(ctx)
	beeEfforts := s.manager.BeeEfforts(ctx)
	engines := s.manager.Engines()
	out := make([]engineSummary, 0, len(engines))
	for _, e := range engines {
		out = append(out, engineSummary{
			ID:        e.ID,
			Name:      engineName(e),
			Default:   e.ID == defaultEngine,
			BeeModel:  beeModels[e.ID],
			BeeEffort: beeEfforts[e.ID],
		})
	}
	return out
}

func engineName(e ai.EngineInfo) string {
	if name := e.Name["en"]; name != "" {
		return name
	}
	for _, lang := range slices.Sorted(maps.Keys(e.Name)) {
		if name := e.Name[lang]; name != "" {
			return name
		}
	}
	return e.ID
}

func (s *Server) toolListModels(ctx context.Context, args json.RawMessage) (any, error) {
	var params struct {
		Engine   string `json:"engine"`
		WorkerID string `json:"worker_id"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid args: %w", err)
	}
	if params.Engine == "" {
		return nil, fmt.Errorf("engine is required")
	}
	list, err := s.manager.EngineModels(ctx, params.Engine, params.WorkerID)
	if errors.Is(err, worker.ErrNotFound) {
		return nil, fmt.Errorf("worker %s not found", params.WorkerID)
	}
	if err != nil {
		return nil, fmt.Errorf("list %s models: %w", params.Engine, err)
	}
	return list, nil
}

func (s *Server) toolDeleteWorker(ctx context.Context, args json.RawMessage) (any, error) {
	var params struct {
		WorkerID      string `json:"worker_id"`
		DeleteWorkDir bool   `json:"delete_work_dir"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid args: %w", err)
	}
	if params.WorkerID == "" {
		return nil, fmt.Errorf("worker_id is required")
	}
	if err := s.deleteWorkerChats(ctx, params.WorkerID); err != nil {
		return nil, err
	}
	if err := s.manager.DeleteWorker(params.WorkerID, params.DeleteWorkDir); err != nil {
		return nil, err
	}
	return map[string]string{"status": "deleted"}, nil
}

func (s *Server) deleteWorkerChats(ctx context.Context, workerID string) error {
	if s.chats == nil {
		return nil
	}
	w, err := s.workerStore.GetByID(workerID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("get worker: %w", err)
	}
	if err := s.chats.DeleteWorkerChats(ctx, w); err != nil {
		return fmt.Errorf("delete worker chats: %w", err)
	}
	return nil
}

func (s *Server) toolCreateTask(ctx context.Context, args json.RawMessage) (any, error) {
	var params struct {
		MessageID   string `json:"message_id"`
		WorkerID    string `json:"worker_id"`
		Instruction string `json:"instruction"`
		Type        string `json:"type"`
		ScheduledAt *int64 `json:"scheduled_at"`
		CronExpr    string `json:"cron_expr"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid args: %w", err)
	}
	if params.MessageID == "" {
		return nil, fmt.Errorf("message_id is required")
	}
	if params.WorkerID == "" {
		return nil, fmt.Errorf("worker_id is required")
	}
	if params.Instruction == "" {
		return nil, fmt.Errorf("instruction is required")
	}
	switch params.Type {
	case model.TaskTypeImmediate, model.TaskTypeCountdown, model.TaskTypeScheduled:
	default:
		return nil, fmt.Errorf("type must be %s, %s, or %s",
			model.TaskTypeImmediate, model.TaskTypeCountdown, model.TaskTypeScheduled)
	}

	if _, err := s.workerStore.GetByID(params.WorkerID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("worker %q not found, call list_workers to get a valid worker_id", params.WorkerID)
		}
		return nil, fmt.Errorf("get worker: %w", err)
	}

	origin, err := s.messageStore.GetByID(ctx, params.MessageID)
	if err != nil {
		return nil, fmt.Errorf("get message: %w", err)
	}

	nowMS := time.Now().UnixMilli()

	switch params.Type {
	case model.TaskTypeCountdown:
		if params.ScheduledAt == nil {
			return nil, fmt.Errorf("scheduled_at is required for countdown tasks")
		}
		if *params.ScheduledAt < nowMS+5000 {
			return nil, fmt.Errorf("scheduled_at must be at least 5 seconds in the future")
		}
	case model.TaskTypeScheduled:
		if params.CronExpr == "" {
			return nil, fmt.Errorf("cron_expr is required for scheduled tasks")
		}
	}

	var nextRunAt *int64
	if params.Type == model.TaskTypeScheduled {
		sched, err := cron.ParseStandard(params.CronExpr)
		if err != nil {
			task := model.Task{
				MessageID:   params.MessageID,
				SessionKey:  origin.SessionKey,
				Platform:    origin.Platform,
				WorkerID:    params.WorkerID,
				Instruction: params.Instruction,
				Type:        params.Type,
				Status:      model.TaskStatusCancelled,
				CronExpr:    params.CronExpr,
				CreatedAt:   nowMS,
				UpdatedAt:   nowMS,
			}
			id, createErr := s.taskStore.Create(ctx, task)
			if createErr != nil {
				return nil, fmt.Errorf("create cancelled task: %w", createErr)
			}
			return map[string]string{"task_id": id, "status": "cancelled", "reason": "invalid cron_expr: " + err.Error()}, nil
		}
		next := sched.Next(time.Now()).UnixMilli()
		nextRunAt = &next
	}

	task := model.Task{
		MessageID:   params.MessageID,
		SessionKey:  origin.SessionKey,
		Platform:    origin.Platform,
		WorkerID:    params.WorkerID,
		Instruction: params.Instruction,
		Type:        params.Type,
		Status:      model.TaskStatusPending,
		ScheduledAt: params.ScheduledAt,
		CronExpr:    params.CronExpr,
		NextRunAt:   nextRunAt,
		CreatedAt:   nowMS,
		UpdatedAt:   nowMS,
	}

	if s.handoff != nil && localchat.Applies(origin.Platform, origin.SessionKey) {
		id, err := s.handoff.Create(ctx, task)
		if err != nil {
			return nil, fmt.Errorf("create task: %w", err)
		}
		return map[string]string{
			"task_id":         id,
			"status":          "pending",
			"conversation_id": local.WorkerConversationID(params.WorkerID),
		}, nil
	}

	id, err := s.taskStore.Create(ctx, task)
	if err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}
	result := map[string]string{"task_id": id, "status": "pending"}
	if task.Type != model.TaskTypeImmediate {
		task.ID = id
		if s.sendTimedTaskNotice(ctx, params.MessageID, task) {
			result["confirmation"] = "sent"
		}
	}
	return result, nil
}

func (s *Server) sendTimedTaskNotice(ctx context.Context, messageID string, t model.Task) bool {
	sender, out, err := s.delivery.Resolve(ctx, delivery.Target{MessageID: messageID})
	if err != nil {
		log.Warn("timed task notice: resolve target", zap.String("taskID", t.ID), zap.Error(err))
		return false
	}
	out.SourceType = store.SourceTypeSystem
	out.Content, out.Buttons = command.TimedTaskNotice(t, s.workerDisplayName(t.WorkerID))
	if err := sender.Send(ctx, out); err != nil {
		log.Warn("timed task notice: send", zap.String("taskID", t.ID), zap.Error(err))
		return false
	}
	return true
}

type taskWithExecutions struct {
	model.Task
	Executions []model.WorkerExecution `json:"executions"`
}

func (s *Server) toolListTasks(ctx context.Context, args json.RawMessage) (any, error) {
	var params struct {
		TaskID         string `json:"task_id"`
		MessageID      string `json:"message_id"`
		SessionKey     string `json:"session_key"`
		WorkerID       string `json:"worker_id"`
		Status         string `json:"status"`
		Type           string `json:"type"`
		Page           int    `json:"page"`
		PageSize       int    `json:"page_size"`
		ExecutionLimit *int   `json:"execution_limit"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid args: %w", err)
	}
	if params.TaskID != "" && (params.MessageID != "" || params.SessionKey != "" || params.WorkerID != "") {
		return nil, fmt.Errorf("task_id cannot be combined with message_id, session_key, or worker_id")
	}
	if params.MessageID != "" && params.SessionKey != "" {
		return nil, fmt.Errorf("message_id and session_key are mutually exclusive")
	}
	if params.TaskID == "" && params.MessageID == "" && params.SessionKey == "" && params.WorkerID == "" {
		return nil, fmt.Errorf("at least one of task_id, message_id, session_key, or worker_id is required")
	}

	page, pageSize, offset := normalizePage(params.Page, params.PageSize, maxTaskPageSize)

	filter := store.TaskFilter{
		TaskID:     params.TaskID,
		MessageID:  params.MessageID,
		SessionKey: params.SessionKey,
		WorkerID:   params.WorkerID,
		Status:     params.Status,
		Type:       params.Type,
		Limit:      pageSize,
		Offset:     offset,

		IncludeWorkerChats: local.IsBeeSessionKey(params.SessionKey),
	}
	var (
		total       int
		tasks       []model.Task
		execsByTask map[string][]model.WorkerExecution
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		t, err := s.taskStore.CountTasks(gctx, filter)
		if err != nil {
			return fmt.Errorf("count tasks: %w", err)
		}
		total = t
		return nil
	})
	g.Go(func() error {
		ts, err := s.taskStore.List(gctx, filter)
		if err != nil {
			return fmt.Errorf("list tasks: %w", err)
		}
		tasks = ts
		if len(ts) == 0 {
			return nil
		}
		executionLimit, err := normalizeTaskExecutionLimit(params.ExecutionLimit, len(ts))
		if err != nil {
			return err
		}
		taskIDs := make([]string, 0, len(ts))
		for _, t := range ts {
			taskIDs = append(taskIDs, t.ID)
		}
		em, err := s.executionStore.ListByTaskIDs(gctx, taskIDs, executionLimit)
		if err != nil {
			return fmt.Errorf("list executions for tasks: %w", err)
		}
		execsByTask = em
		return nil
	})
	if err := g.Wait(); err != nil {
		return nil, err
	}
	if tasks == nil {
		tasks = []model.Task{}
	}
	out := make([]taskWithExecutions, 0, len(tasks))
	for _, t := range tasks {
		out = append(out, taskWithExecutions{Task: t, Executions: execsByTask[t.ID]})
	}
	return pagedResult(out, total, page, pageSize), nil
}

func (s *Server) toolCancelTask(ctx context.Context, args json.RawMessage) (any, error) {
	var params struct {
		TaskID string `json:"task_id"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid args: %w", err)
	}
	if params.TaskID == "" {
		return nil, fmt.Errorf("task_id is required")
	}
	if err := s.clearSvc.CancelTask(ctx, params.TaskID); err != nil {
		return nil, fmt.Errorf("cancel task: %w", err)
	}
	return map[string]string{"task_id": params.TaskID, "status": "cancelled"}, nil
}

func (s *Server) toolSendMessage(ctx context.Context, args json.RawMessage) (any, error) {
	var params struct {
		MessageID  string   `json:"message_id"`
		SessionKey string   `json:"session_key"`
		Content    string   `json:"content"`
		MediaPath  string   `json:"media_path"`
		Options    []string `json:"options"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid args: %w", err)
	}
	if params.MessageID == "" && params.SessionKey == "" {
		return nil, fmt.Errorf("message_id or session_key is required")
	}
	if params.MessageID != "" && params.SessionKey != "" {
		return nil, fmt.Errorf("message_id and session_key are mutually exclusive")
	}
	if params.Content == "" && params.MediaPath == "" {
		return nil, fmt.Errorf("at least one of 'content' or 'media_path' must be provided")
	}
	if err := validateOptions(params.Options, params.Content); err != nil {
		return nil, err
	}
	content, err := uiblock.Normalize(params.Content)
	if err != nil {
		return nil, err
	}
	params.Content = content

	sourceType := store.SourceTypeBee
	sourceID := ""
	executionID, _ := ctx.Value(CtxExecutionIDKey).(string)
	if workerID, _ := ctx.Value(CtxWorkerIDKey).(string); workerID != "" {
		sourceType = store.SourceTypeWorker
		sourceID = workerID
	}

	sender, base, err := s.delivery.Resolve(ctx, delivery.Target{MessageID: params.MessageID, SessionKey: params.SessionKey})
	if err != nil {
		return nil, err
	}
	base.SourceType = sourceType
	base.SourceID = sourceID
	base.ExecutionID = executionID

	if !platform.SendsUI(sender) {
		params.Content = uiblock.Markdown(params.Content, i18n.M.Runtime.UIBlock.Labels())
	}

	if sourceType == store.SourceTypeWorker && params.Content != "" && base.ReplyTo.Platform != local.PlatformID {
		params.Content = s.workerDisplayName(sourceID) + "\n" + params.Content
	}

	var buttons []platform.Button
	if len(params.Options) > 0 {
		if platform.SendsButtons(sender) {
			buttons = s.optionButtons(sourceID, base.ReplyTo.SessionKey, params.Options)
		} else {
			params.Content = appendOptionList(params.Content, params.Options)
		}
	}

	if platform.SendsTextWithMedia(sender) && params.Content != "" && params.MediaPath != "" {
		outbound := base
		outbound.Content = params.Content
		outbound.MediaPath = params.MediaPath
		outbound.Buttons = buttons
		if err := sender.Send(ctx, outbound); err != nil {
			return nil, fmt.Errorf("send message: %w", err)
		}
		return map[string]string{"status": "sent"}, nil
	}

	if params.Content != "" {
		outbound := base
		outbound.Content = params.Content
		outbound.Buttons = buttons
		if err := sender.Send(ctx, outbound); err != nil {
			return nil, fmt.Errorf("send text message: %w", err)
		}
	}

	if params.MediaPath != "" {
		outbound := base
		outbound.MediaPath = params.MediaPath
		if err := sender.Send(ctx, outbound); err != nil {
			return nil, fmt.Errorf("send media message: %w", err)
		}
	}

	return map[string]string{"status": "sent"}, nil
}

func (s *Server) toolClearSession(ctx context.Context, args json.RawMessage) (any, error) {
	var params struct {
		SessionKey string `json:"session_key"`
		Force      bool   `json:"force"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid args: %w", err)
	}
	if params.SessionKey == "" {
		return nil, fmt.Errorf("session_key is required")
	}

	// Multi-worker safety net is RPC-specific — IM users can't easily span
	// multiple workers in a single chat, so /clear doesn't gate on it.
	if !params.Force {
		if linked, err := s.linkedWorkersForSession(ctx, params.SessionKey); err != nil {
			return nil, err
		} else if len(linked) > 1 {
			return map[string]any{
				"requires_confirmation": true,
				"reason":                ClearReasonMultipleWorkers,
				"worker_count":          len(linked),
				"linked_workers":        linked,
				"message":               fmt.Sprintf(i18n.M.Runtime.RPC.ClearSessionConfirm, len(linked)),
			}, nil
		}
	}

	preview, err := s.clearSvc.EvaluateClearSession(ctx, params.SessionKey)
	if err != nil {
		return nil, err
	}
	if !params.Force {
		if len(preview.Agents) == 0 && len(preview.ActiveTasks) == 0 {
			return map[string]any{
				"cleared": false,
				"reason":  ClearReasonNoContext,
			}, nil
		}
		if len(preview.ActiveTasks) > 0 {
			return buildActiveTasksConfirmation(
				preview.ActiveTasks,
				fmt.Sprintf(i18n.M.Runtime.RPC.ClearSessionTasksConfirm, len(preview.ActiveTasks)),
				nil,
			), nil
		}
	}

	result, err := s.clearSvc.ClearSession(ctx, params.SessionKey, preview)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"cancelled_tasks": result.CancelledTasks,
		"cleared":         true,
	}, nil
}

// linkedWorkersForSession returns the unique workers whose session contexts
// would be cleared by ClearSession (scoped to the active engine).
func (s *Server) linkedWorkersForSession(ctx context.Context, sessionKey string) ([]LinkedWorkerSummary, error) {
	agents, err := s.sessionStore.ListSessionContexts(ctx, sessionKey)
	if err != nil {
		return nil, fmt.Errorf("list session contexts: %w", err)
	}
	var workers []LinkedWorkerSummary
	seen := make(map[string]struct{})
	for _, a := range agents {
		if a.AgentType != store.WorkerAgentType {
			continue
		}
		if _, exists := seen[a.AgentID]; exists {
			continue
		}
		seen[a.AgentID] = struct{}{}
		workers = append(workers, LinkedWorkerSummary{WorkerID: a.AgentID, Name: a.Name})
	}
	return workers, nil
}

func (s *Server) toolGetWorkerStatus(ctx context.Context, args json.RawMessage) (any, error) {
	var p struct {
		WorkerID string `json:"worker_id"`
	}
	if err := json.Unmarshal(args, &p); err != nil {
		return nil, fmt.Errorf("invalid args: %w", err)
	}
	if p.WorkerID == "" {
		return nil, fmt.Errorf("worker_id is required")
	}

	type workerRes struct {
		w   model.Worker
		err error
	}
	type execRes struct {
		exec *model.WorkerExecution
		err  error
	}
	type pendingRes struct {
		count int
		err   error
	}
	wCh := make(chan workerRes, 1)
	eCh := make(chan execRes, 1)
	pCh := make(chan pendingRes, 1)
	go func() {
		w, err := s.workerStore.GetByID(p.WorkerID)
		wCh <- workerRes{w, err}
	}()
	go func() {
		exec, err := s.executionStore.GetRunningByWorkerID(p.WorkerID)
		eCh <- execRes{exec, err}
	}()
	go func() {
		count, err := s.taskStore.CountPendingByWorkerID(ctx, p.WorkerID)
		pCh <- pendingRes{count, err}
	}()
	wr, er, pr := <-wCh, <-eCh, <-pCh
	if wr.err != nil {
		return nil, fmt.Errorf("worker not found: %w", wr.err)
	}
	pendingCount := pr.count

	result := map[string]any{
		"worker_id":           wr.w.ID,
		"name":                wr.w.Name,
		"status":              string(wr.w.Status),
		"current_execution":   nil,
		"pending_tasks_count": pendingCount,
	}

	if er.err == nil && er.exec != nil {
		result["current_execution"] = map[string]any{
			"id":          er.exec.ID,
			"task_id":     er.exec.TaskID,
			"instruction": er.exec.TriggerInput,
			"started_at":  er.exec.StartedAt,
		}
	}

	return result, nil
}

func (s *Server) toolGetSystemOverview(ctx context.Context) (any, error) {
	workerCounts, err := s.workerStore.CountByStatus()
	if err != nil {
		return nil, fmt.Errorf("failed to get worker counts: %w", err)
	}
	total := 0
	for _, c := range workerCounts {
		total += c
	}

	taskCounts, err := s.taskStore.CountAllByStatus(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get task counts: %w", err)
	}

	scheduledActive, _ := s.taskStore.CountScheduledActive(ctx)

	tasks := make(map[string]any, len(model.TaskStatuses)+1)
	for _, status := range model.TaskStatuses {
		tasks[status] = taskCounts[status]
	}
	tasks["scheduled_active"] = scheduledActive

	return map[string]any{
		"workers": map[string]any{
			"total":   total,
			"idle":    workerCounts[string(model.WorkerStatusIdle)],
			"working": workerCounts[string(model.WorkerStatusWorking)],
			"error":   workerCounts[string(model.WorkerStatusError)],
		},
		"tasks": tasks,
	}, nil
}

func (s *Server) toolSaveConstraint(args json.RawMessage) (any, error) {
	var p struct {
		Scope string `json:"scope"`
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if err := json.Unmarshal(args, &p); err != nil {
		return nil, fmt.Errorf("invalid args: %w", err)
	}
	if p.Scope == "" || p.Key == "" || p.Value == "" {
		return nil, fmt.Errorf("scope, key, and value are required")
	}
	if err := s.constraintStore.Save(p.Scope, p.Key, p.Value); err != nil {
		return nil, fmt.Errorf("failed to save constraint: %w", err)
	}
	return map[string]string{"status": "saved"}, nil
}

func (s *Server) toolGetConstraint(args json.RawMessage) (any, error) {
	var p struct {
		Scope string `json:"scope"`
		Key   string `json:"key"`
	}
	if err := json.Unmarshal(args, &p); err != nil {
		return nil, fmt.Errorf("invalid args: %w", err)
	}
	if p.Scope == "" {
		return nil, fmt.Errorf("scope is required")
	}
	if p.Key != "" {
		c, err := s.constraintStore.Get(p.Scope, p.Key)
		if err != nil {
			return nil, fmt.Errorf("failed to get constraint: %w", err)
		}
		if c == nil {
			return map[string]string{"status": "not_found"}, nil
		}
		return c, nil
	}
	constraints, err := s.constraintStore.ListByScope(p.Scope, 50)
	if err != nil {
		return nil, fmt.Errorf("failed to list constraints: %w", err)
	}
	return constraints, nil
}

func (s *Server) toolDeleteConstraint(args json.RawMessage) (any, error) {
	var p struct {
		Scope string `json:"scope"`
		Key   string `json:"key"`
	}
	if err := json.Unmarshal(args, &p); err != nil {
		return nil, fmt.Errorf("invalid args: %w", err)
	}
	if p.Scope == "" || p.Key == "" {
		return nil, fmt.Errorf("scope and key are required")
	}
	if err := s.constraintStore.Delete(p.Scope, p.Key); err != nil {
		return nil, fmt.Errorf("failed to delete constraint: %w", err)
	}
	return map[string]string{"status": "deleted"}, nil
}

func (s *Server) toolListSessionContexts(ctx context.Context, args json.RawMessage) (any, error) {
	var params struct {
		SessionKey string `json:"session_key"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid args: %w", err)
	}
	if params.SessionKey == "" {
		return nil, fmt.Errorf("session_key is required")
	}
	agents, err := s.sessionStore.ListSessionContexts(ctx, params.SessionKey)
	if err != nil {
		return nil, fmt.Errorf("list session contexts: %w", err)
	}
	return agents, nil
}

func (s *Server) toolClearWorkerSession(ctx context.Context, args json.RawMessage) (any, error) {
	var params struct {
		SessionKey string `json:"session_key"`
		WorkerID   string `json:"worker_id"`
		Force      bool   `json:"force"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid args: %w", err)
	}
	if params.SessionKey == "" {
		return nil, fmt.Errorf("session_key is required")
	}
	if params.WorkerID == "" {
		return nil, fmt.Errorf("worker_id is required")
	}
	if params.WorkerID == store.BeeAgentID {
		return nil, fmt.Errorf("cannot clear bee session context with this tool, use clear_session instead")
	}

	// Look up the worker so the service can resolve its engine; fall back to a
	// stub when the row is missing so we can still drain dispatcher state and
	// the (absent) session row for an orphaned worker. Other DB errors are
	// surfaced rather than masked.
	w, err := s.workerStore.GetByID(params.WorkerID)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("get worker: %w", err)
		}
		w = model.Worker{ID: params.WorkerID}
	}

	preview, err := s.clearSvc.EvaluateClearWorker(ctx, params.SessionKey, w)
	if err != nil {
		return nil, err
	}
	if !params.Force && len(preview.ActiveTasks) > 0 {
		return buildActiveTasksConfirmation(
			preview.ActiveTasks,
			fmt.Sprintf(i18n.M.Runtime.RPC.ClearSessionTasksConfirm, len(preview.ActiveTasks)),
			map[string]any{
				"worker_id":   params.WorkerID,
				"worker_name": s.workerDisplayName(params.WorkerID),
			},
		), nil
	}

	result, err := s.clearSvc.ClearWorker(ctx, params.SessionKey, w, preview)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"cleared":         true,
		"cancelled_tasks": result.CancelledTasks,
		"worker_id":       params.WorkerID,
		"worker_name":     s.workerDisplayName(params.WorkerID),
	}, nil
}

const (
	maxTaskPageSize           = 100
	defaultTaskExecutionLimit = 10
	maxTaskExecutionLimit     = 100
)

func normalizeTaskExecutionLimit(raw *int, matchedTasks int) (int, error) {
	if raw == nil {
		return defaultTaskExecutionLimit, nil
	}
	v := *raw
	if v == 0 {
		if matchedTasks != 1 {
			return 0, fmt.Errorf("execution_limit=0 requires exactly one matching task; use task_id to select one task")
		}
		return 0, nil
	}
	if v < 0 {
		return 0, nil
	}
	if v > maxTaskExecutionLimit {
		return maxTaskExecutionLimit, nil
	}
	return v, nil
}

func pagedResult(items any, total, page, pageSize int) map[string]any {
	return map[string]any{
		"items":     items,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}
}

// normalizePage clamps page/pageSize to valid ranges and returns the offset.
func normalizePage(page, pageSize, maxPageSize int) (int, int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 50
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}
	return page, pageSize, (page - 1) * pageSize
}

func (s *Server) toolListMessages(ctx context.Context, args json.RawMessage) (any, error) {
	var params struct {
		SessionKey     string `json:"session_key"`
		Platform       string `json:"platform"`
		Status         string `json:"status"`
		ReceivedAtFrom int64  `json:"received_at_from"`
		ReceivedAtTo   int64  `json:"received_at_to"`
		Page           int    `json:"page"`
		PageSize       int    `json:"page_size"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid args: %w", err)
	}
	var offset int
	params.Page, params.PageSize, offset = normalizePage(params.Page, params.PageSize, 100)
	msgs, total, err := s.messageStore.ListFiltered(ctx, store.MessageFilter{
		SessionKey:     params.SessionKey,
		Platform:       params.Platform,
		Status:         params.Status,
		ReceivedAtFrom: params.ReceivedAtFrom,
		ReceivedAtTo:   params.ReceivedAtTo,
	}, params.PageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("list messages: %w", err)
	}
	return pagedResult(msgs, total, params.Page, params.PageSize), nil
}

func (s *Server) toolListOutboundMessages(ctx context.Context, args json.RawMessage) (any, error) {
	var params struct {
		SessionKey string `json:"session_key"`
		Platform   string `json:"platform"`
		Status     string `json:"status"`
		SourceType string `json:"source_type"`
		SourceID   string `json:"source_id"`
		SentAtFrom int64  `json:"sent_at_from"`
		SentAtTo   int64  `json:"sent_at_to"`
		Page       int    `json:"page"`
		PageSize   int    `json:"page_size"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid args: %w", err)
	}
	var offset int
	params.Page, params.PageSize, offset = normalizePage(params.Page, params.PageSize, 100)
	msgs, total, err := s.outboundMessageStore.ListFiltered(ctx, store.OutboundMessageFilter{
		SessionKey: params.SessionKey,
		Platform:   params.Platform,
		Status:     params.Status,
		SourceType: params.SourceType,
		SourceID:   params.SourceID,
		SentAtFrom: params.SentAtFrom,
		SentAtTo:   params.SentAtTo,
	}, params.PageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("list outbound messages: %w", err)
	}
	return pagedResult(msgs, total, params.Page, params.PageSize), nil
}

func (s *Server) toolListObservations(ctx context.Context, args json.RawMessage) (any, error) {
	var params struct {
		Platform       string `json:"platform"`
		ChatID         string `json:"chat_id"`
		ObservedAtFrom int64  `json:"observed_at_from"`
		ObservedAtTo   int64  `json:"observed_at_to"`
		Page           int    `json:"page"`
		PageSize       int    `json:"page_size"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid args: %w", err)
	}
	var offset int
	params.Page, params.PageSize, offset = normalizePage(params.Page, params.PageSize, 200)
	items, total, err := s.observationStore.ListFiltered(ctx, store.ObservationFilter{
		Platform:       params.Platform,
		ChatID:         params.ChatID,
		ObservedAtFrom: params.ObservedAtFrom,
		ObservedAtTo:   params.ObservedAtTo,
	}, params.PageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("list observations: %w", err)
	}
	return pagedResult(items, total, params.Page, params.PageSize), nil
}

func (s *Server) toolListObservedChats(ctx context.Context, args json.RawMessage) (any, error) {
	var params struct {
		Platform       string `json:"platform"`
		ObservedAtFrom int64  `json:"observed_at_from"`
		ObservedAtTo   int64  `json:"observed_at_to"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid args: %w", err)
	}
	chats, err := s.observationStore.ListChats(ctx, store.ObservationFilter{
		Platform:       params.Platform,
		ObservedAtFrom: params.ObservedAtFrom,
		ObservedAtTo:   params.ObservedAtTo,
	})
	if err != nil {
		return nil, fmt.Errorf("list observed chats: %w", err)
	}
	return chats, nil
}
