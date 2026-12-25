package settings

import (
	"context"
	"errors"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/l10n"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	savedFlash    = 2400 * time.Millisecond
	formGap       = 40
	groupGap      = 16
	headingGap    = 4
	headingSize   = 16
	rowTitleSize  = 14
	mediumWeight  = 500
	rowPadY       = 20
	rowPadXNarrow = 16
	rowPadXWide   = 24
	rowGapNarrow  = 16
	rowGapWide    = 32
	rowLabelWidth = 224
	rowTextGap    = 4
	containerLG   = 512
	container2XL  = 672
	cardBorder    = 1
	skeletonHead  = 128
	skeletonHeadH = 20
	skeletonName  = 96
	skeletonLine  = 160
	skeletonLineH = 16
	skeletonText  = 8
	skeletonField = 44
)

type saveStatus int

const (
	statusIdle saveStatus = iota
	statusSaving
	statusSaved
	statusError
)

type notice struct {
	shown bool
	text  string
}

type systemState struct {
	engine    *ui.Signal[string]
	engineSet *ui.Signal[bool]
	status    *ui.Signal[saveStatus]
	failure   *ui.Signal[string]
	flash     *ui.Signal[bool]
	stopFlash func()
}

func newSystemState() *systemState {
	return &systemState{
		engine: ui.NewSignal(""), engineSet: ui.NewSignal(false),
		status: ui.NewSignal(statusIdle), failure: ui.NewSignal(""), flash: ui.NewSignal(false),
		stopFlash: func() {},
	}
}

func (st *systemState) edited() {
	if v := st.status.Peek(); v == statusSaved || v == statusError {
		st.status.Set(statusIdle)
		st.failure.Set("")
	}
}

func (d *Page) system(tk theme.Tokens) {
	r := d.s.SystemConfigs
	d.ensure(r.Ensure, d.s.Config.Ensure)
	st := newSystemState()
	ui.OnCleanup(func() { st.stopFlash() })
	load := loadOf(d.s, r)
	ui.Column().Style(s.MinWidth(0)).Children(func() {
		ui.DynamicOn(load.Get, func(l loadState) {
			switch {
			case l.failed:
				kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: locales.SystemSettingsLoadError(), Body: l.err,
					ActionLabel: locales.CommonRetry(), ActionLoading: loading(d.s, r), OnAction: r.Invalidate})
			case !l.loaded:
				d.formSkeleton(tk, 1)
			default:
				d.systemForm(tk, st)
			}
		})
	})
}

func (d *Page) systemForm(tk theme.Tokens, st *systemState) {
	c := ui.Current()
	r := d.s.SystemConfigs
	saved := store.Get(d.s, func() string { return r.Data[model.KeyDefaultEngine] })
	engines := ui.NewMemoFunc(store.Get(d.s, func() []api.EngineInfo { return model.EnabledEngines(d.s.Config.Data) }), sameDeep)
	dirty := ui.NewMemo(func() bool { return st.engineSet.Get() && st.engine.Get() != saved() })
	saving := func() bool { return st.status.Get() == statusSaving }
	ui.Watch(saved, func(v, _ string) {
		if !st.engineSet.Peek() {
			st.engine.Set(v)
		}
	})
	submit := func() {
		if !dirty.Peek() || st.status.Peek() == statusSaving {
			return
		}
		st.failure.Set("")
		st.status.Set(statusSaving)
		d.s.SaveSystemConfigs(map[string]string{model.KeyDefaultEngine: st.engine.Peek()}, func(err error) { st.finish(c, err) })
	}
	ui.Column().Style(s.MinWidth(0), s.Gap(formGap)).Children(func() {
		d.engineGroup(tk, st, saved, engines, saving)
		problem := func() notice {
			if st.status.Get() == statusError {
				return notice{shown: true, text: st.failure.Get()}
			}
			return notice{}
		}
		ui.DynamicOn(problem, func(n notice) {
			if n.shown {
				kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: locales.SystemSettingsSaveError(), Body: n.text})
			}
		})
		saveButton(tk, st, dirty, submit)
	})
}

func (st *systemState) finish(c *ui.Context, err error) {
	switch {
	case errors.Is(err, context.Canceled):
		st.status.Set(statusIdle)
	case err != nil:
		st.failure.Set(l10n.ErrorText(err))
		st.status.Set(statusError)
	default:
		st.engineSet.Set(false)
		st.status.Set(statusSaved)
		st.stopFlash()
		st.flash.Set(true)
		st.stopFlash = c.After(savedFlash, func() { st.flash.Set(false) })
	}
}

