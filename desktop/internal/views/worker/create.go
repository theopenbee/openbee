package worker

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/l10n"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	constraintsRows      = 5
	constraintsMinHeight = 164
	toggleBleed          = 8
	togglePadY           = 4
	toggleGap            = 8
	toggleSize           = 16
	toggleTurn           = 180
	advancedHeadGap      = 4
	helperSize           = 14
	groupGap             = 8
	permissionsNoteSize  = 12
	checkboxBleed        = -12
	checkboxesGap        = 4
	skeletonHeadingW     = 112
	skeletonHeadingH     = 20
	skeletonLabelW       = 80
	skeletonLabelH       = 16
	skeletonFields       = 3
	skeletonFieldGap     = 8
)

var chevronTurn = ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true})

type createState struct {
	name, engine, description, constraints, workDir *ui.Signal[string]
	engineArgs, engineModels, engineEfforts         *ui.Signal[map[string]string]
	scopes                                          *ui.Signal[[]string]
	naming                                          *nameState
	advanced                                        *ui.Signal[bool]
	creating                                        *ui.Signal[bool]
	err                                             *ui.Signal[error]
	reveal                                          *ui.Signal[int]
}

type createSeed struct {
	ready   bool
	enabled []string
}

func newCreate() *createState {
	return &createState{
		name:          ui.NewSignal(""),
		engine:        ui.NewSignal(""),
		description:   ui.NewSignal(""),
		constraints:   ui.NewSignal(""),
		workDir:       ui.NewSignal(""),
		engineArgs:    draftMap(map[string]string{}),
		engineModels:  draftMap(map[string]string{}),
		engineEfforts: draftMap(map[string]string{}),
		scopes:        ui.NewSignalFunc[[]string](nil, slices.Equal),
		naming:        newNameState(),
		advanced:      ui.NewSignal(false),
		creating:      ui.NewSignal(false),
		err:           newError(),
		reveal:        ui.NewSignal(0),
	}
}

func (cs *createState) form() model.CreateForm {
	return model.CreateForm{
		Name:          cs.name.Get(),
		Engine:        cs.engine.Get(),
		Description:   cs.description.Get(),
		Constraints:   cs.constraints.Get(),
		WorkDir:       cs.workDir.Get(),
		EngineArgs:    cs.engineArgs.Get(),
		EngineModels:  cs.engineModels.Get(),
		EngineEfforts: cs.engineEfforts.Get(),
		Scopes:        cs.scopes.Get(),
	}
}

func (cs *createState) fail(err error) {
	cs.err.Set(err)
	cs.reveal.Update(func(n int) int { return n + 1 })
}

func (cs *createState) named() bool {
	return strings.TrimSpace(cs.name.Get()) != ""
}

func (cs *createState) toggleScope(scope string, on bool) {
	next := slices.DeleteFunc(slices.Clone(cs.scopes.Peek()), func(s string) bool { return s == scope })
	if on {
		next = append(next, scope)
	}
	cs.scopes.Set(next)
}

func (p *Panel) createView(tk theme.Tokens) {
	configs := p.s.SystemConfigs
	ensure(p.s, configs.Ensure, p.s.Config.Ensure)
	cs := newCreate()
	ready := ui.NewMemo(store.Get(p.s, func() bool {
		return (configs.Loaded || configs.Err != nil) && (p.s.Config.Loaded || p.s.Config.Err != nil)
	}))
	enabled := ui.NewMemoFunc(store.Get(p.s, func() []string { return model.EngineIDs(p.installed()) }), slices.Equal)
	seeded := false
	ui.WatchFunc(func() createSeed { return createSeed{ready: ready.Get(), enabled: enabled.Get()} }, func(v, _ createSeed) {
		if !v.ready {
			return
		}
		engine := cs.engine.Peek()
		if !seeded {
			seeded = true
			engine = model.DefaultEngine(p.systemEngine(), v.enabled)
		}
		cs.engine.Set(model.AvailableEngine(engine, v.enabled))
	}, nil)
	submit := func() { p.createWorker(cs) }
	ui.Column().Style(style.MinWidth(0), style.Gap(formGap)).Children(func() {
		ui.Show(ready, func() {
			p.basicSection(tk, cs, submit)
			p.advancedSection(tk, cs, submit)
			createError(tk, cs)
			formFooter(tk, cs.creating.Get, p.closePanel,
				locales.WorkersCreateWorker(), kit.ButtonOpts{Loading: cs.creating.Get, Disabled: kit.Not(cs.named)}, submit)
		}, func() { createSkeleton(tk) })
	})
}

