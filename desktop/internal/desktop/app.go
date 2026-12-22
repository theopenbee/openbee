package desktop

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/l10n"
	"github.com/theopenbee/openbee/desktop/internal/localserver"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/prefs"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views"
)

const (
	prefsFile    = "prefs.json"
	windowState  = "main"
	windowWidth  = 1280
	windowHeight = 800
	minWidth     = 720
	minHeight    = 480
	chatState    = "chat:"
	chatWidth    = 600
	chatHeight   = 760
	chatMinWidth = 420
	chatLightsX  = 20
	lightSize    = 14
	flushTimeout = 2 * time.Second
	overlayDelay = time.Second
	serverStop   = 20 * time.Second
)

type App struct {
	debug    bool
	updates  bool
	prefs    prefs.Store
	tokens   prefs.TokenStore
	cache    string
	download string
	theme    mygo.ThemeSource
	notifier *Notifier
	tray     *Tray
	server   *localserver.Server
	st       *store.Store
	root     *views.Root
	win      atomic.Pointer[mygo.Window]
	chats    map[string]*mygo.Window
	postMu   sync.Mutex
	queued   []func()
	pending  *ui.Signal[string]
	quitting bool
	badge    string
	badgePNG []byte
}

func New() *App {
	a := &App{debug: slices.ContainsFunc(os.Args[1:], isDebugFlag), chats: map[string]*mygo.Window{}, pending: ui.NewSignal("")}
	a.notifier = NewNotifier(a.window, a.focused, a.open, a.showUnread)
	return a
}

func (a *App) Run() error {
	data, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return fmt.Errorf("user data directory: %w", err)
	}
	cache, err := mygo.App.Path(mygo.PathCache)
	if err != nil {
		return fmt.Errorf("cache directory: %w", err)
	}
	a.prefs = prefs.NewFileStore(filepath.Join(data, prefsFile))
	a.tokens = prefs.NewFileTokenStore(data)
	a.cache = cache
	a.download, _ = mygo.App.Path(mygo.PathDownloads)
	a.theme = themeSource(a.prefs.Load().Theme)
	mygo.Theme.SetSource(a.theme)
	mygo.App.OnNotificationClick(a.notifier.Click)
	mygo.App.OnSecondInstance(func([]string, string) { a.show() })
	mygo.App.OnActivate(func(visible bool) {
		if !visible {
			a.show()
		}
	})
	mygo.App.OnWindowAllClosed(func() {
		if runtime.GOOS != darwin {
			mygo.App.Quit()
		}
	})
	mygo.Power.OnResume(func() { a.post(a.reconnect) })
	mygo.Network.OnChanged(func(status mygo.NetworkStatus) {
		if status.Online {
			a.post(a.reconnect)
		}
	})
	mygo.App.OnDidBecomeActive(a.syncForeground)
	mygo.App.OnDidResignActive(a.syncForeground)
	mygo.App.OnLocaleChanged(func(string) {
		a.setMenu()
		if a.tray != nil {
			a.tray.Relabel()
		}
	})
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { a.quitting = true })
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		a.flush()
		if a.tray != nil {
			a.tray.Destroy()
		}
	})
	mygo.App.OnQuit(func() {
		if !a.quitting {
			a.flush()
		}
		if a.server != nil {
			a.server.Stop(serverStop)
		}
	})
	a.updates = useUpdater()
	mygo.App.WhenReady(a.start)
	return mygo.App.Run()
}

func (a *App) start() {
	opts := store.Options{
		Post:           a.post,
		Prefs:          a.prefs,
		Tokens:         a.tokens,
		Notifier:       a.notifier,
		CacheDir:       a.cache,
		DownloadDir:    a.download,
		SetLocale:      l10n.SetLang,
		SetThemeSource: a.setTheme,
		Version:        mygo.App.Version(),
	}
	if a.updates {
		opts.Updater = appUpdater{}
		updater.OnChange(func() {
			if a.st != nil {
				a.st.Post(func() {})
			}
		})
	}
	a.server = a.localServer()
	if a.server != nil {
		opts.LocalServer = a.server.URL()
		opts.StartLocal = a.server.Start
	}
	a.st = store.New(opts)
	a.root = views.NewRoot(a.st)
	a.root.OnDetach(func(cid string) { a.post(func() { a.detach(cid) }) })
	a.st.OnSessionReset(a.closeChats)
	a.setMenu()
	a.startTray()
	a.openWindow()
	a.st.Start()
}

