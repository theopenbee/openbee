package settings

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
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
	keyDefaultEngine = "default_engine"
	keyArgsGlobal    = "engine_args_global"
	keyArgsBee       = "engine_args_bee"
	keyModelsGlobal  = "engine_models_global"
	keyModelsBee     = "engine_models_bee"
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
	argsGap       = 16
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
	argsLabelJoin = ": "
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
	engine       *ui.Signal[string]
	engineSet    *ui.Signal[bool]
	global       *ui.Signal[map[string]string]
	bee          *ui.Signal[map[string]string]
	globalModels *ui.Signal[map[string]string]
	beeModels    *ui.Signal[map[string]string]
	status       *ui.Signal[saveStatus]
	failure      *ui.Signal[string]
	flash        *ui.Signal[bool]
	stopFlash    func()
}

func sameEdit(a, b map[string]string) bool {
	return (a == nil) == (b == nil) && maps.Equal(a, b)
}

func newSystemState() *systemState {
	edit := func() *ui.Signal[map[string]string] { return ui.NewSignalFunc[map[string]string](nil, sameEdit) }
	return &systemState{
		engine: ui.NewSignal(""), engineSet: ui.NewSignal(false),
		global: edit(), bee: edit(), globalModels: edit(), beeModels: edit(),
		status: ui.NewSignal(statusIdle), failure: ui.NewSignal(""), flash: ui.NewSignal(false),
		stopFlash: func() {},
	}
}

type values struct {
	engine       string
	global       map[string]string
	bee          map[string]string
	globalModels map[string]string
	beeModels    map[string]string
}

func savedValues(data map[string]string) values {
	return values{
		engine:       data[keyDefaultEngine],
		global:       model.CleanEngineArgs(model.ParseEngineArgsConfig(data[keyArgsGlobal])),
		bee:          model.CleanEngineArgs(model.ParseEngineArgsConfig(data[keyArgsBee])),
		globalModels: model.ParseEngineModelsConfig(data[keyModelsGlobal]),
		beeModels:    model.ParseEngineModelsConfig(data[keyModelsBee]),
	}
}

type dirtyFlags struct {
	engine, global, bee, globalModels, beeModels bool
}

func (f dirtyFlags) any() bool {
	return f.engine || f.global || f.bee || f.globalModels || f.beeModels
}

func (st *systemState) edited() {
	if v := st.status.Peek(); v == statusSaved || v == statusError {
		st.status.Set(statusIdle)
		st.failure.Set("")
	}
}

func changedFrom(edit, saved map[string]string, clean func(map[string]string) map[string]string) bool {
	return edit != nil && !maps.Equal(clean(edit), saved)
}

func (st *systemState) dirty(saved values) dirtyFlags {
	return dirtyFlags{
		engine:       st.engineSet.Get() && st.engine.Get() != saved.engine,
		global:       changedFrom(st.global.Get(), saved.global, model.CleanEngineArgs),
		bee:          changedFrom(st.bee.Get(), saved.bee, model.CleanEngineArgs),
		globalModels: changedFrom(st.globalModels.Get(), saved.globalModels, model.CleanEngineModels),
		beeModels:    changedFrom(st.beeModels.Get(), saved.beeModels, model.CleanEngineModels),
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
				d.systemSkeleton(tk)
			default:
				d.systemForm(tk, st)
			}
		})
	})
}

func shownEdit(edit *ui.Signal[map[string]string], saved func() map[string]string) func() map[string]string {
	return func() map[string]string {
		if m := edit.Get(); m != nil {
			return m
		}
		return saved()
	}
}