func createError(tk theme.Tokens, cs *createState) {
	ui.Show(func() bool { return cs.err.Get() != nil }, func() {
		ui.DynamicOn(func() string { return l10n.ErrorText(cs.err.Get()) }, func(text string) {
			alert := kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: locales.WorkersFormCreateError(), Body: text})
			ui.Watch(cs.reveal.Get, func(int, int) { alert.ScrollIntoView(ui.ScrollIntoViewOptions{}) })
		})
	})
}

func (p *Panel) basicSection(tk theme.Tokens, cs *createState, submit func()) {
	options := store.Get(p.s, func() []kit.SelectOption { return kit.EngineOptions(p.installed(), "") })
	chosen := store.Get(p.s, func() engineSpec { return p.engineSpec(cs.engine.Get()) })
	ui.Column().Style(style.MinWidth(0), style.Gap(fieldsGap)).Disabled(cs.creating).Children(func() {
		heading(locales.WorkersFormSectionBasic(), 2)
		p.nameField(tk, cs.name, cs.naming, cs.fail, submit)
		kit.Field(tk, locales.WorkersFormEngine(), func() string { return engineHelper(options()) }, "", func() {
			kit.Select(tk, cs.engine, locales.WorkersFormEngine(), options, locales.WorkersFormEngineDefault()).Disabled(func() bool { return len(options()) == 0 })
		})
		ui.DynamicOn(chosen, func(spec engineSpec) {
			if spec.id != "" {
				p.engineFields(tk, spec, p.workerModels(""), engineDrafts{models: cs.engineModels, efforts: cs.engineEfforts}, submit)
			}
		})
		kit.Field(tk, locales.WorkersFormDescriptionOptional(), locales.WorkersFormDescriptionCreateHelper(), "", func() {
			kit.TextArea(tk, cs.description, locales.WorkersFormDescriptionOptional(), locales.WorkersFormDescriptionPlaceholder(),
				descriptionRows, descriptionRows).Style(style.MinHeight(descriptionMinHeight))
		})
	})
}

func (p *Panel) advancedSection(tk theme.Tokens, cs *createState, submit func()) {
	chosen := store.Get(p.s, func() engineSpec { return p.engineSpec(cs.engine.Get()) })
	ui.Column().Style(style.MinWidth(0), style.Gap(fieldsGap)).Children(func() {
		ui.Column().Style(style.MinWidth(0), style.Gap(advancedHeadGap)).Children(func() {
			advancedToggle(tk, cs)
			ui.Text(locales.WorkersFormAdvancedHelper()).Style(style.FontSize(helperSize), style.TextColor(tk.TextSecondary))
		})
		ui.Show(cs.advanced, func() {
			ui.Column().Style(style.MinWidth(0), style.Gap(fieldsGap)).Disabled(cs.creating).Children(func() {
				kit.Field(tk, locales.WorkersFormConstraints(), locales.WorkersFormConstraintsHelper(), "", func() {
					kit.TextArea(tk, cs.constraints, locales.WorkersFormConstraints(), locales.WorkersFormConstraintsPlaceholder(),
						constraintsRows, constraintsRows).Style(style.MinHeight(constraintsMinHeight))
				})
				ui.DynamicOn(chosen, func(spec engineSpec) {
					if spec.id == "" {
						ui.Text(locales.WorkersFormNoEngine()).Style(style.TextColor(tk.TextSecondary))
						return
					}
					engineArgsField(tk, spec, cs.engineArgs, submit)
				})
				kit.Field(tk, locales.WorkersFormWorkDir(), locales.WorkersFormWorkDirHelper(), "", func() {
					kit.TextInput(tk, cs.workDir, locales.WorkersFormWorkDir(), locales.WorkersFormWorkDirPlaceholder()).OnSubmit(submit)
				})
				permissionsGroup(tk, cs)
			})
		})
	})
}

