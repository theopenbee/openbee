package worker

import (
	"maps"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/l10n"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views/envpanel"
	"github.com/theopenbee/openbee/desktop/locales"
)

const scopeBee = "bee"

const (
	summaryPadY      = 12
	summaryPadX      = 16
	summaryGap       = 2
	summaryLabelSize = 12
)

type summaryRow struct {
	label string
	value func() string
}

type beeEdit struct {
	engine                *ui.Signal[string]
	models, efforts, args *ui.Signal[map[string]string]
	savedEfforts          map[string]string
	saving                *ui.Signal[bool]
	err                   *ui.Signal[error]
}

func (p *Panel) beeConfig() model.BeeConfig {
	return model.ParseBeeConfig(p.s.SystemConfigs.Data)
}

func (p *Panel) beeEngine() string {
	return model.DefaultEngine(p.systemEngine(), model.EngineIDs(p.installed()))
}

func (p *Panel) beeView(tk theme.Tokens) {
	configs, engines := p.s.SystemConfigs, p.s.Config
	ensure(p.s, configs.Ensure, engines.Ensure)
	editing := ui.NewSignal(false)
	phase := ui.NewMemo(store.Get(p.s, func() int {
		switch {
		case configs.Err != nil && !configs.Loaded:
			return detailFailed
		case !configs.Loaded || !engines.Loaded && engines.Err == nil:
			return detailLoading
		}
		return detailReady
	}))
	ui.Column().Style(style.MinWidth(0), style.Gap(sectionGap)).Children(func() {
		ui.DynamicOn(phase.Get, func(ph int) {
			switch ph {
			case detailFailed:
				ui.DynamicOn(store.Get(p.s, func() string { return l10n.ErrorText(configs.Err) }), func(text string) {
					kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: locales.SystemSettingsLoadError(), Body: text,
						ActionLabel: locales.CommonRetry(), OnAction: configs.Invalidate})
				})
			case detailLoading:
				skeleton(tk)
			default:
				p.beeHeader(tk, editing)
				ui.Show(editing.Get, func() { p.beeForm(tk, editing) }, func() {
					p.beeSummary(tk)
					p.beeEnv(tk)
				})
			}
		})
	})
}

func (p *Panel) beeHeader(tk theme.Tokens, editing *ui.Signal[bool]) {
	profileHeader(tk, profileParts{
		avatar: func() {
			kit.LiveBeeAvatar(tk, kit.AvatarLG, store.Get(p.s, func() string {
				return model.BeeAvatarStatus(p.s.Activity(api.BeeConversation), p.s.Chat(api.BeeConversation).BeeBusy)
			}))
		},
		name: locales.ChatBeeLabel,
		badge: store.Get(p.s, func() engineBadge {
			engine := p.beeEngine()
			return badgeOf(p.installed(), engine, p.beeConfig().Models[engine])
		}),
		description: locales.BeePanelDescription,
		actions:     func() { editButton(tk, editing) },
	})
}

func (p *Panel) beeSummary(tk theme.Tokens) {
	values := ui.NewMemo(store.Get(p.s, func() model.BeeValues { return p.beeConfig().For(p.beeEngine()) }))
	rows := []summaryRow{
		{label: locales.WorkersFormModel(), value: func() string { return values.Get().Model }},
		{label: locales.WorkersFormEffort(), value: func() string { return l10n.EffortLabel(values.Get().Effort) }},
		{label: locales.WorkersFormEngineArgs(), value: func() string { return values.Get().Args }},
	}
	card(tk).Children(func() {
		for i, row := range rows {
			summaryLine(tk, i > 0, row)
		}
	})
}

func (p *Panel) beeEnv(tk theme.Tokens) {
	card(tk).Style(style.Padding(envCardPad)).Children(func() {
		envpanel.New(p.s, scopeBee, api.DefaultBeeID, locales.EnvConfigBeeTitle(), locales.EnvConfigBeeDescription(), true).View()
	})
}

