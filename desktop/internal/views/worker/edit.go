package worker

import (
	"maps"
	"strings"

	"github.com/egoist/mygo/style"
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
	formGap              = 32
	fieldsGap            = 20
	descriptionRows      = 3
	descriptionMinHeight = 108
	footerPadTop         = 24
)

type editState struct {
	name, description, workDir, engine, avatar *ui.Signal[string]
	engineArgs, engineModels, engineEfforts    *ui.Signal[map[string]string]
	initialModels, initialEfforts              map[string]string
	saving                                     *ui.Signal[bool]
	err                                        *ui.Signal[error]
	naming                                     *nameState
	pickerOpen                                 *ui.Signal[bool]
}

func newEdit(w api.Worker) *editState {
	f := model.NewEditForm(w)
	return &editState{
		name:           ui.NewSignal(f.Name),
		description:    ui.NewSignal(f.Description),
		workDir:        ui.NewSignal(f.WorkDir),
		engine:         ui.NewSignal(f.Engine),
		avatar:         ui.NewSignal(f.Avatar),
		engineArgs:     draftMap(f.EngineArgs),
		engineModels:   draftMap(f.EngineModels),
		engineEfforts:  draftMap(f.EngineEfforts),
		initialModels:  f.InitialEngineModels,
		initialEfforts: f.InitialEngineEfforts,
		saving:         ui.NewSignal(false),
		err:            newError(),
		naming:         newNameState(),
		pickerOpen:     ui.NewSignal(false),
	}
}

func (es *editState) form() model.EditForm {
	return model.EditForm{
		Name:                 es.name.Peek(),
		Description:          es.description.Peek(),
		WorkDir:              es.workDir.Peek(),
		Engine:               es.engine.Peek(),
		EngineArgs:           es.engineArgs.Peek(),
		EngineModels:         es.engineModels.Peek(),
		InitialEngineModels:  es.initialModels,
		EngineEfforts:        es.engineEfforts.Peek(),
		InitialEngineEfforts: es.initialEfforts,
		Avatar:               es.avatar.Peek(),
	}
}

func (es *editState) complete() bool {
	return strings.TrimSpace(es.name.Get()) != "" && strings.TrimSpace(es.workDir.Get()) != ""
}

func draftMap(m map[string]string) *ui.Signal[map[string]string] {
	return ui.NewSignalFunc[map[string]string](m, nil)
}

func draftEntry(all *ui.Signal[map[string]string], key string) *ui.Signal[string] {
	value := ui.NewSignal(all.Peek()[key])
	ui.Watch(value.Get, func(text, _ string) {
		if all.Peek()[key] == text {
			return
		}
		next := maps.Clone(all.Peek())
		if next == nil {
			next = map[string]string{}
		}
		next[key] = text
		all.Set(next)
	})
	return value
}

