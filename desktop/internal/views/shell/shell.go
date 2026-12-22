package shell

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	settingsSection = "env"
	panelPadStart   = 24
	panelPadEnd     = 12
	panelHeaderGap  = 12
	panelBodyPad    = 24
	panelTitleSize  = 16
	mediumWeight    = 500
)

var panelMotion = style.Of(
	style.Enter(style.Collapse(true)),
	style.Exit(style.Collapse(true)),
	ui.Animate(&ui.Transition{Animation: ui.Smooth, Position: true, Size: true, Colors: true, Shadow: true}),
)

type ChatPane interface {
	View(conversationID string, panel func() route.Panel)
}

type PanelPane interface {
	View(conversationID string, panel func() route.Panel)
}

type AccountTrigger interface {
	View()
}

type Shell struct {
	s            *store.Store
	nav          route.Nav
	chat         ChatPane
	panel        PanelPane
	account      AccountTrigger
	openSettings func(section string)
	detach       func(cid string)
	list         *list
}

type shown struct {
	cid   string
	panel route.Panel
}

type paneKey struct {
	cid, mode string
}

func New(s *store.Store, nav route.Nav, chat ChatPane, panel PanelPane, account AccountTrigger, openSettings func(section string)) *Shell {
	sh := &Shell{s: s, nav: nav, chat: chat, panel: panel, account: account, openSettings: openSettings, list: newList()}
	s.OnSessionReset(sh.list.reset)
	return sh
}

func (sh *Shell) OnDetach(fn func(cid string)) {
	sh.detach = fn
}

func (sh *Shell) View(param func() string) {
	c := ui.Current()
	tk := theme.Adaptive()
	size := c.Size()
	cid := ui.NewMemo(func() string { return route.ConversationID(param()) })
	panel := ui.NewMemo(func() route.Panel {
		return route.ParsePanel(param(), sh.nav.Query(route.PanelQuery), sh.nav.Query(route.RunQuery))
	})
	twoPane := ui.NewMemo(func() bool { return size.Get().Width >= theme.BreakTwoPane })
	onePane := func() bool { return !twoPane.Get() }
	ui.Watch(cid.Get, func(id, _ string) {
		if sh.s.Active() != id {
			sh.s.SetActive(id)
		}
	})
	ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch), style.Background(tk.Background)).Children(func() {
		ui.Column().Style(
			style.MinWidth(0),
			style.When(twoPane, style.Width(theme.SidebarWidth), style.NoShrink(true), style.BorderWidth(0, theme.SidebarBorder, 0, 0), style.BorderColor(tk.Border)),
			style.When(onePane, style.Grow(1)),
		).Hidden(func() bool { return onePane() && cid.Get() != "" }).Children(func() { sh.listView(tk, param, cid) })
		ui.Show(func() bool { return twoPane.Get() || cid.Get() != "" }, func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.MinHeight(0)).Children(func() {
				ui.DynamicOn(cid.Get, func(id string) {
					if id != "" {
						sh.chat.View(id, panel.Get)
					}
				})
			})
		})
		sh.panelView(tk, param, cid, panel)
	})
}

func (sh *Shell) openNewWorker(param string) {
	sh.nav.Push(route.ChatPanel(param, route.PanelNew))
}

func (sh *Shell) closePanel(param string) {
	sh.nav.Push(route.Chat(param))
}

func panelTitle(p route.Panel) string {
	switch p.Mode {
	case route.ModeNew:
		return locales.ChatNewWorker()
	case route.ModeRun:
		return locales.ExecutionPanelTitle()
	}
	return locales.ChatPanelTitle()
}

func (sh *Shell) panelView(tk theme.Tokens, param func() string, cid *ui.Memo[string], panel *ui.Memo[route.Panel]) {
	size := ui.Current().Size()
	inline := ui.NewMemo(func() bool { return size.Get().Width >= theme.BreakInlinePanel })
	held := ui.NewSignal(shown{})
	ui.Watch(func() shown { return shown{cid: cid.Get(), panel: panel.Get()} }, func(v, _ shown) {
		if v.panel.Mode != "" {
			held.Set(v)
		}
	})
	heldPanel := func() route.Panel { return held.Get().panel }
	pane := func() {
		ui.DynamicOn(func() paneKey {
			h := held.Get()
			return paneKey{cid: h.cid, mode: h.panel.Mode}
		}, func(k paneKey) {
			if k.mode != "" {
				sh.panel.View(k.cid, heldPanel)
			}
		})
	}
	ui.Show(func() bool { return inline.Get() && panel.Get().Mode != "" }, func() {
		sh.inlinePanel(tk, param, heldPanel, pane)
	})
	inDrawer := func() bool { return !inline.Get() && panel.Get().Mode != "" }
	drawerOpen := ui.NewSignal(false)
	ui.Watch(inDrawer, func(on, _ bool) { drawerOpen.Set(on) })
	ui.Watch(drawerOpen.Get, func(open, was bool) {
		if !open && was && inDrawer() {
			sh.closePanel(param())
		}
	})
	kit.Drawer(tk, drawerOpen, func() string { return panelTitle(heldPanel()) }, 0, pane)
}

func (sh *Shell) inlinePanel(tk theme.Tokens, param func() string, panel func() route.Panel, pane func()) {
	title := func() string { return panelTitle(panel()) }
	ui.Column().Style(style.Width(theme.PanelWidth), style.NoShrink(true), style.Overflow(style.Clip), style.Background(tk.Surface), style.BorderColor(tk.Border), style.BorderWidth(0, 0, 0, 1), panelMotion).Label(title).
		Children(func() {
			ui.Row().Style(style.Height(theme.HeaderHeight), style.NoShrink(true), style.Gap(panelHeaderGap), style.PaddingStart(panelPadStart), style.PaddingEnd(panelPadEnd), style.BorderColor(tk.Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
				ui.Text(title).Style(style.FontSize(panelTitleSize), style.FontWeight(style.Weight(mediumWeight)), style.SingleLine(true), style.Grow(1), style.MinWidth(0))
				kit.IconButton(tk, "x", locales.ChatPanelClose(), kit.ButtonOpts{Variant: kit.Ghost, Size: kit.SizeSM}).
					OnClick(func() { sh.closePanel(param()) })
			})
			ui.ScrollView().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
				ui.Column().Style(style.Padding(panelBodyPad)).Children(pane)
			})
		})
}

func (sh *Shell) Neighbor(current string, dir int) string {
	rows := sh.rows()
	if len(rows) == 0 {
		return ""
	}
	i := slices.IndexFunc(rows, func(r api.ConversationSummary) bool { return r.ID == current })
	switch {
	case i < 0 && dir > 0:
		return rows[0].ID
	case i < 0:
		return rows[len(rows)-1].ID
	case i+dir < 0 || i+dir >= len(rows):
		return ""
	}
	return rows[i+dir].ID
}

func (sh *Shell) settings() {
	sh.openSettings(settingsSection)
}
