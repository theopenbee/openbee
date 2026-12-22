package kit

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/theme"
)

const (
	spinnerPeriod  = time.Second
	shimmerSweep   = 1800 * time.Millisecond
	shimmerRest    = 0.32
	shimmerBandEm  = 2.2
	shimmerBaseMix = 0.12
)

var shimmerFalloff = [...]struct{ at, strength float32 }{
	{-1, 0}, {-0.5, 0.5}, {-0.2, 0.9}, {0, 1}, {0.2, 0.9}, {0.5, 0.5}, {1, 0},
}

var busyLoop = ui.KeyframeOptions{Repeat: ui.RepeatForever, NonMotion: true}

func Forever(period time.Duration, ease ui.Easing) *ui.Animated {
	return ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: period, Value: 1, Ease: ease}}, busyLoop)
}

func Spinner(tk theme.Tokens, size float32) ui.Element {
	return spin(size, spinnerPeriod).Style(style.TextColor(tk.TextMuted))
}

func spin(size float32, period time.Duration) ui.Element {
	turn := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: period, Value: 360, Ease: ui.Linear}}, busyLoop)
	return ui.Icon(icons.Get("loader-circle")).Role(ui.RoleProgress).
		Style(style.Width(size), style.Height(size), style.NoShrink(true), ui.LivePose(ui.AnimatedPose{Rotate: turn}))
}

func Shimmer(text string) ui.Element {
	period := time.Duration(float64(shimmerSweep) * (1 + shimmerRest))
	loop := Forever(period, ui.Linear)
	runes := []rune(text)
	widths := make([]float32, len(runes))
	var total float32
	for i, r := range runes {
		widths[i] = ui.ShapeText(string(r), style.Of(style.Font(theme.FontStack), style.FontSize(bodyFontSize)), 0).Width
		total += widths[i]
	}
	band := float32(shimmerBandEm * bodyFontSize)
	spans := func() []ui.Span {
		now := theme.Now()
		highlight := now.TextSecondary
		base := now.TextMuted.Mix(highlight, shimmerBaseMix)
		sweep := min(1, loop.Get()*(1+shimmerRest))
		centre := sweep*total + (2*sweep-1)*band
		out := make([]ui.Span, len(runes))
		var x float32
		for i, r := range runes {
			mid := x + widths[i]/2
			x += widths[i]
			out[i] = ui.Span{Text: string(r), Style: style.TextColor(base.Mix(highlight, falloff((mid-centre)/band)))}
		}
		return out
	}
	return ui.Row().Style(style.MinWidth(0)).Children(func() {
		ui.Spans(spans).Style(style.FontSize(bodyFontSize), style.SingleLine(true))
	})
}

func falloff(at float32) float32 {
	stops := shimmerFalloff
	if at <= stops[0].at || at >= stops[len(stops)-1].at {
		return 0
	}
	for i := 1; i < len(stops); i++ {
		if at <= stops[i].at {
			a, b := stops[i-1], stops[i]
			return a.strength + (b.strength-a.strength)*(at-a.at)/(b.at-a.at)
		}
	}
	return 0
}