func (p *Panel) editForm(tk theme.Tokens, st *panelState, w func() api.Worker) {
	current := ui.Untrack(w)
	es := newEdit(current)
	ensure(p.s, p.s.SystemConfigs.Ensure, p.s.Config.Ensure)
	submit := func() { p.saveInfo(st, es, w) }
	options := store.Get(p.s, func() []kit.SelectOption { return kit.EngineOptions(p.installed(), w().Engine) })
	placeholder := ui.NewMemo(store.Get(p.s, func() string {
		installed := p.installed()
		if followed := model.FollowedEngine("", p.systemEngine(), model.EngineIDs(installed)); followed != "" {
			return locales.WorkersFormEngineSystemDefaultNamed(l10n.EngineName(model.FindEngine(installed, followed)))
		}
		return locales.WorkersFormEngineSystemDefault()
	}))
	followed := store.Get(p.s, func() engineSpec {
		return p.engineSpec(model.FollowedEngine(es.engine.Get(), p.systemEngine(), model.EngineIDs(p.installed())))
	})
	ui.Column().Style(style.MinWidth(0), style.Gap(formGap)).Children(func() {
		ui.Column().Style(style.MinWidth(0), style.Gap(fieldsGap)).Disabled(es.saving).Children(func() {
			heading(locales.WorkerDetailEditInfoTitle(), 4)
			p.avatarField(tk, es, w)
			p.nameField(tk, es.name, es.naming, func(err error) { es.err.Set(err) }, submit)
			kit.Field(tk, locales.WorkersFormDescription(), locales.WorkersFormDescriptionHelper(), "", func() {
				kit.TextArea(tk, es.description, locales.WorkersFormDescription(), locales.WorkersFormDescriptionPlaceholder(),
					descriptionRows, descriptionRows).Style(style.MinHeight(descriptionMinHeight))
			})
			kit.Field(tk, locales.WorkersFormWorkDir(), locales.WorkersFormWorkDirEditHelper(), "", func() {
				kit.TextInput(tk, es.workDir, locales.WorkersFormWorkDir(), locales.WorkersFormWorkDirPlaceholder()).OnSubmit(submit)
			})
			kit.Field(tk, locales.WorkersFormEngine(), func() string { return engineHelper(options()) }, "", func() {
				ui.DynamicOn(placeholder.Get, func(text string) {
					kit.Select(tk, es.engine, locales.WorkersFormEngine(), options, text).Disabled(func() bool { return len(options()) == 0 })
				})
			})
			ui.DynamicOn(followed, func(spec engineSpec) {
				if spec.id == "" {
					return
				}
				p.engineFields(tk, spec, p.workerModels(current.ID), engineDrafts{models: es.engineModels, efforts: es.engineEfforts, saved: es.initialEfforts}, submit)
				engineArgsField(tk, spec, es.engineArgs, submit)
			})
		})
		errorAlert(tk, locales.WorkersFormSaveError(), es.err)
		formFooter(tk, es.saving.Get, func() { st.editing.Set(false) },
			locales.WorkerDetailSaveInfo(), kit.ButtonOpts{Loading: es.saving.Get, Disabled: kit.Not(es.complete)}, submit)
	})
}

func formFooter(tk theme.Tokens, busy func() bool, cancel func(), label string, o kit.ButtonOpts, submit func()) {
	ui.Row().Style(style.Justify(style.End), style.Gap(buttonsGap), style.Padding(footerPadTop, 0, 0, 0), style.BorderColor(tk.BorderSubtle), style.BorderWidth(1, 0, 0, 0)).Children(func() {
		kit.Button(tk, locales.CommonCancel(), kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeMD, Disabled: busy}).OnClick(cancel)
		o.Size = kit.SizeMD
		kit.Button(tk, label, o).OnClick(submit)
	})
}

func engineHelper(options []kit.SelectOption) string {
	if len(options) == 0 {
		return locales.WorkersFormNoEngine()
	}
	return locales.WorkersFormEngineHelper()
}

func engineArgsField(tk theme.Tokens, spec engineSpec, all *ui.Signal[map[string]string], submit func()) {
	kit.Field(tk, locales.WorkersFormEngineArgs(), locales.WorkersFormEngineArgsHelper(spec.name), "", func() {
		ui.Column().Style(style.MinWidth(0)).Children(func() {
			kit.TextInput(tk, draftEntry(all, spec.id), locales.WorkersFormEngineArgs(), locales.WorkersFormEngineArgsPlaceholder()).OnSubmit(submit)
		})
	})
}

type engineDrafts struct {
	models, efforts *ui.Signal[map[string]string]
	saved           map[string]string
}

type modelsSource func(engine string) *store.Resource[api.EngineCatalog]

func (p *Panel) workerModels(workerID string) modelsSource {
	return func(engine string) *store.Resource[api.EngineCatalog] { return p.s.EngineModels(engine, workerID) }
}