func (d *Page) systemForm(tk theme.Tokens, st *systemState) {
	c := ui.Current()
	r := d.s.SystemConfigs
	saved := store.Get(d.s, func() values { return savedValues(r.Data) })
	engines := ui.NewMemoFunc(store.Get(d.s, func() []api.EngineInfo { return model.EnabledEngines(d.s.Config.Data) }), sameDeep)
	global := shownEdit(st.global, func() map[string]string { return saved().global })
	bee := shownEdit(st.bee, func() map[string]string { return saved().bee })
	globalModels := shownEdit(st.globalModels, func() map[string]string { return saved().globalModels })
	beeModels := shownEdit(st.beeModels, func() map[string]string { return saved().beeModels })
	flags := ui.NewMemo(func() dirtyFlags { return st.dirty(saved()) })
	saving := func() bool { return st.status.Get() == statusSaving }
	ui.Watch(func() string { return saved().engine }, func(v, _ string) {
		if !st.engineSet.Peek() {
			st.engine.Set(v)
		}
	})
	submit := func() {
		f := flags.Peek()
		if !f.any() || st.status.Peek() == statusSaving {
			return
		}
		changes := map[string]string{}
		if f.engine {
			changes[keyDefaultEngine] = st.engine.Peek()
		}
		if f.global {
			changes[keyArgsGlobal] = argsJSON(ui.Untrack(global))
		}
		if f.bee {
			changes[keyArgsBee] = argsJSON(ui.Untrack(bee))
		}
		if f.globalModels {
			changes[keyModelsGlobal] = modelsJSON(ui.Untrack(globalModels))
		}
		if f.beeModels {
			changes[keyModelsBee] = modelsJSON(ui.Untrack(beeModels))
		}
		st.failure.Set("")
		st.status.Set(statusSaving)
		d.s.SaveSystemConfigs(changes, func(err error) { st.finish(c, err) })
	}
	ui.Column().Style(s.MinWidth(0), s.Gap(formGap)).Children(func() {
		d.engineGroup(tk, st, saved, engines, saving)
		d.modelsGroup(tk, st, engines, globalModels, beeModels, saving, submit)
		d.argsGroup(tk, st, engines, global, bee, saving, submit)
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
		saveButton(tk, st, flags, submit)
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
		st.global.Set(nil)
		st.bee.Set(nil)
		st.globalModels.Set(nil)
		st.beeModels.Set(nil)
		st.status.Set(statusSaved)
		st.stopFlash()
		st.flash.Set(true)
		st.stopFlash = c.After(savedFlash, func() { st.flash.Set(false) })
	}
}

func argsJSON(args map[string]string) string {
	out, _ := json.Marshal(model.CleanEngineArgs(args))
	return string(out)
}

func modelsJSON(models map[string]string) string {
	out, _ := json.Marshal(model.CleanEngineModels(models))
	return string(out)
}

func saveButton(tk theme.Tokens, st *systemState, flags *ui.Memo[dirtyFlags], submit func()) {
	showSaved := func() bool { return st.status.Get() == statusSaved && st.flash.Get() }
	disabled := func() bool { return !flags.Get().any() && st.status.Get() != statusError }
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

func (d *Page) engineGroup(tk theme.Tokens, st *systemState, saved func() values, engines *ui.Memo[[]api.EngineInfo], saving func() bool) {
	options := ui.NewMemoFunc(func() []kit.SelectOption { return kit.EngineOptions(engines.Get(), saved().engine) }, slices.Equal)
	none := func() bool { return len(options.Get()) == 0 }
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

func (d *Page) argsGroup(tk theme.Tokens, st *systemState, engines *ui.Memo[[]api.EngineInfo], global, bee func() map[string]string, saving func() bool, submit func()) {
	ui.Column().Style(s.MinWidth(0), s.Gap(groupGap)).Children(func() {
		ui.Column().Style(s.MinWidth(0), s.Gap(headingGap)).Children(func() {
			heading(locales.SystemSettingsArgsSectionTitle)
			ui.Text(locales.SystemSettingsArgsSectionDescription).Style(s.TextColor(tk.TextSecondary))
		})
		card(tk, func() {
			d.row(tk, true, locales.SystemSettingsGlobalArgsSectionTitle(), locales.SystemSettingsGlobalArgsSectionDescription(), func() {
				d.engineArgs(tk, locales.SystemSettingsGlobalArgsSectionTitle(), engines, global, saving, submit, func(args map[string]string) {
					st.global.Set(args)
					st.edited()
				})
			})
			d.row(tk, false, locales.SystemSettingsBeeArgsSectionTitle(), locales.SystemSettingsBeeArgsSectionDescription(), func() {
				d.engineArgs(tk, locales.SystemSettingsBeeArgsSectionTitle(), engines, bee, saving, submit, func(args map[string]string) {
					st.bee.Set(args)
					st.edited()
				})
			})
		})
	})
}

type engineItem struct {
	info   api.EngineInfo
	single bool
}

func engineItems(engines *ui.Memo[[]api.EngineInfo]) func() []engineItem {
	return func() []engineItem {
		list := engines.Get()
		out := make([]engineItem, len(list))
		for i, info := range list {
			out[i] = engineItem{info: info, single: len(list) == 1}
		}
		return out
	}
}

func noEngines(tk theme.Tokens, engines *ui.Memo[[]api.EngineInfo]) {
	ui.Show(func() bool { return len(engines.Get()) == 0 }, func() {
		ui.Text(locales.WorkersFormNoEngine).Style(s.TextColor(tk.TextSecondary))
	})
}

func editedValue(values func() map[string]string, engine string) *ui.Signal[string] {
	value := ui.NewSignal("")
	ui.Watch(func() string { return values()[engine] }, func(v, _ string) { value.Set(v) })
	return value
}

func withValue(values func() map[string]string, engine, value string) map[string]string {
	next := maps.Clone(ui.Untrack(values))
	if next == nil {
		next = map[string]string{}
	}
	next[engine] = value
	return next
}

func (d *Page) engineArgs(tk theme.Tokens, group string, engines *ui.Memo[[]api.EngineInfo], args func() map[string]string, saving func() bool, submit func(), changed func(map[string]string)) {
	ui.Column().Style(s.MinWidth(0), s.Gap(argsGap)).Children(func() {
		noEngines(tk, engines)
		ui.For(engineItems(engines), func(e engineItem) string { return e.info.ID }, func(e engineItem) {
			engine := e.info.ID
			name := l10n.EngineName(e.info)
			label, help := name, ""
			if e.single {
				label, help = locales.WorkersFormEngineArgs(), locales.WorkersFormEngineArgsHelper(name)
			}
			value := editedValue(args, engine)
			ui.Column().Style(s.MinWidth(0)).Children(func() {
				kit.Field(tk, label, help, "", func() {
					kit.TextInput(tk, value, group+argsLabelJoin+label, locales.WorkersFormEngineArgsPlaceholder()).
						OnSubmit(submit).OnChange(func() { changed(withValue(args, engine, value.Peek())) }).Disabled(saving)
				})
			})
		})
	})
}

func (d *Page) modelsGroup(tk theme.Tokens, st *systemState, engines *ui.Memo[[]api.EngineInfo], global, bee func() map[string]string, saving func() bool, submit func()) {
	ui.Column().Style(s.MinWidth(0), s.Gap(groupGap)).Children(func() {
		ui.Column().Style(s.MinWidth(0), s.Gap(headingGap)).Children(func() {
			heading(locales.SystemSettingsModelsSectionTitle)
			ui.Text(locales.SystemSettingsModelsSectionDescription).Style(s.TextColor(tk.TextSecondary))
		})
		section := locales.SystemSettingsModelsSectionTitle() + argsLabelJoin
		defaults := func() map[string]string { return model.CleanEngineModels(global()) }
		card(tk, func() {
			d.row(tk, true, locales.SystemSettingsGlobalModelsSectionTitle(), locales.SystemSettingsGlobalModelsSectionDescription(), func() {
				d.engineModels(tk, section+locales.SystemSettingsGlobalModelsSectionTitle(), engines, global, nil, saving, submit, func(models map[string]string) {
					st.globalModels.Set(models)
					st.edited()
				})
			})
			d.row(tk, false, locales.SystemSettingsBeeModelsSectionTitle(), locales.SystemSettingsBeeModelsSectionDescription(), func() {
				d.engineModels(tk, section+locales.SystemSettingsBeeModelsSectionTitle(), engines, bee, defaults, saving, submit, func(models map[string]string) {
					st.beeModels.Set(models)
					st.edited()
				})
			})
		})
	})
}

func (d *Page) engineModels(tk theme.Tokens, group string, engines *ui.Memo[[]api.EngineInfo], models, defaults func() map[string]string, saving func() bool, submit func(), changed func(map[string]string)) {
	ui.Column().Style(s.MinWidth(0), s.Gap(argsGap)).Children(func() {
		noEngines(tk, engines)
		ui.For(engineItems(engines), func(e engineItem) string { return e.info.ID }, func(e engineItem) {
			engine := e.info.ID
			name := l10n.EngineName(e.info)
			value := editedValue(models, engine)
			fallback := func() string {
				if defaults == nil {
					return ""
				}
				return defaults()[engine]
			}
			ui.Column().Style(s.MinWidth(0)).Children(func() {
				ui.DynamicOn(fallback, func(fallback string) {
					label, help, placeholder := name, "", locales.WorkersFormModelPlaceholder()
					if e.single {
						label, help = locales.WorkersFormModel(), locales.WorkersFormModelHelper(name)
					}
					if fallback != "" {
						placeholder = locales.WorkersFormModelDefault(fallback)
						if e.single {
							help = locales.WorkersFormModelHelperDefault()
						}
					}
					kit.Field(tk, label, "", "", func() {
						opts := d.modelOptions(engine, kit.ComboOpts{Help: help, NoMatches: locales.WorkersFormModelNoMatches()})
						kit.Combobox(tk, value, group+argsLabelJoin+label, placeholder, opts).
							OnSubmit(submit).OnChange(func() { changed(withValue(models, engine, value.Peek())) }).Disabled(saving)
					})
				})
			})
		})
	})
}

func (d *Page) modelOptions(engine string, opts kit.ComboOpts) kit.ComboOpts {
	list := d.s.EngineModels(engine, "")
	opts.Load = list.Ensure
	opts.Options = store.Get(d.s, func() []kit.ComboOption {
		if !list.Loaded {
			return nil
		}
		out := make([]kit.ComboOption, len(list.Data))
		for i, m := range list.Data {
			out[i] = kit.ComboOption{Value: m.ID, Detail: m.Name}
		}
		return out
	})
	opts.Failed = store.Get(d.s, func() string {
		if !list.Loaded && list.Err != nil && !list.Loading {
			return locales.WorkersFormModelListError()
		}
		return ""
	})
	opts.Loading = store.Get(d.s, func() string {
		if !list.Loaded && (list.Err == nil || list.Loading) {
			return locales.WorkersFormModelLoading()
		}
		return ""
	})
	return opts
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

func (d *Page) systemSkeleton(tk theme.Tokens) {
	ui.Column().Style(s.MinWidth(0), s.Gap(formGap)).Children(func() {
		for _, rows := range []int{1, 2, 2} {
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