func (a *App) localServer() *localserver.Server {
	if !localserver.Bundled {
		return nil
	}
	logs, err := mygo.App.Path(mygo.PathLogs)
	if err != nil {
		log.Printf("desktop: logs directory: %v", err)
	}
	return localserver.New(localserver.Options{
		Version:  mygo.App.Version(),
		Language: serverLanguage(a.prefs.Load().Language, mygo.App.PreferredLanguages()),
		LogDir:   logs,
	})
}

func serverLanguage(pref string, preferred []string) string {
	if pref == "en" || pref == "zh" {
		return pref
	}
	if len(preferred) == 0 {
		return ""
	}
	if strings.HasPrefix(strings.ToLower(preferred[0]), "zh") {
		return "zh"
	}
	return "en"
}

func (a *App) window() *mygo.Window {
	return a.win.Load()
}

func (a *App) post(fn func()) {
	a.postMu.Lock()
	w := a.win.Load()
	if w == nil {
		a.queued = append(a.queued, fn)
		a.postMu.Unlock()
		return
	}
	a.postMu.Unlock()
	w.Update(func() {
		fn()
		for _, cw := range a.chats {
			cw.Invalidate()
		}
	})
}

func (a *App) attach(w *mygo.Window) {
	a.postMu.Lock()
	defer a.postMu.Unlock()
	a.win.Store(w)
	for _, fn := range a.queued {
		w.Update(fn)
	}
	a.queued = nil
}

func (a *App) openWindow() *mygo.Window {
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:           TitleWithUnread(a.notifier.unread),
		Width:           windowWidth,
		Height:          windowHeight,
		MinWidth:        minWidth,
		MinHeight:       minHeight,
		StateKey:        windowState,
		TitleBarStyle:   titleBarStyle(runtime.GOOS),
		BackgroundColor: background(a.theme),
		Content:         ui.View(a.view),
	})
	w.OnFocus(a.syncForeground)
	w.OnBlur(a.syncForeground)
	w.OnClose(func(e *mygo.CloseEvent) {
		if closesToTray(runtime.GOOS, a.tray != nil, a.quitting) {
			e.PreventDefault()
			a.root.StopMedia()
			w.Hide()
			a.syncForeground()
		}
	})
	w.OnClosed(a.syncForeground)
	if runtime.GOOS == windows {
		w.OnFocus(a.applyOverlay)
		w.OnShow(func() { time.AfterFunc(overlayDelay, func() { a.post(a.applyOverlay) }) })
	}
	a.attach(w)
	a.syncForeground()
	return w
}

func (a *App) detach(cid string) {
	if w := a.chats[cid]; w != nil && !w.IsDestroyed() {
		raise(w)
		return
	}
	var w *mygo.Window
	view := a.root.NewDetached(cid, views.DetachedOptions{
		ShowMain: a.show,
		Close: func() {
			if w != nil {
				go w.Close()
			}
		},
		SetTitle: func(title string) {
			if w != nil {
				w.SetTitle(title)
			}
		},
	})
	title := view.Title()
	if title == "" {
		title = appTitle
	}
	w = mygo.NewWindow(mygo.WindowOptions{
		Title:                title,
		Width:                chatWidth,
		Height:               chatHeight,
		MinWidth:             chatMinWidth,
		MinHeight:            minHeight,
		StateKey:             chatState + cid,
		TitleBarStyle:        titleBarStyle(runtime.GOOS),
		TrafficLightPosition: &mygo.Point{X: chatLightsX, Y: (theme.HeaderHeight - lightSize) / 2},
		BackgroundColor:      background(a.theme),
		Content:              ui.View(view.View),
	})
	a.chats[cid] = w
	a.st.SetDetached(cid, true)
	w.OnFocus(a.syncForeground)
	w.OnBlur(a.syncForeground)
	w.OnClosed(func() {
		view.Close()
		if a.chats[cid] == w {
			delete(a.chats, cid)
			a.st.SetDetached(cid, false)
		}
		a.syncForeground()
	})
	a.syncForeground()
}

func (a *App) closeChats() {
	for _, w := range a.chats {
		go w.Close()
	}
}

func (a *App) focused() bool {
	if w := a.win.Load(); w != nil && !w.IsDestroyed() && w.IsFocused() {
		return true
	}
	return a.focusedChat() != ""
}

func (a *App) focusedChat() string {
	for cid, w := range a.chats {
		if !w.IsDestroyed() && w.IsFocused() {
			return cid
		}
	}
	return ""
}

func raise(w *mygo.Window) {
	if w.IsMinimized() {
		w.Restore()
	}
	if !w.IsVisible() {
		w.Show()
	}
	w.Focus()
	mygo.App.Focus()
}

func (a *App) startTray() {
	if !showsTray(runtime.GOOS) {
		return
	}
	t, err := NewTray(runtime.GOOS, a.show)
	if err != nil {
		log.Printf("desktop: tray: %v", err)
		return
	}
	a.tray = t
	t.SetUnread(a.notifier.unread)
}