func (p *Panel) beeModels() modelsSource {
	return func(engine string) *store.Resource[api.EngineCatalog] {
		return p.s.BeeEngineModels(engine, api.DefaultBeeID)
	}
}

func (p *Panel) engineFields(tk theme.Tokens, spec engineSpec, models modelsSource, d engineDrafts, submit func()) {
	var list *store.Resource[api.EngineCatalog]
	if spec.listed {
		list = p.catalog(models(spec.id))
	}
	p.modelField(tk, spec, list, d.models, submit)
	p.effortField(tk, spec, list, d, submit)
}

func (p *Panel) catalog(list *store.Resource[api.EngineCatalog]) *store.Resource[api.EngineCatalog] {
	mounted := false
	ensure(p.s, func() {
		if !mounted {
			mounted = true
			if list.Err != nil && !list.Loading {
				list.Invalidate()
			}
		}
		list.Ensure()
	})
	return list
}

func (p *Panel) modelField(tk theme.Tokens, spec engineSpec, list *store.Resource[api.EngineCatalog], all *ui.Signal[map[string]string], submit func()) {
	kit.Field(tk, locales.WorkersFormModel(), "", "", func() {
		ui.Column().Style(style.MinWidth(0)).Children(func() {
			opts := kit.ComboOpts{Help: locales.WorkersFormModelHelper(spec.name), NoMatches: locales.WorkersFormModelNoMatches()}
			if list != nil {
				opts = p.modelOptions(list, opts)
			}
			kit.Combobox(tk, draftEntry(all, spec.id), locales.WorkersFormModel(), locales.WorkersFormModelPlaceholder(), opts).OnSubmit(submit)
		})
	})
}

func (p *Panel) effortField(tk theme.Tokens, spec engineSpec, list *store.Resource[api.EngineCatalog], d engineDrafts, submit func()) {
	value := draftEntry(d.efforts, spec.id)
	saved := d.saved[spec.id]
	view := store.Get(p.s, func() model.EffortView {
		src := model.EffortSource{Model: d.models.Get()[spec.id], Saved: saved, Value: value.Get()}
		if list != nil && list.Loaded {
			src.Catalog, src.Listed = list.Data, true
		}
		return model.ResolveEffort(src)
	})
	kit.EffortField(tk, value, kit.EffortOpts{Label: locales.WorkersFormEffort(), Name: locales.WorkersFormEffort(), Engine: spec.name, View: view, Submit: submit})
}

func (p *Panel) modelOptions(list *store.Resource[api.EngineCatalog], opts kit.ComboOpts) kit.ComboOpts {
	failed := func() bool { return !list.Loaded && list.Err != nil && !list.Loading }
	opts.Options = store.Get(p.s, func() []kit.ComboOption {
		if !list.Loaded {
			return nil
		}
		out := make([]kit.ComboOption, len(list.Data.Models))
		for i, m := range list.Data.Models {
			out[i] = kit.ComboOption{Value: m.ID, Detail: m.Name}
		}
		return out
	})
	opts.Failed = store.Get(p.s, func() string {
		if failed() {
			return locales.WorkersFormModelListError()
		}
		return ""
	})
	opts.Loading = store.Get(p.s, func() string {
		if list.Loaded || failed() {
			return ""
		}
		return locales.WorkersFormModelLoading()
	})
	return opts
}

func (p *Panel) saveInfo(st *panelState, es *editState, w func() api.Worker) {
	if es.saving.Peek() || !ui.Untrack(es.complete) {
		return
	}
	current := ui.Untrack(w)
	req, changed := model.EditUpdate(current, es.form())
	if !changed {
		st.editing.Set(false)
		return
	}
	es.saving.Set(true)
	es.err.Set(nil)
	p.s.UpdateWorker(current.ID, req, func(_ api.Worker, err error) {
		es.saving.Set(false)
		if err != nil {
			es.err.Set(failure(err))
			return
		}
		st.editing.Set(false)
	})
}
