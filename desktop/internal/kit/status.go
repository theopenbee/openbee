package kit

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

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

var readingRing = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><path fill="none" stroke="currentColor" stroke-width="5" stroke-linecap="round" d="M17 17A47 47 0 0 1 83 17M83 83A47 47 0 0 1 17 83"/></svg>`))

func photoStatus(p *ui.Painter, r ui.Rect, status string, tk theme.Tokens) {
	r.X, r.Y, r.W, r.H = r.X-2, r.Y-2, r.W+4, r.H+4
	switch status {
	case "error":
		p.Border(r, tk.Danger, 2, theme.RadiusPill)
	case "working":
		var angle float32
		if !p.ReduceMotion() {
			const period = 1400 * time.Millisecond
			angle = 360 * float32(p.Now().UnixNano()%int64(period)) / float32(period)
			p.AnimationFrameRate(30)
		}
		p.Transform(avatarPose(r, 0, 0, angle, 1, 1), func() { p.Icon(readingRing, r, tk.Accent) })
	}
}
