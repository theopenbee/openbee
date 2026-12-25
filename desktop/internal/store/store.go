package store

import (
	"context"
	"log"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/prefs"
)

type Notifier interface {
	Supported() bool
	Show(n Notification, done func(error))
	CloseConversation(cid string)
	SetUnread(total int)
	Foreground() bool
}

type Notification struct{ ID, Group, Title, Body, ConversationID string }

type Updater interface {
	Check()
	LastCheck() time.Time
	AutomaticChecks() bool
	SetAutomaticChecks(on bool)
	AutomaticDownloads() bool
	SetAutomaticDownloads(on bool)
}

type Options struct {
	Post           func(func())
	HTTP           *http.Client
	Prefs          prefs.Store
	Tokens         prefs.TokenStore
	Notifier       Notifier
	Now            func() time.Time
	Sleep          func(ctx context.Context, d time.Duration, wake <-chan struct{}) error
	CacheDir       string
	DownloadDir    string
	StreamIdle     time.Duration
	SetLocale      func(lang string)
	SetThemeSource func(pref string)
	LocalServer    string
	StartLocal     func(ctx context.Context) error
	Version        string
	Updater        Updater
}

type Phase int

const (
	PhaseBoot Phase = iota
	PhaseConnect
	PhaseSetup
	PhaseLogin
	PhaseReady
)

const (
	themeLight      = "light"
	themeDark       = "dark"
	themeSystem     = "system"
	languageEnglish = "en"
	languageChinese = "zh"
)

type Store struct {
	Phase           Phase
	Prefs           prefs.Prefs
	Server          string
	Config          *Resource[api.Config]
	Workers         *Resource[[]api.Worker]
	Conversations   *Resource[[]api.ConversationSummary]
	SystemConfigs   *Resource[map[string]string]
	ServerVersion   *Resource[api.ServerVersion]
	Onboarding      *Resource[api.OnboardingStatus]
	Avatars         *Resource[[]api.AvatarPack]
	StorageUsage    *Resource[api.StorageUsage]
	StorageCleanup  *Resource[api.StorageCleanup]
	Online          bool
	Offline         bool
	Reconnecting    bool
	ReconnectFailed bool
	StartingLocal   bool
	LocalErr        error
	Toasts          []kit.Toast

	o      Options
	local  string
	sess   *session
	resets []func()
	busy   atomic.Int64
	lang   atomic.Value
	writes writer

	details     map[string]*Resource[api.Worker]
	routines    map[string]*Resource[[]api.WorkerTask]
	envs        map[envScope]*Resource[[]api.EnvConfig]
	models      map[modelsKey]*Resource[api.EngineCatalog]
	plugins     *PluginsState
	executions  map[string]*Resource[api.ExecutionDetail]
	runOrder    []string
	watchedRun  string
	stopRunPoll func()
	active      string
	detached    map[string]bool
	focused     string
	foreground  bool
	lastSeq     *uint64
	wake        chan struct{}
	restart     chan struct{}
	stopGrace   context.CancelFunc
	stopHold    context.CancelFunc
	retrying    bool
	unread      int
	onMessage   hooks[func(cid string, m api.ChatMessage)]
	onResync    hooks[func()]
	onReset     hooks[func()]

	chats   map[string]*Chat
	media   map[string]*mediaFetch
	saved   *savedFiles
	streams *mediaStreams
	avatars *avatarImages

	rev     *ui.Signal[uint64]
	post    func(func())
	pending bool
	queued  bool
}

type writer struct {
	mu      sync.Mutex
	queue   []func() error
	drained chan struct{}
}

type noNotifier struct{}

func (noNotifier) Supported() bool                       { return false }
func (noNotifier) Show(_ Notification, done func(error)) { done(nil) }
func (noNotifier) CloseConversation(string)              {}
func (noNotifier) SetUnread(int)                         {}
func (noNotifier) Foreground() bool                      { return true }

func New(o Options) *Store {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Sleep == nil {
		o.Sleep = sleep
	}
	if o.Notifier == nil {
		o.Notifier = noNotifier{}
	}
	if o.SetLocale == nil {
		o.SetLocale = func(string) {}
	}
	if o.SetThemeSource == nil {
		o.SetThemeSource = func(string) {}
	}
	s := &Store{o: o, foreground: true, rev: ui.NewSignal(uint64(0)), post: o.Post}
	s.o.Post = func(fn func()) {
		s.post(func() {
			fn()
			s.bump()
		})
	}
	if base, err := api.NormalizeBaseURL(o.LocalServer); err == nil {
		s.local = base
	}
	s.Config = NewResource(s, func(ctx context.Context, c *api.Client) (api.Config, error) {
		return c.Config(ctx)
	})
	s.Config.settled = s.configSettled
	s.initData()
	s.initOnboarding()
	s.initStorage()
	s.initExecutions()
	s.resets = append(s.resets, s.resetLive)
	s.chats = map[string]*Chat{}
	s.resets = append(s.resets, s.resetChats)
	s.initMedia()
	s.initStreams()
	s.initAvatars()
	s.sess = s.open("", prefs.Tokens{}, 1)
	return s
}

