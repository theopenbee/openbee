package shortcuts

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	groupGap     = 20
	headingGap   = 6
	headingSize  = 12
	rowHeight    = 40
	rowGap       = 12
	labelSize    = 14
	mediumWeight = 500
)

type entry struct {
	label    func() string
	shortcut Shortcut
}

type group struct {
	title   func() string
	entries []entry
}

func groups() []group {
	return []group{
		{locales.ShortcutsGeneral, []entry{
			{locales.ShortcutsQuickSearch, QuickSearch},
			{locales.ShortcutsShowShortcuts, ShowShortcuts},
			{locales.ShortcutsOpenSettings, OpenSettings},
			{locales.ShortcutsNewWorker, NewWorker},
			{locales.ShortcutsCloseDialog, Close},
		}},
		{locales.ShortcutsChat, []entry{
			{locales.ShortcutsPreviousConversation, PreviousConversation},
			{locales.ShortcutsNextConversation, NextConversation},
			{locales.ShortcutsNewConversation, NewConversation},
			{locales.ShortcutsSendMessage, Send},
			{locales.ShortcutsNewLine, NewLine},
		}},
	}
}

type Help struct {
	Open   *ui.Signal[bool]
	OnSwap func()
}

func NewHelp() *Help {
	return &Help{Open: ui.NewSignal(false)}
}

func (h *Help) Toggle() {
	h.Open.Update(func(open bool) bool { return !open })
}

func (h *Help) View(tk theme.Tokens) {
	kit.Dialog(tk, h.Open, kit.DialogOpts{Title: locales.ShortcutsTitle()}, func() {
		ShowShortcuts.Register(func() { h.Open.Set(false) })
		if h.OnSwap != nil {
			QuickSearch.Register(func() {
				h.Open.Set(false)
				h.OnSwap()
			})
		}
		ui.Column().Style(s.Gap(groupGap)).Children(func() {
			for _, g := range groups() {
				ui.Column().Children(func() {
					ui.Text(g.title).Style(s.FontSize(headingSize), s.FontWeight(s.Weight(mediumWeight)), s.TextColor(tk.TextMuted), s.Margin(0, 0, headingGap, 0)).Role(ui.RoleHeading).Level(3)
					for i, e := range g.entries {
						row := ui.Row().Style(s.Height(rowHeight), s.Align(s.Center), s.Gap(rowGap))
						if i > 0 {
							row.Style(s.BorderWidth(1, 0, 0, 0), s.BorderColor(tk.BorderSubtle))
						}
						row.Children(func() {
							ui.Text(e.label).Style(s.FontSize(labelSize), s.TextColor(tk.TextSecondary), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
							kit.Keys(tk, e.shortcut.Caps())
						})
					}
				})
			}
		})
	})
}