func advancedToggle(tk theme.Tokens, cs *createState) {
	b := ui.ButtonBase().Label(locales.WorkersFormSectionAdvanced()).Expanded(cs.advanced).Style(
		style.Padding(togglePadY, toggleBleed, togglePadY, toggleBleed), style.Margin(0, -toggleBleed, 0, -toggleBleed), style.Gap(toggleGap),
		style.Align(style.Center), style.Justify(style.Start), style.Radius(theme.RadiusControl), style.FontSize(headingSize), style.FontWeight(style.Weight(mediumWeight)),
		style.Background(tk.SurfaceMuted.Alpha(0)), style.Hover(style.Background(tk.SurfaceMuted)), style.Pressed(style.Background(tk.SurfaceMuted)),
		fastColors,
	)
	count := ui.NewMemo(func() int {
		if cs.advanced.Get() {
			return 0
		}
		return cs.form().AdvancedCount()
	})
	b.OnClick(func() { cs.advanced.Set(!cs.advanced.Peek()) }).Children(func() {
		ui.Text(locales.WorkersFormSectionAdvanced()).Style(style.SingleLine(true), style.TextColor(tk.Foreground))
		ui.DynamicOn(count.Get, func(n int) {
			if n > 0 {
				kit.SmallBadge(tk, locales.WorkersFormAdvancedSet(n), kit.ToneInfo)
			}
		})
		ui.Icon(icons.Get("chevron-down")).Style(
			style.Width(toggleSize), style.Height(toggleSize), style.NoShrink(true), style.MarginStart(style.AutoMargin), style.TextColor(tk.TextMuted),
			style.Rotate(0), style.When(cs.advanced, style.Rotate(toggleTurn)), chevronTurn,
		)
	})
}

func permissionsGroup(tk theme.Tokens, cs *createState) {
	ui.Column().Style(style.MinWidth(0), style.Gap(groupGap)).Label(locales.WorkersFormSectionPermissions()).Children(func() {
		ui.Text(locales.WorkersFormSectionPermissions()).Style(style.FontWeight(style.Weight(mediumWeight)))
		ui.Text(locales.WorkersFormPermissionsHelper()).Style(style.FontSize(permissionsNoteSize), style.TextColor(tk.TextMuted))
		ui.Column().Style(style.MinWidth(0), style.MarginStart(checkboxBleed), style.Gap(checkboxesGap)).Children(func() {
			for _, scope := range scopeRows {
				on := scopeSwitch(cs.scopes, scope.id)
				kit.CheckboxRow(tk, on, scope.title(), scope.description()).OnChange(func() { cs.toggleScope(scope.id, on.Peek()) })
			}
		})
	})
}

func createSkeleton(tk theme.Tokens) {
	ui.Column().Style(style.MinWidth(0), style.Gap(formGap)).Children(func() {
		ui.Column().Style(style.MinWidth(0), style.Gap(fieldsGap)).Children(func() {
			kit.SkeletonBar(tk, skeletonHeadingW, skeletonHeadingH)
			for range skeletonFields {
				ui.Column().Style(style.MinWidth(0), style.Gap(skeletonFieldGap)).Children(func() {
					kit.SkeletonBar(tk, skeletonLabelW, skeletonLabelH)
					kit.SkeletonBar(tk, 0, theme.ControlMD)
				})
			}
		})
		kit.SkeletonBar(tk, skeletonHeadingW, skeletonHeadingH)
	})
}

func (p *Panel) createWorker(cs *createState) {
	if cs.creating.Peek() || !ui.Untrack(cs.named) {
		return
	}
	form := ui.Untrack(cs.form)
	cs.creating.Set(true)
	cs.err.Set(nil)
	p.s.CreateWorker(form.Request(), func(w api.Worker, err error) {
		cs.creating.Set(false)
		if err != nil {
			if err = failure(err); err != nil {
				cs.fail(err)
				if ui.Untrack(cs.form).AdvancedCount() > 0 {
					cs.advanced.Set(true)
				}
			}
			return
		}
		p.nav.Replace(route.ChatPanel(w.ID, route.PanelConstraints))
	})
}

func (p *Panel) closePanel() {
	param, ok := strings.CutPrefix(p.nav.Path(), route.ChatPath+"/")
	if !ok {
		param = ""
	}
	p.nav.Push(route.Chat(param))
}
