package worker

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/l10n"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views/envpanel"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	sectionGap   = 24
	tabsGap      = 16
	headingSize  = 16
	mediumWeight = 500
	buttonsGap   = 8
	envCardPad   = 24
)

const (
	detailLoading = iota
	detailFailed
	detailReady
)

var (
	fast       = ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.CubicBezier(0.22, 1, 0.36, 1)}
	fastColors = ui.Animate(&ui.Transition{Animation: fast, Colors: true})
	tabIDs     = []string{route.PanelConstraints, route.PanelPermissions, route.PanelEnv}
)

type Panel struct {
	s   *store.Store
	nav route.Nav
}

type panelState struct {
	editing  *ui.Signal[bool]
	menuOpen *ui.Signal[bool]
	del      *deleteState
}

type engineSpec struct {
	id, name string
	listed   bool
	fallback string
}

func New(s *store.Store, nav route.Nav) *Panel {
	return &Panel{s: s, nav: nav}
}

func (p *Panel) View(conversationID string, panel func() route.Panel) {
	tk := theme.Adaptive()
	switch ui.Untrack(panel).Mode {
	case route.ModeNew:
		p.createView(tk)
	case route.ModeWorker:
		if id, ok := api.ConversationWorkerID(conversationID); ok {
			p.workerView(tk, id, func() string { return panel().Tab })
		}
	}
}

func ensure(s *store.Store, loads ...func()) {
	ui.Watch(func() uint64 {
		s.Track()
		return s.Revision()
	}, func(uint64, uint64) {
		for _, load := range loads {
			load()
		}
	})
}

func (p *Panel) installed() []api.EngineInfo {
	return model.EnabledEngines(p.s.Config.Data)
}

func (p *Panel) systemEngine() string {
	return p.s.SystemConfigs.Data["default_engine"]
}

func (p *Panel) defaultModels() map[string]string {
	return model.ParseEngineModelsConfig(p.s.SystemConfigs.Data["engine_models_global"])
}

func (p *Panel) engineSpec(id string) engineSpec {
	if id == "" {
		return engineSpec{}
	}
	installed := p.installed()
	return engineSpec{
		id:       id,
		name:     l10n.EngineName(model.FindEngine(installed, id)),
		listed:   slices.Contains(model.EngineIDs(installed), id),
		fallback: p.defaultModels()[id],
	}
}

func (p *Panel) workerView(tk theme.Tokens, id string, tab func() string) {
	detail := p.s.WorkerDetail(id)
	ensure(p.s, detail.Ensure, p.s.SystemConfigs.Ensure, p.s.Config.Ensure)
	st := &panelState{editing: ui.NewSignal(false), menuOpen: ui.NewSignal(false), del: newDeleteState()}
	phase := ui.NewMemo(store.Get(p.s, func() int {
		switch {
		case detail.Err != nil && !detail.Loaded:
			return detailFailed
		case !detail.Loaded:
			return detailLoading
		}
		return detailReady
	}))
	w := store.Get(p.s, func() api.Worker { return detail.Data })
	ui.Column().Style(style.MinWidth(0), style.Gap(sectionGap)).Children(func() {
		ui.DynamicOn(phase.Get, func(ph int) {
			switch ph {
			case detailFailed:
				ui.DynamicOn(store.Get(p.s, func() string { return l10n.ErrorText(detail.Err) }), func(text string) {
					kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: locales.WorkerDetailLoadError(), Body: text,
						ActionLabel: locales.CommonRetry(), OnAction: detail.Invalidate})
				})
			case detailLoading:
				skeleton(tk)
			default:
				p.header(tk, st, w)
				ui.Show(st.editing, func() { p.editForm(tk, st, w) }, func() { p.tabs(tk, id, w, tab) })
				p.deleteDialog(tk, st.del)
			}
		})
	})
}

func tabIndex(tab string) int {
	return max(0, slices.Index(tabIDs, tab))
}

func (p *Panel) tabs(tk theme.Tokens, id string, w func() api.Worker, tab func() string) {
	selected := ui.NewSignal(tabIndex(ui.Untrack(tab)))
	ui.Watch(func() int { return tabIndex(tab()) }, func(i, _ int) { selected.Set(i) })
	ui.Column().Style(style.MinWidth(0), style.Gap(tabsGap)).Children(func() {
		labels := []string{locales.ChatPanelTabsConstraints(), locales.ChatPanelTabsPermissions(), locales.ChatPanelTabsEnv()}
		kit.CompactTabs(tk, selected, locales.WorkerDetailSectionNav(), labels).
			OnChange(func() { p.nav.Replace(route.ChatPanel(id, tabIDs[selected.Peek()])) })
		ui.DynamicOn(func() string { return tabIDs[selected.Get()] }, func(shown string) {
			ui.Column().Style(style.MinWidth(0)).Children(func() {
				switch shown {
				case route.PanelConstraints:
					p.constraints(tk, id, w)
				case route.PanelPermissions:
					p.permissions(tk, id, w)
				case route.PanelEnv:
					p.env(tk, id)
				}
			})
		})
	})
}

func (p *Panel) env(tk theme.Tokens, id string) {
	ui.Column().Style(style.MinWidth(0), style.Gap(sectionGap)).Children(func() {
		card(tk).Style(style.Padding(envCardPad)).Children(func() {
			envpanel.New(p.s, "worker", id, locales.EnvConfigWorkerTitle(), "", true).View()
		})
		envpanel.Effective(p.s, id)
	})
}

func card(tk theme.Tokens) ui.Element {
	return ui.Column().Style(style.MinWidth(0), style.Overflow(style.Clip), style.Radius(theme.RadiusSurface), style.Background(tk.Surface), style.BorderWidth(1), style.BorderColor(tk.Border))
}

func heading(text string, level int) ui.Element {
	return ui.Text(text).Style(style.FontSize(headingSize), style.FontWeight(style.Weight(mediumWeight))).Role(ui.RoleHeading).Level(level)
}

func failure(err error) error {
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}

func newError() *ui.Signal[error] {
	return ui.NewSignalFunc[error](nil, nil)
}

func errorAlert(tk theme.Tokens, title string, err *ui.Signal[error]) {
	ui.Show(func() bool { return err.Get() != nil }, func() {
		ui.DynamicOn(func() string { return l10n.ErrorText(err.Get()) }, func(text string) {
			kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: title, Body: text})
		})
	})
}
