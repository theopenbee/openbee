package settings

import (
	"context"
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/l10n"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	usageRingSize  = 184
	usageRingHole  = 0.68
	usageRingPad   = 0.012
	usageRingPadY  = 24
	usageTotalSize = 22
	usageNoteSize  = 12
	usageDot       = 10
	usageRowGap    = 12
	usageTitleGap  = 8
	usageShareMin  = 40
)

var retentionChoices = []int{7, 30, 90, 180, 365}

func storageColor(tk theme.Tokens, i int) s.Color {
	if i < len(tk.Series) {
		return tk.Series[i]
	}
	return tk.TextMuted
}

func storageTitle(key string) string {
	switch key {
	case "execution_logs":
		return locales.StorageSettingsItemsExecutionLogsTitle()
	case "chat_uploads":
		return locales.StorageSettingsItemsChatUploadsTitle()
	case "channel_media":
		return locales.StorageSettingsItemsChannelMediaTitle()
	case "database":
		return locales.StorageSettingsItemsDatabaseTitle()
	case "workers":
		return locales.StorageSettingsItemsWorkersTitle()
	case "plugins":
		return locales.StorageSettingsItemsPluginsTitle()
	}
	return locales.StorageSettingsItemsOtherTitle()
}

func storageDescription(key string) string {
	switch key {
	case "execution_logs":
		return locales.StorageSettingsItemsExecutionLogsDescription()
	case "chat_uploads":
		return locales.StorageSettingsItemsChatUploadsDescription()
	case "channel_media":
		return locales.StorageSettingsItemsChannelMediaDescription()
	case "database":
		return locales.StorageSettingsItemsDatabaseDescription()
	case "workers":
		return locales.StorageSettingsItemsWorkersDescription()
	case "plugins":
		return locales.StorageSettingsItemsPluginsDescription()
	}
	return locales.StorageSettingsItemsOtherDescription()
}

func share(part, total int64) string {
	if total <= 0 {
		return "0%"
	}
	return strconv.Itoa(int(math.Round(float64(part)/float64(total)*100))) + "%"
}

func usageKey(u api.StorageUsage) string {
	var b strings.Builder
	b.WriteString(u.Home)
	for _, item := range u.Items {
		b.WriteString("\x00" + item.Key + "=" + strconv.FormatInt(item.Bytes, 10))
	}
	return b.String()
}

func retentionOptions(current int) []kit.SelectOption {
	days := retentionChoices
	if !slices.Contains(days, current) {
		days = append(slices.Clone(days), current)
		slices.Sort(days)
	}
	out := make([]kit.SelectOption, len(days))
	for i, n := range days {
		out[i] = kit.SelectOption{Value: strconv.Itoa(n), Text: locales.StorageSettingsCleanupDays(n)}
	}
	return out
}

func (d *Page) storage(tk theme.Tokens) {
	usage, cleanup := d.s.StorageUsage, d.s.StorageCleanup
	if usage.Loaded {
		usage.Invalidate()
	}
	d.ensure(usage.Ensure, cleanup.Ensure)
	ui.Column().Style(s.MinWidth(0), s.Gap(formGap)).Children(func() {
		d.usageGroup(tk, usage)
		d.cleanupGroup(tk, cleanup)
	})
}