func (s *Store) Go(fn func(ctx context.Context)) {
	ctx := s.sess.ctx
	s.busy.Add(1)
	go func() {
		defer s.busy.Add(-1)
		fn(ctx)
	}()
}

func (s *Store) Busy() int {
	return int(s.busy.Load())
}

func (s *Store) Post(fn func()) {
	s.o.Post(fn)
}

func (s *Store) Track() {
	s.rev.Get()
}

func (s *Store) Revision() uint64 {
	return s.rev.Peek()
}

func (s *Store) bump() {
	s.pending = false
	s.rev.Update(func(n uint64) uint64 { return n + 1 })
}

func (s *Store) touch() {
	s.pending = true
	if s.queued {
		return
	}
	s.queued = true
	s.post(func() {
		s.queued = false
		if s.pending {
			s.bump()
		}
	})
}

func Get[T any](s *Store, fn func() T) func() T {
	return func() T {
		s.Track()
		return fn()
	}
}

func (s *Store) async(work func(ctx context.Context, c *api.Client) func(), canceled func()) {
	sess := s.sess
	s.Go(func(ctx context.Context) {
		apply := work(ctx, sess.client)
		s.o.Post(func() {
			switch {
			case s.sess == sess:
				apply()
			case canceled != nil:
				canceled()
			}
		})
	})
}

func (s *Store) persist(fn func() error) {
	w := &s.writes
	w.mu.Lock()
	defer w.mu.Unlock()
	w.queue = append(w.queue, fn)
	if w.drained != nil {
		return
	}
	w.drained = make(chan struct{})
	s.busy.Add(1)
	go s.flushWrites()
}

func (s *Store) flushWrites() {
	defer s.busy.Add(-1)
	w := &s.writes
	for {
		w.mu.Lock()
		if len(w.queue) == 0 {
			close(w.drained)
			w.drained = nil
			w.mu.Unlock()
			return
		}
		fn := w.queue[0]
		w.queue = w.queue[1:]
		w.mu.Unlock()
		if err := fn(); err != nil {
			log.Printf("store: %v", err)
		}
	}
}

func (s *Store) Flush(timeout time.Duration) bool {
	w := &s.writes
	w.mu.Lock()
	drained := w.drained
	w.mu.Unlock()
	if drained == nil {
		return true
	}
	t := time.NewTimer(timeout)
	defer t.Stop()
	select {
	case <-drained:
		return true
	case <-t.C:
		return false
	}
}

func (s *Store) savePrefs() {
	p := s.Prefs
	s.persist(func() error {
		return wrap("save preferences", s.o.Prefs.Save(p))
	})
}

func (s *Store) ThemePref() string {
	return normalizeTheme(s.Prefs.Theme)
}

func (s *Store) SetTheme(pref string) {
	s.touch()
	pref = normalizeTheme(pref)
	s.Prefs.Theme = pref
	s.savePrefs()
	s.o.SetThemeSource(pref)
}

func (s *Store) SetLanguage(lang string) {
	s.touch()
	lang = resolveLanguage(lang)
	s.Prefs.Language = lang
	s.savePrefs()
	s.applyLanguage(lang)
}

func (s *Store) resolveLanguage() {
	if lang, ok := normalizeLanguage(s.Prefs.Language); ok {
		s.applyLanguage(lang)
		return
	}
	if s.Server == "" {
		s.applyLanguage(languageEnglish)
		return
	}
	s.Config.Ensure()
}

func (s *Store) configSettled() {
	if _, ok := normalizeLanguage(s.Prefs.Language); ok {
		return
	}
	switch {
	case s.Config.Loaded:
		s.applyLanguage(resolveLanguage(s.Config.Data.Language))
	case s.language() == "":
		s.applyLanguage(languageEnglish)
	}
}

func (s *Store) applyLanguage(lang string) {
	if s.language() == lang {
		return
	}
	s.lang.Store(lang)
	s.o.SetLocale(lang)
}

func (s *Store) language() string {
	lang, _ := s.lang.Load().(string)
	return lang
}

func normalizeTheme(pref string) string {
	if pref == themeLight || pref == themeSystem {
		return pref
	}
	return themeDark
}

func normalizeLanguage(tag string) (string, bool) {
	base := strings.ToLower(tag)
	if i := strings.IndexAny(base, "-_"); i >= 0 {
		base = base[:i]
	}
	switch base {
	case languageEnglish, languageChinese:
		return base, true
	}
	return "", false
}

func resolveLanguage(tag string) string {
	if lang, ok := normalizeLanguage(tag); ok {
		return lang
	}
	return languageEnglish
}
