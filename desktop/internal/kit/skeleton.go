package kit

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/theme"
)

const (
	skeletonPulse = 1800 * time.Millisecond
	skeletonDim   = 0.52
	skeletonMix   = 0.38
)

func SkeletonBar(tk theme.Tokens, w, h float32) ui.Element {
	e := ui.Box().Style(s.Height(h), s.NoShrink(true), s.Radius(theme.RadiusControl), s.Background(skeletonFill(tk)))
	if w > 0 {
		e.Style(s.Width(w))
	}
	return pulse(e)
}

func SkeletonCircle(tk theme.Tokens, d float32) ui.Element {
	return pulse(ui.Box().Style(s.Width(d), s.Height(d), s.NoShrink(true), s.Radius(theme.RadiusPill), s.Background(skeletonFill(tk))))
}

func skeletonFill(tk theme.Tokens) s.Color {
	return tk.Surface.Mix(tk.BorderStrong, skeletonMix)
}

func pulse(e ui.Element) ui.Element {
	loop := Forever(skeletonPulse, ui.Bounce(ui.EaseInOut))
	return e.Style(ui.LiveOpacity(func() float32 { return 1 - (1-skeletonDim)*loop.Get() }))
}
