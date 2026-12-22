package auth

import (
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

type language struct{ code, tag string }

var languages = []language{{code: "en", tag: "en"}, {code: "zh", tag: "zh-Hans"}}

const (
	triggerPadX   = 12
	triggerGap    = 8
	triggerIcon   = 16
	triggerArrow  = 15
	triggerWeight = 500
	menuWidth     = 192
	menuInset     = 6
	itemHeight    = 36
	itemPadX      = 11
	itemGap       = 10
	itemIconBox   = 17
	itemIcon      = 16
	arrowTurn     = 180
)

var (
	quick       = ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.CubicBezier(0.22, 1, 0.36, 1)}
	quickColors = ui.Animate(&ui.Transition{Animation: quick, Colors: true})
	turnMotion  = ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true})
)

func currentLanguage() language {
	if i18n.Base(i18n.Locale()) == "zh" {
		return languages[1]
	}
	return languages[0]
}

func (a *Screens) languageMenu(tk theme.Tokens) {
	current := currentLanguage()
	trigger := ui.ButtonBase().Label(locales.ArcUserMenuLanguage()).Role(ui.RoleMenuButton).Expanded(a.langOpen).
		Style(
			style.MinHeight(theme.ControlSM), style.Padding(0, triggerPadX, 0, triggerPadX), style.Gap(triggerGap), style.Radius(theme.RadiusControl),
			style.FontSize(bodySize), style.FontWeight(style.Weight(triggerWeight)), style.TextColor(tk.Foreground),
			style.BorderWidth(1), style.Background(tk.Surface), style.BorderColor(tk.Border),
			style.Hover(style.Background(tk.SurfaceMuted), style.BorderColor(tk.BorderStrong), theme.Resting.Constant()),
			style.Pressed(style.Background(tk.SurfaceMuted), style.BorderColor(tk.BorderStrong), style.Shadow(style.BoxShadow{})),
			style.When(a.langOpen, style.Background(tk.SurfaceMuted), style.BorderColor(tk.BorderStrong), style.Hover(style.Shadow(style.BoxShadow{}))),
			quickColors,
		)
	trigger.OnClick(func() { a.langOpen.Set(!a.langOpen.Peek()) })
	trigger.Children(func() {
		ui.Icon(icons.Get("languages")).Style(style.Width(triggerIcon), style.Height(triggerIcon), style.TextColor(tk.TextSecondary))
		ui.Text(i18n.Autonym(current.tag)).Style(style.SingleLine(true))
		ui.Icon(icons.Get("chevron-down")).Style(style.Width(triggerArrow), style.Height(triggerArrow), style.TextColor(tk.TextMuted),
			style.Rotate(func() float32 {
				if a.langOpen.Get() {
					return arrowTurn
				}
				return 0
			}), turnMotion)
	})
	kit.Popover(tk, trigger, a.langOpen, menuWidth, func() {
		ui.Column().FocusGroup(ui.Vertical).Role(ui.RoleMenu).Children(func() {
			for _, l := range languages {
				a.languageItem(tk, l, l == current)
			}
		})
	}, ui.Placement{Side: ui.SideBottom, Align: style.End})
}

func (a *Screens) languageItem(tk theme.Tokens, l language, selected bool) {
	name := i18n.Autonym(l.tag)
	item := ui.ButtonBase().Label(name).Role(ui.RoleMenuItemRadio).Checked(selected).
		Style(
			style.MinHeight(itemHeight), style.Padding(0, itemPadX, 0, itemPadX), style.Gap(itemGap), style.Justify(style.Start),
			style.Radius(theme.Concentric(theme.RadiusPanel, menuInset)), style.FontSize(bodySize), style.TextColor(tk.Foreground),
			style.Background(tk.SurfaceMuted.Alpha(0)),
			style.Hover(style.Background(tk.SurfaceMuted)), style.FocusVisible(style.Background(tk.SurfaceMuted)), style.Pressed(style.Background(tk.SurfaceMuted)),
			quickColors,
		).FocusRing(false)
	item.OnClick(func() {
		a.langOpen.Set(false)
		a.s.SetLanguage(l.code)
	})
	item.Children(func() {
		ui.Box().Style(style.Width(itemIconBox), style.TextColor(tk.TextSecondary)).Children(func() {
			if selected {
				ui.Icon(icons.Get("check")).Style(style.Width(itemIcon), style.Height(itemIcon))
			}
		})
		ui.Text(name).Style(style.SingleLine(true))
	})
}
