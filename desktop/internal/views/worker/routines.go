package worker

import (
	"cmp"
	"net/http"
	"slices"
	"strings"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/l10n"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views/execution"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	routinePadX    = 14
	routinePadY    = 12
	routineGap     = 10
	routineLineGap = 3
	routineMetaGap = 6
	routineGlyph   = 16
	routineRunIcon = 12
	routineNudge   = 2
	taskCountdown  = "countdown"
	metaDot        = "·"
)

type routine struct {
	id, instruction, kind, cron string
	next                        int64
	runID, runStatus            string
	runStarted, runCompleted    int64
	first                       bool
}

func routines(tasks []api.WorkerTask) []routine {
	out := make([]routine, 0, len(tasks))
	for _, t := range tasks {
		r := routine{id: t.ID, instruction: strings.Join(strings.Fields(t.Instruction), " "), kind: t.Type, cron: t.CronExpr, next: nextRun(t)}
		if run := t.LastRun; run != nil {
			r.runID, r.runStatus, r.runStarted = run.ID, run.Status, run.StartedAt
			if run.CompletedAt != nil {
				r.runCompleted = *run.CompletedAt
			}
		}
		out = append(out, r)
	}
	slices.SortStableFunc(out, func(a, b routine) int {
		switch {
		case a.next == b.next:
			return 0
		case a.next == 0:
			return 1
		case b.next == 0:
			return -1
		}
		return cmp.Compare(a.next, b.next)
	})
	if len(out) > 0 {
		out[0].first = true
	}
	return out
}

func nextRun(t api.WorkerTask) int64 {
	switch {
	case t.NextRunAt != nil:
		return *t.NextRunAt
	case t.ScheduledAt != nil:
		return *t.ScheduledAt
	}
	return 0
}

func (x routine) run() api.ExecutionSummary {
	run := api.ExecutionSummary{ID: x.runID, Status: x.runStatus, StartedAt: x.runStarted}
	if x.runCompleted != 0 {
		completed := x.runCompleted
		run.CompletedAt = &completed
	}
	return run
}

func (p *Panel) routines(tk theme.Tokens, cid, id string) {
	r := p.s.WorkerRoutines(id)
	ensure(p.s, r.Ensure)
	items := ui.NewMemoFunc(store.Get(p.s, func() []routine { return routines(r.Data) }), slices.Equal)
	failed := ui.NewMemo(store.Get(p.s, func() string {
		if r.Loaded || r.Err == nil || api.IsStatus(r.Err, http.StatusNotFound) {
			return ""
		}
		return l10n.ErrorText(r.Err)
	}))
	ui.DynamicOn(failed.Get, func(text string) {
		if text != "" {
			kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: locales.WorkerRoutinesLoadError(), Body: text,
				ActionLabel: locales.CommonRetry(), OnAction: r.Invalidate})
		}
	})
	ui.Show(func() bool { return len(items.Get()) > 0 }, func() {
		ui.Column().Style(style.MinWidth(0), style.Gap(tabsGap)).Children(func() {
			heading(locales.WorkerRoutines(), 3)
			card(tk).Children(func() {
				ui.For(items, func(x routine) string { return x.id }, func(x routine) { p.routineRow(tk, cid, x) })
			})
		})
	})
}

func (p *Panel) routineRow(tk theme.Tokens, cid string, x routine) {
	c := ui.Current()
	next := func() string {
		return locales.WorkerRoutinesNext(model.MessageTime(x.next, c.Now(), i18n.Locale()))
	}
	var row ui.Element
	if x.runID == "" {
		row = ui.Row()
	} else {
		row = ui.ButtonBase().Label(x.instruction).Description(execution.RunLabel(x.run(), true)).
			Style(style.Background(tk.SurfaceMuted.Alpha(0)), style.Hover(style.Background(tk.SurfaceMuted)), style.Pressed(style.Background(tk.SurfaceMuted)), fastColors).
			Group().OnClick(func() { p.nav.Push(route.ChatRun(route.Param(cid), x.runID)) })
	}
	row.Style(style.Align(style.Start), style.Justify(style.Start), style.Gap(routineGap), style.Padding(routinePadY, routinePadX), style.MinWidth(0), style.BorderColor(tk.Border))
	if !x.first {
		row.Style(style.BorderWidth(1, 0, 0, 0))
	}
	icon := "repeat"
	if x.kind == taskCountdown {
		icon = "clock"
	}
	row.Children(func() {
		ui.Icon(icons.Get(icon)).Style(style.Width(routineGlyph), style.Height(routineGlyph), style.NoShrink(true), style.TextColor(tk.TextSecondary), style.AlignSelf(style.Start), style.Margin(routineNudge, 0, 0, 0))
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(routineLineGap), style.Align(style.Start)).Children(func() {
			ui.Text(x.instruction).Style(style.SingleLine(true), style.MinWidth(0), style.MaxWidth(style.Percent(100)))
			ui.Row().Style(style.Gap(routineMetaGap), style.Align(style.Center), style.MinWidth(0), style.MaxWidth(style.Percent(100)), style.FontSize(runMetaSize), style.TextColor(tk.TextSecondary)).Children(func() {
				switch {
				case x.cron != "":
					ui.Text(x.cron).Style(style.Font(theme.FontMono), style.SingleLine(true), style.NoShrink(true))
				case x.kind == taskCountdown:
					ui.Text(locales.ChatTaskTypeCountdown()).Style(style.SingleLine(true), style.NoShrink(true))
				}
				if x.next > 0 {
					if x.cron != "" || x.kind == taskCountdown {
						ui.Text(metaDot)
					}
					ui.Text(next).Style(style.FontFeatures("tnum"), style.SingleLine(true), style.MinWidth(0))
				}
			})
			if x.runID != "" {
				ui.Row().Style(style.Gap(routineMetaGap), style.Align(style.Center), style.MinWidth(0), style.MaxWidth(style.Percent(100)), style.FontSize(runMetaSize)).Children(func() {
					runMark(tk, x.runStatus)
					label := ui.Text(execution.RunLabel(x.run(), true)).Style(style.SingleLine(true), style.MinWidth(0), style.TextColor(tk.TextSecondary))
					if x.runStatus == model.ExecutionFailed {
						label.Style(style.TextColor(tk.Danger))
					}
				})
			}
		})
		if x.runID != "" {
			ui.Icon(icons.Get("chevron-right")).Style(style.Width(routineGlyph), style.Height(routineGlyph), style.NoShrink(true), style.AlignSelf(style.Center), style.TextColor(tk.TextSecondary),
				style.GroupHover(style.TextColor(tk.Foreground)))
		}
	})
}

func runMark(tk theme.Tokens, status string) {
	switch status {
	case model.ExecutionRunning:
		kit.Spinner(tk, routineRunIcon).Style(style.TextColor(tk.TextSecondary))
	case model.ExecutionCompleted:
		ui.Icon(icons.Get("check")).Style(style.Width(routineRunIcon), style.Height(routineRunIcon), style.NoShrink(true), style.TextColor(tk.Success))
	default:
		ui.Icon(icons.Get("circle-alert")).Style(style.Width(routineRunIcon), style.Height(routineRunIcon), style.NoShrink(true), style.TextColor(tk.Danger))
	}
}
