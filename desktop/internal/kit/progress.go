package kit

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/theme"
)

const (
	progressGap   = 8
	progressGlyph = 16
)

func OperationProgress(tk theme.Tokens, label string, started time.Time) ui.Element {
	now := Clock(func(now time.Time) time.Duration { return untilNextSecond(started, now) })
	return ui.Row().Style(s.MinHeight(theme.ControlSM), s.Align(s.Center), s.Gap(progressGap)).Role(ui.RoleStatus).Children(func() {
		Spinner(tk, progressGlyph).Style(s.TextColor(tk.TextSecondary))
		Shimmer(label)
		ui.Text(func() string { return model.Elapsed(started, now.Get()) }).Style(s.FontSize(bodyFontSize), s.FontFeatures("tnum"), s.TextColor(tk.TextSecondary), s.SingleLine(true))
	})
}

func Clock(next func(now time.Time) time.Duration) *ui.Signal[time.Time] {
	c := ui.Current()
	now := ui.NewSignal(c.Now())
	var cancel func()
	var tick func()
	tick = func() {
		now.Set(c.Now())
		cancel = c.After(next(c.Now()), tick)
	}
	cancel = c.After(next(c.Now()), tick)
	ui.OnCleanup(func() { cancel() })
	return now
}

func untilNextSecond(started, now time.Time) time.Duration {
	if started.IsZero() || now.Before(started) {
		return time.Second
	}
	return time.Second - now.Sub(started)%time.Second
}
