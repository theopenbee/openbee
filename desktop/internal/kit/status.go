package kit

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	statusRing       = 2
	statusPingPeriod = time.Second
	statusPingSpan   = 0.75
	statusPingScale  = 2
	statusPingAlpha  = 0.6
)

var pingEase = ui.CubicBezier(0, 0, 0.2, 1)

func statusColor(tk theme.Tokens, status string) s.Color {
	switch status {
	case "idle":
		return tk.Success
	case "working":
		return tk.Accent
	case "error":
		return tk.Danger
	}
	return tk.BorderStrong
}

func statusLabel(status string) string {
	switch status {
	case "idle":
		return locales.StatusesIdle()
	case "working":
		return locales.StatusesWorking()
	case "error":
		return locales.StatusesError()
	}
	return ""
}

func StatusDot[T ui.StringValue](tk theme.Tokens, status T, d float32) ui.Element {
	read := Str(status)
	dot := ui.Box().Style(
		s.Width(d), s.Height(d), s.NoShrink(true), s.Radius(theme.RadiusPill),
		s.Background(func() s.Color { return statusColor(tk, read()) }),
		s.Shadow(s.BoxShadow{Spread: statusRing, Color: tk.Surface}),
	)
	label := func() string { return statusLabel(read()) }
	Tooltip(tk, dot.Label(label).Role(ui.RoleImage), label)
	return dot.Children(func() {
		ui.Show(func() bool { return read() == "working" }, func() {
			ping(statusColor(tk, "working"))
		})
	})
}

func ping(fill s.Color) {
	span := time.Duration(float64(statusPingPeriod) * statusPingSpan)
	scale := ui.Keyframes([]ui.Keyframe{{Value: 1}, {At: span, Value: statusPingScale, Ease: pingEase}, {At: statusPingPeriod, Value: statusPingScale}}, busyLoop)
	fade := ui.Keyframes([]ui.Keyframe{{Value: statusPingAlpha}, {At: span, Value: 0, Ease: pingEase}, {At: statusPingPeriod, Value: 0}}, busyLoop)
	ui.Box().Style(fillParent, s.Radius(theme.RadiusPill), s.Background(fill), ui.LiveOpacity(fade), ui.LivePose(ui.AnimatedPose{Scale: scale}))
}