func (d *Page) usageGroup(tk theme.Tokens, r *store.Resource[api.StorageUsage]) {
	load := loadOf(d.s, r)
	home := store.Get(d.s, func() string { return r.Data.Home })
	ui.Column().Style(s.MinWidth(0), s.Gap(groupGap)).Children(func() {
		ui.Row().Style(s.MinWidth(0), s.Align(s.Start), s.Justify(s.SpaceBetween), s.Gap(rowGapNarrow)).Children(func() {
			ui.Column().Style(s.MinWidth(0), s.Grow(1), s.Shrink(1), s.Gap(headingGap)).Children(func() {
				heading(locales.StorageSettingsUsageTitle)
				ui.Text(func() string {
					if h := home(); h != "" {
						return locales.StorageSettingsUsageDescription(h)
					}
					return locales.StorageSettingsUsageLoading()
				}).Style(s.TextColor(tk.TextSecondary)).Selectable()
			})
			kit.Button(tk, locales.StorageSettingsUsageRefresh, kit.ButtonOpts{
				Variant: kit.Secondary, Size: kit.SizeSM, Loading: loading(d.s, r),
			}).OnClick(r.Invalidate)
		})
		ui.DynamicOn(load.Get, func(l loadState) {
			switch {
			case l.failed:
				kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: locales.StorageSettingsUsageLoadError(), Body: l.err,
					ActionLabel: locales.CommonRetry(), ActionLoading: loading(d.s, r), OnAction: r.Invalidate})
			case !l.loaded:
				d.formSkeleton(tk, 1, 2, 2)
			default:
				ui.DynamicOn(store.Get(d.s, func() string { return usageKey(r.Data) }), func(string) {
					d.usageCard(tk, r.Data)
				})
			}
		})
	})
}

func (d *Page) usageCard(tk theme.Tokens, u api.StorageUsage) {
	card(tk, func() {
		ui.Row().Style(s.Justify(s.Center), s.Padding(usageRingPadY, d.rowPadX())).Children(func() {
			usageRing(tk, u)
		})
		for i, item := range u.Items {
			ui.Row().Style(s.MinWidth(0), s.Align(s.Center), s.Gap(usageRowGap), s.Padding(d.rowEdges),
				s.BorderWidth(cardBorder, 0, 0, 0), s.BorderColor(tk.BorderSubtle)).Children(func() {
				ui.Box().Style(s.Width(usageDot), s.Height(usageDot), s.NoShrink(true), s.Radius(theme.RadiusPill), s.Background(storageColor(tk, i)))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(inlineTextGap)).Children(func() {
					ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(usageTitleGap), s.MinWidth(0)).Children(func() {
						ui.Text(storageTitle(item.Key)).Style(s.FontSize(rowTitleSize), s.FontWeight(s.Weight(mediumWeight))).Role(ui.RoleHeading).Level(3)
						if item.Cleanable {
							kit.SmallBadge(tk, locales.StorageSettingsUsageCleanable(), kit.ToneInfo)
						}
					})
					ui.Text(storageDescription(item.Key)).Style(s.TextColor(tk.TextSecondary))
				})
				ui.Column().Style(s.NoShrink(true), s.Align(s.End), s.Gap(inlineTextGap)).Children(func() {
					ui.Text(model.FormatBytes(item.Bytes)).Style(s.FontWeight(s.Weight(mediumWeight)), s.FontFeatures("tnum"), s.NoWrap(true))
					ui.Text(share(item.Bytes, u.TotalBytes)).Style(s.FontSize(usageNoteSize), s.TextColor(tk.TextMuted), s.FontFeatures("tnum"), s.NoWrap(true), s.MinWidth(usageShareMin), s.TextAlign(s.End))
				})
			})
		}
	})
}

func usageRing(tk theme.Tokens, u api.StorageUsage) {
	values := make([]float64, len(u.Items))
	for i, item := range u.Items {
		values[i] = float64(item.Bytes)
	}
	arcs := chart.Pie(values, usageRingPad)
	outer := float32(usageRingSize) / 2
	inner := outer * usageRingHole
	ring := ui.ZStack().Role(ui.RoleImage).Label(locales.StorageSettingsUsageChartLabel()).Style(s.Width(usageRingSize), s.Height(usageRingSize), s.NoShrink(true))
	ring.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		if u.TotalBytes <= 0 {
			p.FillPath(chart.Sector(cx, cy, inner, outer, chart.Slice{Start: 0, End: 1}), tk.SurfaceMuted)
			return
		}
		for i, sl := range arcs {
			p.FillPath(chart.Sector(cx, cy, inner, outer, sl), storageColor(tk, i))
		}
	})
	ring.Children(func() {
		ui.Column().Style(s.Align(s.Center), s.MaxWidth(inner*2)).Children(func() {
			ui.Text(locales.StorageSettingsUsageTotal()).Style(s.FontSize(usageNoteSize), s.TextColor(tk.TextMuted), s.SingleLine(true))
			ui.Text(model.FormatBytes(u.TotalBytes)).Style(s.FontSize(usageTotalSize), s.FontWeight(s.Weight(mediumWeight)), s.FontFeatures("tnum"), s.SingleLine(true))
		})
	})
}

