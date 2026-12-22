package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

type Tone int

const (
	ToneNeutral Tone = iota
	ToneInfo
	ToneSuccess
	ToneWarning
	ToneDanger
)

type AlertOpts struct {
	Tone           Tone
	Title, Body    string
	Mono           bool
	ActionLabel    string
	ActionLoading  func() bool
	ActionDisabled func() bool
	OnAction       func()
	OnDismiss      func()
}

const (
	alertPadding     = 16
	alertGap         = 12
	alertGlyph       = 18
	alertBodyGap     = 4
	alertActionGap   = 12
	alertDismissBox  = 28
	alertDismissIcon = 16
)

func (t Tone) color(tk theme.Tokens) s.Color {
	switch t {
	case ToneInfo:
		return tk.Accent
	case ToneSuccess:
		return tk.Success
	case ToneWarning:
		return tk.Warning
	case ToneDanger:
		return tk.Danger
	}
	return tk.TextSecondary
}

func (t Tone) icon() string {
	switch t {
	case ToneSuccess:
		return "circle-check"
	case ToneWarning:
		return "triangle-alert"
	case ToneDanger:
		return "circle-x"
	}
	return "info"
}

func Alert(tk theme.Tokens, o AlertOpts) ui.Element {
	a := ui.Row().Style(s.Align(s.Start), s.Gap(alertGap), s.Padding(alertPadding), s.Radius(theme.RadiusControl), s.Background(tk.Surface), s.BorderWidth(1), s.BorderColor(tk.Border), theme.Resting.Attr()).Role(ui.RoleStatus)
	return a.Children(func() {
		ui.Icon(icons.Get(o.Tone.icon())).Style(s.Width(alertGlyph), s.Height(alertGlyph), s.TextColor(o.Tone.color(tk)), s.Margin(1, 0, 0, 0), s.AlignSelf(s.Start))
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(o.Title).Style(s.FontSize(bodyFontSize), s.FontWeight(s.Weight(mediumWeight)))
			if o.Body != "" {
				body := ui.Text(o.Body).Style(s.FontSize(smallFontSize), s.TextColor(tk.TextSecondary), s.Margin(alertBodyGap, 0, 0, 0))
				if o.Mono {
					body.Style(s.Font(theme.FontMono)).Selectable()
				}
			}
			if o.ActionLabel != "" && o.OnAction != nil {
				Button(tk, o.ActionLabel, ButtonOpts{Variant: Secondary, Size: SizeSM, Loading: o.ActionLoading, Disabled: o.ActionDisabled}).
					Style(s.AlignSelf(s.Start), s.Margin(alertActionGap, 0, 0, 0)).OnClick(o.OnAction)
			}
		})
		if o.OnDismiss != nil {
			quietButton(tk, "x", locales.ArcAlertDismiss(o.Title), alertDismissBox, alertDismissIcon, theme.RadiusPill).
				Style(s.Margin(-5, -6, -5, 0)).OnClick(o.OnDismiss)
		}
	})
}