func summaryLine(tk theme.Tokens, divided bool, row summaryRow) {
	unset := func() bool { return row.value() == "" }
	ui.Column().Style(
		style.MinWidth(0), style.Gap(summaryGap), style.Padding(summaryPadY, summaryPadX),
		style.When(divided, style.BorderWidth(1, 0, 0, 0), style.BorderColor(tk.BorderSubtle)),
	).Children(func() {
		ui.Text(row.label).Style(style.FontSize(summaryLabelSize), style.TextColor(tk.TextSecondary))
		ui.Text(func() string {
			if unset() {
				return locales.BeePanelNotSet()
			}
			return row.value()
		}).Style(style.MinWidth(0), style.TextColor(tk.Foreground), style.When(unset, style.TextColor(tk.TextMuted)))
	})
}

func newBeeEdit(engine string, saved model.BeeConfig) *beeEdit {
	return &beeEdit{
		engine:       ui.NewSignal(engine),
		models:       draftMap(maps.Clone(saved.Models)),
		efforts:      draftMap(maps.Clone(saved.Efforts)),
		args:         draftMap(maps.Clone(saved.Args)),
		savedEfforts: saved.Efforts,
		saving:       ui.NewSignal(false),
		err:          newError(),
	}
}

func (be *beeEdit) form() model.BeeForm {
	engine := be.engine.Peek()
	return model.BeeForm{Engine: engine, BeeValues: model.BeeValues{
		Model: be.models.Peek()[engine], Effort: be.efforts.Peek()[engine], Args: be.args.Peek()[engine],
	}}
}

func (p *Panel) beeForm(tk theme.Tokens, editing *ui.Signal[bool]) {
	be := newBeeEdit(ui.Untrack(p.beeEngine), ui.Untrack(p.beeConfig))
	submit := func() { p.saveBee(be, editing) }
	options := store.Get(p.s, func() []kit.SelectOption { return kit.EngineOptions(p.installed(), "") })
	help := func() string {
		if len(options()) == 0 {
			return locales.WorkersFormNoEngine()
		}
		return locales.BeePanelEngineHelper()
	}
	chosen := store.Get(p.s, func() engineSpec { return p.engineSpec(be.engine.Get()) })
	ui.Column().Style(style.MinWidth(0), style.Gap(formGap)).Children(func() {
		ui.Column().Style(style.MinWidth(0), style.Gap(fieldsGap)).Disabled(be.saving).Children(func() {
			kit.Field(tk, locales.WorkersFormEngine(), help, "", func() {
				kit.Select(tk, be.engine, locales.WorkersFormEngine(), options, locales.WorkersFormEngineDefault()).Disabled(func() bool { return len(options()) == 0 })
			})
			ui.DynamicOn(chosen, func(spec engineSpec) {
				if spec.id == "" {
					return
				}
				p.engineFields(tk, spec, p.beeModels(), engineDrafts{models: be.models, efforts: be.efforts, saved: be.savedEfforts}, submit)
				engineArgsField(tk, spec, be.args, submit)
			})
		})
		errorAlert(tk, locales.BeePanelSaveError(), be.err)
		formFooter(tk, be.saving.Get, func() { editing.Set(false) }, locales.WorkerDetailSaveInfo(), kit.ButtonOpts{Loading: be.saving.Get}, submit)
	})
}

func (p *Panel) saveBee(be *beeEdit, editing *ui.Signal[bool]) {
	if be.saving.Peek() {
		return
	}
	changes := model.BeeChanges(p.beeConfig(), be.form())
	if len(changes) == 0 {
		editing.Set(false)
		return
	}
	be.saving.Set(true)
	be.err.Set(nil)
	p.s.SaveSystemConfigs(changes, func(err error) {
		be.saving.Set(false)
		if err != nil {
			be.err.Set(failure(err))
			return
		}
		editing.Set(false)
	})
}