func (a *App) showUnread(n int) {
	if a.tray != nil {
		a.tray.SetUnread(n)
	}
	a.applyOverlay()
}

func (a *App) applyOverlay() {
	if runtime.GOOS != windows {
		return
	}
	w := a.win.Load()
	if w == nil || w.IsDestroyed() || !w.IsVisible() {
		return
	}
	unread := a.notifier.unread
	if err := setOverlay(w.NativeHandle(), a.overlayIcon(unread), TrayToolTip(unread)); err != nil {
		log.Printf("desktop: %v", err)
	}
}

func (a *App) overlayIcon(unread int) []byte {
	badge := model.IconBadgeText(unread)
	if badge == "" {
		return nil
	}
	if badge != a.badge {
		a.badge = badge
		a.badgePNG = icons.CountBadge(iconPixels(overlayIconPoints, displayScale()), badge)
	}
	return a.badgePNG
}

type pendingOpen struct {
	cid   string
	phase store.Phase
}

func (a *App) view() {
	ui.Watch(func() pendingOpen {
		a.st.Track()
		return pendingOpen{cid: a.pending.Get(), phase: a.st.Phase}
	}, func(p, _ pendingOpen) {
		if p.cid == "" || p.phase == store.PhaseBoot {
			return
		}
		if p.phase == store.PhaseReady {
			a.root.OpenConversation(p.cid)
		}
		a.pending.Set("")
	})
	a.root.View()
}

func (a *App) show() {
	w := a.win.Load()
	if w == nil {
		return
	}
	if w.IsDestroyed() {
		w = a.openWindow()
	}
	raise(w)
}

func (a *App) open(cid string) {
	if w := a.chats[cid]; cid != "" && w != nil && !w.IsDestroyed() {
		raise(w)
		return
	}
	a.show()
	if cid == "" {
		return
	}
	a.post(func() { a.pending.Set(cid) })
}

func (a *App) act(fn func()) {
	if a.st == nil {
		return
	}
	a.show()
	a.post(fn)
}

func (a *App) setMenu() {
	actions := Actions{
		Settings:     func() { a.act(func() { a.root.OpenSettings("") }) },
		ChangeServer: func() { a.act(func() { a.st.ChangeServer() }) },
		NewWorker:    func() { a.act(func() { a.root.NewWorker() }) },
		Inspector:    a.debug,
	}
	if a.updates {
		actions.CheckUpdates = updater.CheckForUpdates
	}
	mygo.App.SetMenu(mygo.NewMenu(Menu(actions, runtime.GOOS)))
}

func (a *App) syncForeground() {
	if a.st == nil {
		return
	}
	fg := a.notifier.Foreground()
	if !fg && a.st.Foreground() {
		a.st.SetForeground(false)
	}
	chat := ""
	if fg {
		chat = a.focusedChat()
	}
	a.st.FocusDetached(chat)
	if fg && !a.st.Foreground() {
		a.st.SetForeground(true)
	}
}

func (a *App) reconnect() {
	if a.st != nil {
		a.st.Reconnect()
	}
}

func (a *App) setTheme(pref string) {
	a.theme = themeSource(pref)
	mygo.Theme.SetSource(a.theme)
	windows := []*mygo.Window{a.win.Load()}
	for _, w := range a.chats {
		windows = append(windows, w)
	}
	for _, w := range windows {
		if w == nil || w.IsDestroyed() {
			continue
		}
		if err := w.SetBackgroundColor(background(a.theme)); err != nil {
			log.Printf("desktop: window background: %v", err)
		}
	}
}

func (a *App) flush() {
	if a.st != nil && !a.st.Flush(flushTimeout) {
		log.Printf("desktop: preferences and tokens not saved before quit")
	}
}

func titleBarStyle(goos string) mygo.TitleBarStyle {
	if goos == darwin {
		return mygo.TitleBarHidden
	}
	return mygo.TitleBarDefault
}

func themeSource(pref string) mygo.ThemeSource {
	switch s := mygo.ThemeSource(pref); s {
	case mygo.ThemeLight, mygo.ThemeSystem:
		return s
	}
	return mygo.ThemeDark
}

func background(source mygo.ThemeSource) string {
	light, dark := cssColor(theme.Light().Background), cssColor(theme.Dark().Background)
	switch source {
	case mygo.ThemeLight:
		return light
	case mygo.ThemeSystem:
		return "light-dark(" + light + ", " + dark + ")"
	}
	return dark
}

func cssColor(c style.Color) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

func isDebugFlag(arg string) bool {
	return arg == "-debug" || arg == "--debug"
}