type cleanupState struct {
	enabled *ui.Signal[bool]
	days    *ui.Signal[string]
	status  *ui.Signal[saveStatus]
	failure *ui.Signal[string]
	confirm *ui.Signal[bool]
	running *ui.Signal[bool]
	runErr  *ui.Signal[string]
}

func newCleanupState() *cleanupState {
	return &cleanupState{
		enabled: ui.NewSignal(false), days: ui.NewSignal(""),
		status: ui.NewSignal(statusIdle), failure: ui.NewSignal(""),
		confirm: ui.NewSignal(false), running: ui.NewSignal(false), runErr: ui.NewSignal(""),
	}
}

func (c *cleanupState) retention() int {
	n, _ := strconv.Atoi(c.days.Get())
	return n
}

func (c *cleanupState) edited() {
	if v := c.status.Peek(); v == statusError {
		c.status.Set(statusIdle)
		c.failure.Set("")
	}
}

func (d *Page) cleanupGroup(tk theme.Tokens, r *store.Resource[api.StorageCleanup]) {
	load := loadOf(d.s, r)
	ui.Column().Style(s.MinWidth(0), s.Gap(groupGap)).Children(func() {
		ui.Column().Style(s.MinWidth(0), s.Gap(headingGap)).Children(func() {
			heading(locales.StorageSettingsCleanupTitle)
			ui.Text(locales.StorageSettingsCleanupDescription).Style(s.TextColor(tk.TextSecondary))
		})
		ui.DynamicOn(load.Get, func(l loadState) {
			switch {
			case l.failed:
				kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: locales.StorageSettingsCleanupLoadError(), Body: l.err,
					ActionLabel: locales.CommonRetry(), ActionLoading: loading(d.s, r), OnAction: r.Invalidate})
			case !l.loaded:
				d.formSkeleton(tk, 1, 2, 2)
			default:
				d.cleanupForm(tk, r)
			}
		})
	})
}

