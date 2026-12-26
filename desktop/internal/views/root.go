package views

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views/account"
	"github.com/theopenbee/openbee/desktop/internal/views/auth"
	"github.com/theopenbee/openbee/desktop/internal/views/chat"
	"github.com/theopenbee/openbee/desktop/internal/views/execution"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
	"github.com/theopenbee/openbee/desktop/internal/views/search"
	"github.com/theopenbee/openbee/desktop/internal/views/settings"
	"github.com/theopenbee/openbee/desktop/internal/views/shell"
	"github.com/theopenbee/openbee/desktop/internal/views/shortcuts"
	"github.com/theopenbee/openbee/desktop/internal/views/worker"
)

type Root struct {
	s        *store.Store
	detach   func(cid string)
	router   *ui.Router
	auth     *auth.Screens
	shell    *shell.Shell
	settings *settings.Page
	account  *account.Account
	chat     *chat.View
	search   *search.Palette
	help     *shortcuts.Help
	chatLoc  string
}

func NewRoot(s *store.Store) *Root {
	r := &Root{s: s, router: ui.NewRouter("/"), chatLoc: route.ChatPath, help: shortcuts.NewHelp()}
	r.account = account.New(s, r.checkUpdates, r.help.Toggle)
	r.router.Transition = ui.PageNone
	r.settings = settings.New(s, r.router, r.leaveSettings)
	r.auth = auth.New(s, r.router)
	r.chat = chat.New(s, r.router, r.togglePanel)
	r.chat.OnStep(r.step)
	r.shell = shell.New(s, r.router, r.chat, panels{worker: worker.New(s, r.router), run: execution.New(s, r.router, r.chat.Prose)},
		r.account, r.OpenSettings)
	r.search = search.New(s, search.Actions{
		OpenConversation: r.openConversation,
		OpenPanel:        r.openPanel,
		NewWorker:        r.NewWorker,
		NewConversation:  r.startOver,
		ShowShortcuts:    r.help.Toggle,
		OpenSettings:     func(section, plugin string) { r.settings.Open(section, plugin) },
	})
	r.help.OnSwap = r.search.Toggle
	r.shell.OnDetach(func(cid string) {
		if r.detach != nil {
			r.detach(cid)
		}
	})
	return r
}

func (r *Root) StopMedia() {
	r.chat.StopMedia()
}

func (r *Root) OnDetach(fn func(cid string)) {
	r.detach = fn
}

type panels struct {
	worker *worker.Panel
	run    *execution.Panel
}

func (p panels) View(conversationID string, panel func() route.Panel) {
	if ui.Untrack(panel).Mode == route.ModeRun {
		p.run.View(conversationID, panel)
		return
	}
	p.worker.View(conversationID, panel)
}

func (r *Root) togglePanel(cid string) {
	param := route.Param(cid)
	mode, panel := route.ProfilePanel(cid)
	if route.ParsePanel(param, r.router.Query(route.PanelQuery), r.router.Query(route.RunQuery)).Mode == mode {
		r.router.Push(route.Chat(param))
		return
	}
	r.router.Push(route.ChatPanel(param, panel))
}

func (r *Root) Nav() route.Nav {
	return r.router
}

type pageKind int

const (
	pageNone pageKind = iota
	pageStarting
	pageConnect
	pageSetup
	pageLogin
	pageWelcome
	pageChat
	pageSettings
)

type followState struct {
	phase    store.Phase
	holding  bool
	pending  bool
	location string
	wide     bool
}

