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
	toastEdge          = 16
	toastTop           = theme.HeaderHeight + toastEdge
	toastStackGap      = 8
	toastMaxWidth      = 352
	toastGap           = 8
	toastPaddingTop    = 8
	toastPaddingEnd    = 8
	toastPaddingBottom = 10
	toastPaddingStart  = 12
	toastIconGlyph     = 16
	toastCloseBox      = 24
	toastCloseGlyph    = 14
	toastSurfaceMix    = 0.06
	toastEnterDrop     = -12
	toastEnterScale    = 0.96
	toastExitRise      = -8
	toastExitScale     = 0.97
)

var (
	toastMotion = s.Of(
		s.Enter(s.Opacity(0), s.Y(toastEnterDrop), s.Scale(toastEnterScale)),
		s.Exit(s.Opacity(0), s.Y(toastExitRise), s.Scale(toastExitScale)),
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
	width := func() float32 { return min(toastMaxWidth, c.Size().Get().Width-2*toastEdge) }
	ui.ToastViewportBase(func(viewport ui.Element) {
		viewport.Style(s.Position(s.Absolute), s.Top(toastTop), s.Right(toastEdge), s.Align(s.End), s.Gap(toastStackGap), theme.LayerText())
	}, func(t ui.ToastParts) {
		toastCard(tk, t, width)
	})
}

func toastCard(tk theme.Tokens, t ui.ToastParts, width func() float32) {
	tone := toneKinds[t.Type]
	t.Root.Style(
		s.Direction(s.Vertical), s.Gap(rowCopyGap), s.MaxWidth(width),
		s.Padding(toastPaddingTop, toastPaddingEnd, toastPaddingBottom, toastPaddingStart), s.Radius(theme.RadiusPanel),
		s.Background(tk.Surface.Mix(tk.Background, toastSurfaceMix)), s.BorderWidth(1), s.BorderColor(tk.Border),
		s.TextColor(tk.Foreground), s.FontSize(bodyFontSize), theme.Floating.Attr(), toastMotion,
	)
	ui.Row().Style(s.Align(s.Center), s.Gap(toastGap)).Children(func() {
		ui.Icon(icons.Get(tone.toastIcon())).Style(s.Width(toastIconGlyph), s.Height(toastIconGlyph), s.NoShrink(true), s.TextColor(tone.color(tk)))
		ui.Text(t.Title).Style(s.Grow(1), s.MinWidth(0), s.FontWeight(s.Weight(mediumWeight)), s.SingleLine(true))
		quiet(tk, t.CloseButton(), "x", locales.ArcToastDismiss(), toastCloseBox, toastCloseGlyph, theme.RadiusPill).Style(s.NoShrink(true))
	})
	if t.Description != "" {
		ui.Text(t.Description).Style(s.Padding(0, toastCloseBox, 0, toastIconGlyph+toastGap), s.FontSize(smallFontSize), s.TextColor(tk.TextSecondary))
	}
}