func (d *Page) cleanupForm(tk theme.Tokens, r *store.Resource[api.StorageCleanup]) {
	st := newCleanupState()
	saved := store.Get(d.s, func() api.StorageCleanup { return r.Data })
	ui.Watch(saved, func(v, _ api.StorageCleanup) {
		st.enabled.Set(v.Enabled)
		st.days.Set(strconv.Itoa(v.RetentionDays))
	})
	dirty := func() bool {
		v := saved()
		return st.enabled.Get() != v.Enabled || st.retention() != v.RetentionDays
	}
	saving := func() bool { return st.status.Get() == statusSaving }
	options := ui.NewMemoFunc(func() []kit.SelectOption { return retentionOptions(st.retention()) }, slices.Equal)
	submit := func() {
		if !ui.Untrack(dirty) || saving() {
			return
		}
		st.failure.Set("")
		st.status.Set(statusSaving)
		next := api.StorageCleanup{Enabled: st.enabled.Peek(), RetentionDays: ui.Untrack(st.retention)}
		d.s.SaveStorageCleanup(next, func(err error) {
			switch {
			case errors.Is(err, context.Canceled):
				st.status.Set(statusIdle)
			case err != nil:
				st.failure.Set(l10n.ErrorText(err))
				st.status.Set(statusError)
			default:
				st.status.Set(statusIdle)
				d.s.Toast(kit.Toast{Tone: kit.ToneSuccess, Title: locales.StorageSettingsCleanupSaved()})
			}
		})
	}
	ui.Column().Style(s.MinWidth(0), s.Gap(groupGap)).Children(func() {
		card(tk, func() {
			kit.SwitchRow(tk, st.enabled, locales.StorageSettingsCleanupEnabledTitle(), locales.StorageSettingsCleanupEnabledDescription(), saving).
				Style(s.MinHeight(switchRowMinH), s.Padding(d.rowEdges)).OnChange(st.edited)
			d.row(tk, false, locales.StorageSettingsCleanupRetentionTitle(), locales.StorageSettingsCleanupRetentionDescription(), func() {
				kit.Select(tk, st.days, locales.StorageSettingsCleanupRetentionLabel(), options.Get, "").Disabled(saving).OnChange(st.edited)
			})
			d.inlineRow(tk, false, locales.StorageSettingsRunTitle(), func() string { return locales.StorageSettingsRunDescription(st.retention()) }, func() {
				kit.Button(tk, locales.StorageSettingsRunAction, kit.ButtonOpts{Variant: kit.Secondary}).OnClick(func() {
					st.runErr.Set("")
					st.confirm.Set(true)
				})
			})
		})
		ui.DynamicOn(func() notice {
			if st.status.Get() == statusError {
				return notice{shown: true, text: st.failure.Get()}
			}
			return notice{}
		}, func(n notice) {
			if n.shown {
				kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: locales.StorageSettingsCleanupSaveError(), Body: n.text})
			}
		})
		ui.Row().Style(s.Justify(s.End)).Children(func() {
			kit.Button(tk, locales.StorageSettingsCleanupSave, kit.ButtonOpts{Loading: saving, Disabled: kit.Not(dirty)}).OnClick(submit)
		})
	})
	d.runCleanupDialog(tk, st)
}

func (d *Page) runCleanupDialog(tk theme.Tokens, st *cleanupState) {
	run := func() {
		if st.running.Peek() {
			return
		}
		days := ui.Untrack(st.retention)
		st.running.Set(true)
		st.runErr.Set("")
		d.s.RunStorageCleanup(days, func(res api.StorageCleanupResult, err error) {
			st.running.Set(false)
			switch {
			case errors.Is(err, context.Canceled):
			case err != nil:
				st.runErr.Set(l10n.ErrorText(err))
			default:
				st.confirm.Set(false)
				title := locales.StorageSettingsRunNothing(days)
				if res.Files > 0 {
					title = locales.StorageSettingsRunDone(res.Files, model.FormatBytes(res.Bytes))
				}
				d.s.Toast(kit.Toast{Tone: kit.ToneSuccess, Title: title})
			}
		})
	}
	ui.DynamicOn(st.retention, func(days int) {
		kit.Dialog(tk, st.confirm, kit.DialogOpts{
			Title:       locales.StorageSettingsRunConfirmTitle(days),
			Description: locales.StorageSettingsRunConfirmDescription(days),
			Locked:      st.running.Get,
			Footer: func() {
				kit.Button(tk, locales.CommonCancel, kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeMD, Disabled: st.running.Get}).
					OnClick(func() { st.confirm.Set(false) })
				kit.Button(tk, locales.StorageSettingsRunConfirm, kit.ButtonOpts{Variant: kit.Danger, Size: kit.SizeMD, Loading: st.running.Get}).
					OnClick(run)
			},
		}, func() {
			ui.DynamicOn(st.runErr.Get, func(text string) {
				if text == "" {
					ui.Box().Style(s.MarginTop(-dialogFooterGap))
					return
				}
				kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: locales.StorageSettingsRunError(), Body: text})
			})
		})
	})
}
