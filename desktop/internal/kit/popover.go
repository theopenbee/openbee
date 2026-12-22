package kit

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/theme"
)

const (
	durationInstant  = 120 * time.Millisecond
	durationStandard = 240 * time.Millisecond
	popoverOffset    = 6
	popoverPadding   = 5
	popoverRise      = -5
	popoverScale     = 0.97
	tooltipMaxWidth  = 240
	tooltipPaddingY  = 12
	tooltipPaddingX  = 16
	tooltipOffset    = 8
	tooltipBorderMix = 0.14
	regularWeight    = 400
)

var (
	easeEnter     = ui.CubicBezier(0.16, 1, 0.3, 1)
	morph         = ui.Animation{Spring: ui.SpringOptions{Duration: 420 * time.Millisecond}}
	instant       = ui.Animation{Duration: durationInstant, Ease: easeStandard}
	standard      = ui.Animation{Duration: durationStandard, Ease: easeStandard}
	instantColors = ui.Animate(&ui.Transition{Animation: instant, Colors: true})
)

func Popover(tk theme.Tokens, anchor ui.Element, open *ui.Signal[bool], width float32, body func(), place ...ui.Placement) {
	at := ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: popoverOffset}
	if len(place) > 0 {
		at = place[0]
		if at.Offset == 0 {
			at.Offset = popoverOffset
		}
	}
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		if width > 0 {
			panel.Style(s.Width(width))
		} else {
			size := anchor.Size()
			panel.Style(s.MinWidth(func() float32 { return size.Get().Width }))
		}
		floatingPanel(panel, tk, theme.RadiusPanel).Style(s.Padding(popoverPadding), appear(durationFast, popoverRise, popoverScale))
		body()
	}, at)
}

func Tooltip[T ui.StringValue](tk theme.Tokens, anchor ui.Element, text T) ui.Element {
	if t, ok := Static(text); ok && t == "" {
		return anchor
	}
	ui.TooltipBase(anchor, text, func(tip ui.Element) {
		tip.Style(
			s.MaxWidth(tooltipMaxWidth), s.Padding(tooltipPaddingY, tooltipPaddingX), s.Radius(theme.RadiusControl),
			s.Background(tk.Foreground), s.BorderWidth(1), s.BorderColor(tk.Foreground.Mix(tk.Background, tooltipBorderMix)),
			s.TextColor(tk.Background), s.FontSize(bodyFontSize), s.FontWeight(s.Weight(regularWeight)),
			theme.Raised.Attr(), theme.LayerText(), appear(durationFast, 0, popoverScale),
		)
		ui.Text(text)
	})
	return anchor.TooltipPlacement(ui.Placement{Side: ui.SideTop, Align: s.Center, Offset: tooltipOffset})
}

func floatingPanel(panel ui.Element, tk theme.Tokens, radius float32) ui.Element {
	return panel.Style(
		s.Radius(radius), s.Background(tk.SurfaceRaised), s.BorderWidth(1), s.BorderColor(tk.Border),
		s.TextColor(tk.Foreground), theme.Floating.Attr(), theme.LayerText(),
	)
}

func appear(d time.Duration, rise, from float32) s.Attr {
	return s.Of(
		s.Enter(s.Opacity(0), s.Y(rise), s.Scale(from)),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: d, Ease: easeEnter}, Opacity: true, Pose: true, ExitDuration: -1}),
	)
}