func (r *Root) View() {
	theme.Install()
	tk := theme.Adaptive()
	c := ui.Current()
	st := r.s
	ready := ui.NewMemo(store.Get(st, func() bool { return r.unlocked() && !r.holding() }))
	ui.Effect(func() {
		st.Track()
		if st.Phase == store.PhaseReady {
			st.Onboarding.Ensure()
		}
	})
	ui.Watch(func() followState {
		st.Track()
		return followState{
			phase:    st.Phase,
			holding:  r.holding(),
			pending:  st.OnboardingPending(),
			location: r.router.Location(),
			wide:     c.Size().Get().Width >= theme.BreakTwoPane,
		}
	}, func(f, _ followState) { r.follow(f) })
	ui.Watch(r.router.Path, func(path, _ string) {
		if path != route.WelcomePath {
			r.auth.HideWelcome()
		}
	})
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(tk.Background), style.TextColor(tk.Foreground)).Children(func() {
		ui.DynamicOn(store.Get(st, r.pageKind), func(k pageKind) { r.page(tk, k) })
	})
	ui.Watch(store.Get(st, func() bool { return route.IsSettings(r.router.Path()) && st.Phase == store.PhaseReady }), func(shown, _ bool) {
		if !shown {
			r.settings.Hide()
		}
	})
	ui.Effect(func() {
		st.Track()
		st.WatchExecution(r.shownRun())
	})
	ui.Show(ready.Get, func() {
		r.shortcuts()
		r.account.Dialogs()
		r.search.View(tk, r.current, func() bool { return r.current() != "" })
		r.help.View(tk)
	})
	ui.Watch(ready.Get, func(on, _ bool) {
		if !on {
			r.account.Close()
			r.search.Close()
			r.help.Open.Set(false)
		}
	})
	kit.ShowToastsWhen(tk, func() bool {
		st.Track()
		if st.FocusedDetached() != "" {
			return false
		}
		st.PruneToasts()
		return true
	}, &st.Toasts)
}

func (r *Root) pageKind() pageKind {
	switch {
	case r.s.Phase == store.PhaseBoot:
		if r.s.StartingLocal {
			return pageStarting
		}
		return pageNone
	case r.holding():
		return pageNone
	}
	path := r.router.Path()
	switch {
	case path == route.ConnectPath:
		return pageConnect
	case path == route.SetupPath:
		return pageSetup
	case path == route.LoginPath:
		return pageLogin
	case r.s.Phase != store.PhaseReady:
		return pageNone
	case path == route.WelcomePath:
		return pageWelcome
	case path == route.ChatPath || conversationParam(path) != "":
		return pageChat
	case settingsPage(path) != "":
		return pageSettings
	}
	return pageNone
}

func settingsPage(path string) string {
	rest, ok := strings.CutPrefix(path, route.SettingsPath+"/")
	if !ok || rest == "" {
		return ""
	}
	section, plugin, nested := strings.Cut(rest, "/")
	switch {
	case !nested:
		return section
	case section == settings.SectionPlugins && plugin != "" && !strings.Contains(plugin, "/"):
		return section
	}
	return ""
}

func settingsPlugin(path string) string {
	rest, ok := strings.CutPrefix(path, route.SettingsPath+"/"+settings.SectionPlugins+"/")
	if !ok || strings.Contains(rest, "/") {
		return ""
	}
	return rest
}

func (r *Root) page(tk theme.Tokens, k pageKind) {
	page := ui.Column().Style(style.Grow(1), style.MinHeight(0))
	page.Children(func() {
		switch k {
		case pageStarting:
			r.auth.Starting(tk)
		case pageConnect:
			r.auth.Connect(tk, page)
		case pageSetup:
			r.auth.Setup(tk, page)
		case pageLogin:
			r.auth.Login(tk, page)
		case pageWelcome:
			r.auth.Welcome(tk, page, func(id string) { r.settings.Open(settings.SectionPlugins, id) })
		case pageChat:
			r.shell.View(func() string { return conversationParam(r.router.Path()) })
		case pageSettings:
			r.settings.View(func() string { return settingsPage(r.router.Path()) }, func() string { return settingsPlugin(r.router.Path()) })
		}
	})
}

