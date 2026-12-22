package chat

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/prefs"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const bannerGap = 12

type hint int

const (
	hintNone hint = iota
	hintPrompt
	hintBlocked
)

var bannerMotion = style.Of(
	ui.Animate(&ui.Transition{Animation: ui.Smooth}),
	style.Enter(style.Collapse(true)),
	style.Exit(style.Collapse(true)),
)

func hintState(p prefs.Prefs, supported bool) hint {
	switch {
	case !supported, p.NotificationsHintDismissed, p.Notifications == prefs.NotificationsOff:
		return hintNone
	case p.NotificationsDenied:
		return hintBlocked
	case p.Notifications == "":
		return hintPrompt
	}
	return hintNone
}

func (v *View) connectionBanner(tk theme.Tokens) {
	offline := ui.NewMemo(store.Get(v.s, func() bool { return v.s.Offline }))
	failed := ui.NewMemo(store.Get(v.s, func() bool { return v.s.ReconnectFailed }))
	ui.Show(offline.Get, func() {
		ui.Column().Style(style.NoShrink(true), bannerMotion).Children(func() {
			column(func() {
				ui.DynamicOn(failed.Get, func(failed bool) {
					body := locales.ChatConnectionLostDescription()
					if failed {
						body = locales.ChatReconnectFailed()
					}
					kit.Alert(tk, kit.AlertOpts{
						Tone:          kit.ToneWarning,
						Title:         locales.ChatConnectionLost(),
						Body:          body,
						ActionLabel:   locales.ChatReconnectNow(),
						ActionLoading: store.Get(v.s, func() bool { return v.s.Reconnecting }),
						OnAction:      v.s.ReconnectNow,
					}).Style(style.Margin(0, 0, bannerGap, 0))
				})
			})
		})
	})
}

func (v *View) notificationHint(tk theme.Tokens) {
	state := ui.NewMemo(store.Get(v.s, func() hint { return hintState(v.s.Prefs, v.s.NotificationsSupported()) }))
	last := hintPrompt
	shown := func() hint {
		if st := state.Get(); st != hintNone {
			last = st
		}
		return last
	}
	ui.Show(func() bool { return state.Get() != hintNone }, func() {
		ui.Column().Style(style.NoShrink(true), bannerMotion).Children(func() {
			column(func() {
				ui.DynamicOn(shown, func(state hint) {
					alert := kit.AlertOpts{OnDismiss: v.s.DismissNotificationsHint}
					if state == hintBlocked {
						alert.Tone = kit.ToneWarning
						alert.Title = locales.NotificationsBlockedDesktopTitle()
						alert.Body = locales.NotificationsBlockedDesktopDescription()
					} else {
						alert.Tone = kit.ToneInfo
						alert.Title = locales.NotificationsPromptTitle()
						alert.Body = locales.NotificationsPromptDescription()
						alert.ActionLabel = locales.NotificationsEnable()
						alert.OnAction = func() { v.s.SetNotifications(true) }
					}
					kit.Alert(tk, alert).Style(style.Margin(bannerGap, 0, 0, 0))
				})
			})
		})
	})
}
