package worker

import (
	"context"
	"errors"
	"slices"
	"strings"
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
	"github.com/theopenbee/openbee/desktop/internal/views/execution"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	sectionGap          = 20
	tabsGap             = 12
	headingSize         = 14
	mediumWeight        = 500
	buttonsGap          = 8
	envCardPad          = 16
	runCardPad          = 14
	runCardGap          = 10
	runMetaSize         = 12
	runInstructionLines = 3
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

type runInfo struct {
	started     int64
	instruction string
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
			p.workerView(tk, conversationID, id, func() string { return panel().Tab })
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

func (p *Panel) workerView(tk theme.Tokens, cid, id string, tab func() string) {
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
				p.currentRun(tk, cid, w)
				p.routines(tk, cid, id)
				ui.Show(st.editing, func() { p.editForm(tk, st, w) }, func() { p.tabs(tk, id, w, tab) })
				p.deleteDialog(tk, st.del)
			}
		})
	})
}

func (p *Panel) currentRun(tk theme.Tokens, cid string, w func() api.Worker) {
	run := ui.NewMemo(store.Get(p.s, func() string {
		if act := p.s.Activity(cid); act.State == model.ExecutionRunning {
			return act.ExecutionID
		}
		return ""
	}))
	ui.DynamicOn(run.Get, func(id string) {
		if id == "" {
			return
		}
		r := p.s.Execution(id)
		ensure(p.s, r.Ensure)
		detail := ui.NewMemo(store.Get(p.s, func() runInfo {
			return runInfo{started: r.Data.StartedAt, instruction: strings.Join(strings.Fields(r.Data.Instruction), " ")}
		}))
		clock := kit.Clock(func(time.Time) time.Duration { return time.Second })
		card(tk).Style(style.Padding(runCardPad), style.Gap(runCardGap)).Children(func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(runCardGap), style.MinWidth(0)).Children(func() {
				kit.WorkerAvatar(tk, func() kit.AvatarData {
					x := w()
					p.s.Track()
					return kit.AvatarData{ID: x.ID, Name: x.Name, Status: model.WorkerAvatarStatus(x.Status, p.s.Activity(cid)), Image: p.s.AvatarImage(x.Avatar)}
				}, kit.AvatarSM, true)
				ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
					ui.Text(locales.WorkerCurrentRun()).Style(style.FontWeight(style.Weight(mediumWeight)), style.SingleLine(true)).Role(ui.RoleHeading).Level(3)
					ui.Text(func() string {
						started := detail.Get().started
						if started == 0 {
							return locales.ExecutionStatusRunning()
						}
						return locales.ExecutionElapsed(execution.Duration(max(0, clock.Get().UnixMilli()-started)))
					}).Style(style.FontSize(runMetaSize), style.TextColor(tk.TextSecondary), style.FontFeatures("tnum"), style.SingleLine(true))
				})
			})
			ui.Show(func() bool { return detail.Get().instruction != "" }, func() {
				ui.Text(func() string { return detail.Get().instruction }).
					Style(style.TextColor(tk.TextSecondary), style.MaxLines(runInstructionLines), style.MinWidth(0))
			})
			kit.Button(tk, locales.ExecutionShow(), kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM, Icon: "list-tree"}).
				Style(style.AlignSelf(style.Start)).OnClick(func() { p.nav.Push(route.ChatRun(route.Param(cid), id)) })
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
	return ui.Column().Style(style.MinWidth(0), style.Overflow(style.Clip), style.Radius(theme.RadiusTile), style.Background(tk.Surface), style.BorderWidth(1), style.BorderColor(tk.Border))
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