func (r *Root) follow(f followState) {
	if f.holding {
		return
	}
	path := r.router.Path()
	if target, move := phaseRoute(f.phase, f.pending, path); move {
		r.router.Replace(target)
		path = target
	}
	if f.phase == store.PhaseReady && route.IsSettings(path) && !settings.Routable(path) {
		path = route.Settings(settings.SectionSystem, "")
		r.router.Replace(path)
	}
	if param := conversationParam(path); f.phase == store.PhaseReady && param != "" && route.ConversationID(param) == "" {
		path = route.Chat(api.BeeConversation)
		r.router.Replace(path)
	}
	if f.phase == store.PhaseReady && path == route.ChatPath && f.wide {
		target := route.Chat(api.BeeConversation)
		if _, query, ok := strings.Cut(r.router.Location(), "?"); ok {
			target += "?" + query
		}
		r.router.Replace(target)
	}
	if f.phase == store.PhaseReady && route.IsChat(r.router.Path()) {
		r.chatLoc = r.router.Location()
	}
}

func phaseRoute(phase store.Phase, welcome bool, path string) (string, bool) {
	switch phase {
	case store.PhaseConnect:
		return route.ConnectPath, path != route.ConnectPath
	case store.PhaseSetup:
		return route.SetupPath, path != route.SetupPath && path != route.LoginPath
	case store.PhaseLogin:
		return route.LoginPath, path != route.LoginPath
	case store.PhaseReady:
		if welcome {
			return route.WelcomePath, path != route.WelcomePath
		}
		return route.ChatPath, conversationParam(path) == "" && path != route.ChatPath && !route.IsSettings(path)
	}
	return "", false
}

func conversationParam(path string) string {
	param, ok := strings.CutPrefix(path, route.ChatPath+"/")
	if !ok || strings.Contains(param, "/") {
		return ""
	}
	return param
}

func (r *Root) unlocked() bool {
	return r.s.Phase == store.PhaseReady && !r.s.OnboardingPending()
}

func (r *Root) holding() bool {
	return r.s.Phase == store.PhaseReady && !r.s.OnboardingKnown()
}

func (r *Root) OpenSettings(section string) {
	if r.unlocked() {
		r.settings.Open(section, "")
	}
}

func (r *Root) checkUpdates() {
	if !r.unlocked() {
		return
	}
	r.settings.Open(settings.SectionAbout, "")
	if u := r.s.Updater(); u != nil {
		u.Check()
	}
}

func (r *Root) leaveSettings() {
	r.router.Push(r.chatLoc)
}

func (r *Root) OpenConversation(cid string) {
	if param := route.Param(cid); param != "" && r.unlocked() {
		r.router.Push(route.Chat(param))
	}
}

func (r *Root) shortcuts() {
	shortcuts.QuickSearch.Register(r.search.Toggle)
	shortcuts.ShowShortcuts.Register(r.help.Toggle)
	shortcuts.NewConversation.Register(r.startOver)
	shortcuts.PreviousConversation.Register(func() { r.step(-1) })
	shortcuts.NextConversation.Register(func() { r.step(1) })
}

func (r *Root) shownRun() string {
	path := r.router.Path()
	if r.s.Phase != store.PhaseReady || !route.IsChat(path) {
		return ""
	}
	return route.ParsePanel(conversationParam(path), r.router.Query(route.PanelQuery), r.router.Query(route.RunQuery)).Run
}

func (r *Root) current() string {
	if !route.IsChat(r.router.Path()) {
		return ""
	}
	return route.ConversationID(conversationParam(r.router.Path()))
}

func (r *Root) step(dir int) {
	if !route.IsChat(r.router.Path()) {
		return
	}
	if next := r.shell.Neighbor(r.current(), dir); next != "" {
		r.openConversation(next)
	}
}

func (r *Root) openConversation(cid string) {
	r.chat.FocusComposer(cid)
	r.router.Push(route.Chat(route.Param(cid)))
}

func (r *Root) openPanel(tab string) {
	if _, isWorker := api.ConversationWorkerID(r.current()); isWorker {
		r.router.Push(route.ChatPanel(route.Param(r.current()), tab))
	}
}

func (r *Root) startOver() {
	if cid := r.current(); cid != "" {
		r.chat.StartOver(cid)
	}
}

func (r *Root) NewWorker() {
	if !r.unlocked() {
		return
	}
	path := r.router.Path()
	if route.IsSettings(path) {
		path, _, _ = strings.Cut(r.chatLoc, "?")
	}
	r.router.Push(route.ChatPanel(conversationParam(path), route.PanelNew))
}
