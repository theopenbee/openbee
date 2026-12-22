package chat

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views/execution"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	handoffMaxWidth = 448
	handoffPadX     = 16
	handoffPadY     = 14
	handoffGap      = 12
	handoffLineGap  = 4
	handoffTitleGap = 6
	handoffArrow    = 16
	handoffNudge    = 2
	handoffDimmed   = 0.3
	handoffPreview  = 3
	taskRowGap      = 8
	taskRowTop      = 4
	taskCountdown   = "countdown"
	taskScheduled   = "scheduled"
	runRowHeight    = 44
	runRowGap       = 8
	runLinkGap      = 2
	runGlyph        = 14
)

func taskTypeLabel(taskType string) string {
	switch taskType {
	case taskCountdown:
		return locales.ChatTaskTypeCountdown()
	case taskScheduled:
		return locales.ChatTaskTypeScheduled()
	}
	return ""
}

func (v *View) handoffCard(tk theme.Tokens, cid string, m model.Message) {
	info := m.Handoff
	inner := theme.Concentric(theme.RadiusPanel, 1)
	ui.Column().Style(style.Width(style.Percent(100)), style.MaxWidth(handoffMaxWidth), style.MinWidth(0), style.Radius(theme.RadiusPanel), style.Background(tk.Surface), style.BorderWidth(1), style.BorderColor(tk.Border)).Children(func() {
		if info.Run == nil {
			v.handoffTask(tk, m, corners(inner, inner))
			return
		}
		v.handoffTask(tk, m, corners(inner, 0))
		v.handoffRun(tk, cid, *info.Run, info.TaskType == taskScheduled, corners(0, inner))
	})
}

func (v *View) handoffTask(tk theme.Tokens, m model.Message, radius []float32) {
	info := m.Handoff
	known := ui.NewMemo(store.Get(v.s, func() bool {
		_, ok := v.s.Worker(info.WorkerID)
		return ok
	}))
	title := store.Get(v.s, func() string {
		name := locales.ChatDeletedWorker()
		if w, ok := v.s.Worker(info.WorkerID); ok {
			name = w.Name
		}
		return locales.ChatHandedOffTo(name)
	})
	ui.DynamicOn(known.Get, func(known bool) {
		b := ui.ButtonBase().Label(title).Disabled(!known).Style(style.Align(style.Start), style.Justify(style.Start), style.Gap(handoffGap), style.Padding(handoffPadY, handoffPadX), style.MinWidth(0),
			style.Radius(radius[0], radius[1], radius[2], radius[3]), style.Background(tk.SurfaceMuted.Alpha(0)), fadeColors).Group()
		if known {
			param := route.Param(info.ConversationID)
			if param == "" {
				param = info.WorkerID
			}
			b.Style(style.Hover(style.Background(tk.SurfaceMuted))).OnClick(func() { v.nav.Push(route.Chat(param)) })
		} else {
			b.Style(style.Disabled(style.Opacity(handoffDimmed)), style.Cursor(style.CursorNotAllowed))
		}
		b.Children(func() {
			if known {
				kit.WorkerAvatar(tk, v.avatarData(info.WorkerID), kit.AvatarMD, false)
			} else {
				kit.UnknownAvatar(tk, kit.AvatarMD)
			}
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(handoffLineGap), style.Align(style.Start)).Children(func() {
				ui.Row().Style(style.Gap(handoffTitleGap), style.MinWidth(0), style.MaxWidth(style.Percent(100))).Children(func() {
					ui.Text(title).Style(style.FontSize(bodySize), style.FontWeight(style.Weight(mediumWeight)), style.TextColor(tk.Foreground), style.SingleLine(true), style.MinWidth(0))
					if known {
						ui.Icon(icons.Get("arrow-right")).Style(style.Width(handoffArrow), style.Height(handoffArrow), style.NoShrink(true), style.TextColor(tk.TextSecondary),
							style.GroupHover(style.X(handoffNudge)), fadePose)
					}
				})
				if preview := model.HandoffPreview(m.Content); preview != "" {
					ui.Text(preview).Style(style.FontSize(bodySize), style.TextColor(tk.TextSecondary), style.MaxLines(handoffPreview))
				}
				if label := taskTypeLabel(info.TaskType); label != "" {
					ui.Row().Style(style.Gap(taskRowGap), style.Wrap(true), style.MinWidth(0), style.Margin(taskRowTop, 0, 0, 0)).Children(func() {
						kit.SmallBadge(tk, label, kit.ToneNeutral)
						if info.CronExpr != "" {
							ui.Text(info.CronExpr).Style(style.Font(theme.FontMono), style.FontSize(metaSize), style.TextColor(tk.TextSecondary), style.SingleLine(true), style.MinWidth(0))
						}
					})
				}
			})
		})
	})
}

func corners(top, bottom float32) []float32 {
	return []float32{top, top, bottom, bottom}
}

func (v *View) handoffRun(tk theme.Tokens, cid string, run api.ExecutionSummary, latest bool, radius []float32) {
	label := execution.RunLabel(run, latest)
	show := locales.ExecutionShow()
	fg := style.Of(style.TextColor(tk.TextSecondary), style.GroupHover(style.TextColor(tk.Foreground)), style.GroupPressed(style.TextColor(tk.Foreground)))
	if run.Status == model.ExecutionFailed {
		fg = style.TextColor(tk.Danger)
	}
	ui.ButtonBase().Label(show).Description(label).Style(style.Height(runRowHeight), style.MinWidth(0), style.Align(style.Center), style.Justify(style.Start), style.Gap(runRowGap), style.Padding(0, handoffPadX, 0, handoffPadX), style.BorderColor(tk.Border), style.FontSize(metaSize), style.BorderWidth(1, 0, 0, 0),
		style.Radius(radius[0], radius[1], radius[2], radius[3]), style.Background(tk.SurfaceMuted.Alpha(0)),
		style.Hover(style.Background(tk.SurfaceMuted)), style.Pressed(style.Background(tk.SurfaceMuted)), fadeColors,
	).Group().OnClick(func() { v.showRun(cid, run.ID) }).Children(func() {
		runStatusIcon(tk, run.Status)
		ui.Text(label).Style(fg, fadeColors, style.SingleLine(true), style.Shrink(1), style.MinWidth(0))
		ui.Box().Style(style.Grow(1))
		ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(runLinkGap), style.TextColor(tk.Foreground)).Children(func() {
			ui.Text(show).Style(style.FontWeight(style.Weight(mediumWeight)), style.SingleLine(true))
			ui.Icon(icons.Get("chevron-right")).Style(style.Width(runGlyph), style.Height(runGlyph))
		})
	})
}

func runStatusIcon(tk theme.Tokens, status string) {
	switch status {
	case model.ExecutionRunning:
		kit.Spinner(tk, runGlyph).Style(style.TextColor(tk.TextSecondary))
	case model.ExecutionCompleted:
		ui.Icon(icons.Get("check")).Style(style.Width(runGlyph), style.Height(runGlyph), style.NoShrink(true), style.TextColor(tk.Success))
	default:
		ui.Icon(icons.Get("circle-alert")).Style(style.Width(runGlyph), style.Height(runGlyph), style.NoShrink(true), style.TextColor(tk.Danger))
	}
}
