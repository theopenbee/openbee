package kit

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

type Toast struct {
	Tone               Tone
	Title, Description string
	At                 time.Time
}

const ToastTimeout = 4500 * time.Millisecond

const (
	toastEdge         = 24
	toastStackGap     = 8
	toastWidth        = 416
	toastGap          = 12
	toastPaddingY     = 14
	toastPaddingEnd   = 14
	toastPaddingStart = 16
	toastIconBox      = 30
	toastIconGlyph    = 16
	toastCopyTop      = 5
	toastCloseBox     = 32
	toastCloseGlyph   = 16
	toastSurfaceMix   = 0.06
	toastIconBorder   = 0.24
	toastIconFill     = 0.10
	toastEnterRise    = 16
	toastEnterScale   = 0.96
	toastExitDrop     = 8
	toastExitScale    = 0.97
)

var (
	toastMotion = s.Of(
		s.Enter(s.Opacity(0), s.Y(toastEnterRise), s.Scale(toastEnterScale)),
		s.Exit(s.Opacity(0), s.Y(toastExitDrop), s.Scale(toastExitScale)),
		ui.Animate(&ui.Transition{Animation: morph, Opacity: true, Pose: true, Position: true, Size: true, Colors: true, Shadow: true}),
	)
	toneKinds = map[string]Tone{"info": ToneInfo, "success": ToneSuccess, "warning": ToneWarning, "error": ToneDanger}
)

func (t Tone) kind() string {
	switch t {
	case ToneInfo:
		return "info"
	case ToneSuccess:
		return "success"
	case ToneWarning:
		return "warning"
	case ToneDanger:
		return "error"
	}
	return ""
}

func (t Tone) toastIcon() string {
	switch t {
	case ToneSuccess:
		return "check"
	case ToneWarning:
		return "triangle-alert"
	case ToneDanger:
		return "x"
	}
	return "info"
}

func ShowToasts(tk theme.Tokens, track func(), queue *[]Toast) {
	ShowToastsWhen(tk, func() bool {
		track()
		return true
	}, queue)
}

func ShowToastsWhen(tk theme.Tokens, ready func() bool, queue *[]Toast) {
	c := ui.Current()
	ui.WatchFunc(func() int {
		if !ready() {
			return 0
		}
		return len(*queue)
	}, func(n, _ int) {
		if n == 0 {
			return
		}
		pending := *queue
		*queue = nil
		for _, t := range pending {
			c.AddToast(ui.Toast{Title: t.Title, Description: t.Description, Type: t.Tone.kind(), Timeout: ToastTimeout})
		}
	}, nil)
	width := func() float32 { return min(toastWidth, c.Size().Get().Width-2*toastEdge) }
	ui.ToastViewportBase(func(viewport ui.Element) {
		viewport.Style(s.Position(s.Absolute), s.Right(0), s.Bottom(0), s.Padding(toastEdge), s.Align(s.End), s.Gap(toastStackGap), theme.LayerText())
	}, func(t ui.ToastParts) {
		toastCard(tk, t, width)
	})
}

func toastCard(tk theme.Tokens, t ui.ToastParts, width func() float32) {
	tone := toneKinds[t.Type]
	t.Root.Style(
		s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(toastGap), s.Width(width),
		s.Padding(toastPaddingY, toastPaddingEnd, toastPaddingY, toastPaddingStart), s.Radius(theme.RadiusPanel),
		s.Background(tk.Surface.Mix(tk.Background, toastSurfaceMix)), s.BorderWidth(1), s.BorderColor(tk.Border),
		s.TextColor(tk.Foreground), theme.Floating.Attr(), toastMotion,
	)
	accent := tone.color(tk)
	ui.Box().Style(s.Width(toastIconBox), s.Height(toastIconBox), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.RadiusPill), s.Background(tk.Surface.Mix(accent, toastIconFill)), s.BorderWidth(1), s.BorderColor(tk.Border.Mix(accent, toastIconBorder)), s.TextColor(accent)).Children(func() {
		ui.Icon(icons.Get(tone.toastIcon())).Style(s.Width(toastIconGlyph), s.Height(toastIconGlyph))
	})
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(rowCopyGap), s.Padding(toastCopyTop, 0, 0, 0), s.FontSize(bodyFontSize)).Children(func() {
		ui.Text(t.Title).Style(s.FontWeight(s.Weight(mediumWeight)), s.SingleLine(true))
		if t.Description != "" {
			ui.Text(t.Description).Style(s.TextColor(tk.TextSecondary))
		}
	})
	quiet(tk, t.CloseButton(), "x", locales.ArcToastDismiss(), toastCloseBox, toastCloseGlyph, theme.RadiusPill).
		Style(s.NoShrink(true), s.Margin(-1, -2, 0, 0))
}