func saveButton(tk theme.Tokens, st *systemState, dirty *ui.Memo[bool], submit func()) {
	showSaved := func() bool { return st.status.Get() == statusSaved && st.flash.Get() }
	disabled := func() bool { return !dirty.Get() && st.status.Get() != statusError }
	ui.Row().Style(s.Justify(s.End)).Children(func() {
		ui.DynamicOn(showSaved, func(saved bool) {
			opts := kit.ButtonOpts{Loading: func() bool { return st.status.Get() == statusSaving }, Disabled: disabled}
			text := locales.SystemSettingsSave
			if saved {
				text, opts.Icon = locales.SystemSettingsSaved, "check"
			}
			kit.Button(tk, text, opts).OnClick(submit)
		})
	})
}

func (d *Page) engineGroup(tk theme.Tokens, st *systemState, saved func() string, engines *ui.Memo[[]api.EngineInfo], saving func() bool) {
	options := ui.NewMemoFunc(func() []kit.SelectOption { return kit.EngineOptions(engines.Get(), saved()) }, slices.Equal)
	none := func() bool { return len(engines.Get()) == 0 }
	help := func() string {
		if none() {
			return locales.WorkersFormNoEngine()
		}
		return ""
	}
	ui.Column().Style(s.MinWidth(0), s.Gap(groupGap)).Children(func() {
		heading(locales.SystemSettingsEngineSectionTitle)
		card(tk, func() {
			d.row(tk, true, locales.SystemSettingsEngineSectionRowTitle(), locales.SystemSettingsEngineSectionDescription(), func() {
				label := locales.SystemSettingsEngineSectionLabel()
				kit.Field(tk, label, help, "", func() {
					kit.Select(tk, st.engine, label, options.Get, "").Disabled(kit.Either(saving, none)).
						OnChange(func() {
							st.engineSet.Set(true)
							st.edited()
						})
				})
			})
		})
	})
}

func heading[T ui.StringValue](text T) ui.Element {
	return ui.Text(text).Style(s.FontSize(headingSize), s.FontWeight(s.Weight(mediumWeight))).Role(ui.RoleHeading).Level(2)
}

func card(tk theme.Tokens, rows func()) ui.Element {
	return ui.Column().Style(s.MinWidth(0), s.Overflow(s.Clip), s.Radius(theme.RadiusInset), s.BorderWidth(cardBorder), s.BorderColor(tk.Border), s.Background(tk.Surface)).Children(rows)
}

func (d *Page) rowPadX() float32 {
	if d.contentWidth() >= containerLG {
		return rowPadXWide
	}
	return rowPadXNarrow
}

func (d *Page) rowWide() bool {
	return d.contentWidth() >= container2XL
}

func (d *Page) row(tk theme.Tokens, first bool, title, description string, control func()) {
	row := ui.Column().Style(
		s.MinWidth(0), s.Gap(rowGapNarrow), s.Padding(d.rowEdges),
		s.When(d.rowWide, s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(rowGapWide)),
	)
	if !first {
		row.Style(s.BorderWidth(cardBorder, 0, 0, 0), s.BorderColor(tk.BorderSubtle))
	}
	row.Children(func() {
		ui.Column().Style(s.MinWidth(0), s.Gap(rowTextGap), s.When(d.rowWide, s.Width(rowLabelWidth), s.Shrink(1))).Children(func() {
			ui.Text(title).Style(s.FontSize(rowTitleSize), s.FontWeight(s.Weight(mediumWeight))).Role(ui.RoleHeading).Level(3)
			ui.Text(description).Style(s.TextColor(tk.TextSecondary))
		})
		ui.Column().Style(s.MinWidth(0), s.Grow(1)).Children(control)
	})
}

func (d *Page) formSkeleton(tk theme.Tokens, groups ...int) {
	ui.Column().Style(s.MinWidth(0), s.Gap(formGap)).Children(func() {
		for _, rows := range groups {
			ui.Column().Style(s.MinWidth(0), s.Gap(groupGap)).Children(func() {
				kit.SkeletonBar(tk, skeletonHead, skeletonHeadH)
				card(tk, func() {
					for i := range rows {
						d.skeletonRow(tk, i)
					}
				})
			})
		}
	})
}

func (d *Page) skeletonRow(tk theme.Tokens, index int) {
	row := ui.Column().Style(
		s.MinWidth(0), s.Gap(rowGapNarrow), s.Padding(rowPadY, rowPadXWide),
		s.When(d.rowWide, s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(rowGapWide)),
	)
	if index > 0 {
		row.Style(s.BorderWidth(cardBorder, 0, 0, 0), s.BorderColor(tk.BorderSubtle))
	}
	row.Children(func() {
		ui.Column().Style(s.Gap(skeletonText), s.When(d.rowWide, s.Width(rowLabelWidth), s.NoShrink(true))).Children(func() {
			kit.SkeletonBar(tk, skeletonName, skeletonLineH)
			kit.SkeletonBar(tk, skeletonLine, skeletonLineH)
		})
		kit.SkeletonBar(tk, 0, skeletonField).Style(s.When(d.rowWide, s.Grow(1)))
	})
}
