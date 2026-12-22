package envpanel

import (
	"context"
	"errors"
	"time"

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
	sectionGap      = 16
	titleSize       = 16
	mediumWeight    = 500
	descriptionGap  = 4
	cardBorder      = 1
	rowMin          = 64
	rowPadY         = 12
	rowPadStart     = 24
	rowPadEnd       = 16
	rowGap          = 12
	rowCopyGap      = 4
	metaGap         = 8
	actionsGap      = 4
	keySize         = 14
	metaSize        = 12
	updatedMinWidth = 448
	skeletonRows    = 3
	skeletonKeyW    = 160
	skeletonKeyH    = 16
	skeletonMetaW   = 224
	skeletonMetaH   = 12
	skeletonActionW = 96
	skeletonActionH = 32
	skeletonCopyGap = 8
	metaSeparator   = "·"
	noTime          = "—"
	emptyIcon       = "key-round"
	clockTick       = time.Minute
)

const (
	listLoading = iota
	listEmpty
	listRows
)

type Panel struct {
	s                  *store.Store
	scope, scopeID     string
	title, description string
	inset              bool
}

type state struct {
	add  *addState
	edit *editState
	del  *deleteState
}

func New(s *store.Store, scope, scopeID, title, description string, inset bool) *Panel {
	return &Panel{s: s, scope: scope, scopeID: scopeID, title: title, description: description, inset: inset}
}

func ensure(s *store.Store, resources ...*store.Resource[[]api.EnvConfig]) {
	ui.Watch(func() uint64 {
		s.Track()
		return s.Revision()
	}, func(uint64, uint64) {
		for _, r := range resources {
			r.Ensure()
		}
	})
}

func (p *Panel) View() {
	tk := theme.Adaptive()
	r := p.s.Envs(p.scope, p.scopeID)
	ensure(p.s, r)
	st := &state{add: newAddState(), edit: newEditState(), del: newDeleteState()}
	failed := store.Get(p.s, func() bool { return r.Err != nil })
	empty := store.Get(p.s, func() bool { return r.Loaded && r.Err == nil && len(r.Data) == 0 })
	ui.Column().Style(style.MinWidth(0), style.Gap(sectionGap)).Children(func() {
		showAdd := func() bool { return !empty() && !failed() }
		if p.title != "" || p.description != "" {
			p.header(tk, st, showAdd)
		} else {
			ui.Show(func() bool { return !empty() }, func() { p.header(tk, st, showAdd) })
		}
		ui.Show(failed, func() {
			ui.DynamicOn(store.Get(p.s, func() string { return l10n.ErrorText(r.Err) }), func(body string) {
				kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: locales.EnvConfigLoadError(), Body: body,
					ActionLabel: locales.CommonRetry(), ActionLoading: store.Get(p.s, func() bool { return r.Loading }), OnAction: r.Invalidate})
			})
		}, func() {
			p.list(tk, st, r)
		})
		existing := store.Get(p.s, func() []api.EnvConfig {
			if r.Loaded {
				return r.Data
			}
			return nil
		})
		p.addDialog(tk, st.add, existing)
		p.editDialog(tk, st.edit)
		p.deleteDialog(tk, st.del)
	})
}

func (p *Panel) header(tk theme.Tokens, st *state, showAdd func() bool) {
	ui.Row().Style(style.MinWidth(0), style.Align(style.Start), style.Gap(sectionGap)).Children(func() {
		ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
			if p.title != "" {
				ui.Text(p.title).Style(style.FontSize(titleSize), style.FontWeight(style.Weight(mediumWeight))).Role(ui.RoleHeading).Level(2)
			}
			if p.description != "" {
				ui.Text(p.description).Style(style.TextColor(tk.TextSecondary), style.Margin(descriptionGap, 0, 0, 0))
			}
		})
		ui.Show(showAdd, func() {
			p.addButton(tk, st).Style(style.NoShrink(true), style.MarginStart(style.AutoMargin))
		})
	})
}

func (p *Panel) addButton(tk theme.Tokens, st *state) ui.Element {
	return kit.Button(tk, locales.EnvConfigAdd(), kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM, Icon: "plus"}).
		OnClick(st.add.show)
}

func (p *Panel) list(tk theme.Tokens, st *state, r *store.Resource[[]api.EnvConfig]) {
	radius := theme.RadiusSurface
	if p.inset {
		radius = theme.RadiusInset
	}
	card := ui.Column().Style(style.MinWidth(0), style.Overflow(style.Clip), style.Radius(radius), style.BorderWidth(cardBorder), style.BorderColor(tk.Border), style.Background(tk.Surface))
	size := card.Size()
	wide := ui.NewMemo(func() bool {
		w := size.Get().Width
		return w <= 0 || w-2*cardBorder >= updatedMinWidth
	})
	mode := store.Get(p.s, func() int {
		switch {
		case !r.Loaded:
			return listLoading
		case len(r.Data) == 0:
			return listEmpty
		}
		return listRows
	})
	card.Children(func() {
		ui.DynamicOn(mode, func(m int) {
			switch m {
			case listLoading:
				skeletonRowsView(tk)
			case listEmpty:
				kit.EmptyState(tk, emptyIcon, locales.EnvConfigEmpty(), p.emptyDescription(), func() { p.addButton(tk, st) })
			default:
				p.rows(tk, st, r, wide)
			}
		})
	})
}

func (p *Panel) rows(tk theme.Tokens, st *state, r *store.Resource[[]api.EnvConfig], wide *ui.Memo[bool]) {
	now := kit.Clock(func(time.Time) time.Duration { return clockTick })
	first := ui.NewMemo(store.Get(p.s, func() string {
		if len(r.Data) == 0 {
			return ""
		}
		return r.Data[0].ID
	}))
	envs := store.Get(p.s, func() []api.EnvConfig { return r.Data })
	ui.For(envs, func(env api.EnvConfig) string { return env.ID }, func(env api.EnvConfig) {
		p.row(tk, st, env, func() bool { return first.Get() != env.ID }, wide, now)
	})
}

func (p *Panel) emptyDescription() string {
	if p.scope == "worker" {
		return locales.EnvConfigEmptyWorker()
	}
	return ""
}

func (p *Panel) row(tk theme.Tokens, st *state, env api.EnvConfig, divided func() bool, wide *ui.Memo[bool], now *ui.Signal[time.Time]) {
	ui.Row().Style(style.MinHeight(rowMin), style.Align(style.Center), style.Gap(rowGap), style.Padding(rowPadY, rowPadEnd, rowPadY, rowPadStart),
		style.When(divided, style.BorderWidth(1, 0, 0, 0), style.BorderColor(tk.BorderSubtle))).Children(func() {
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(rowCopyGap)).Children(func() {
			key := ui.Text(env.Key).Style(style.Font(theme.FontMono), style.FontSize(keySize), style.TextColor(tk.Foreground), style.SingleLine(true))
			kit.Tooltip(tk, key, env.Key)
			ui.Row().Style(style.MinWidth(0), style.Align(style.Center), style.Gap(metaGap)).Children(func() {
				ui.Text(env.Masked).Style(style.Font(theme.FontMono), style.FontSize(metaSize), style.TextColor(tk.TextSecondary), style.SingleLine(true), style.MinWidth(0))
				ui.Show(wide, func() {
					ui.Text(metaSeparator).Style(style.FontSize(metaSize), style.TextColor(tk.TextMuted), style.NoShrink(true))
					ui.Text(func() string { return locales.EnvConfigUpdated(relative(env.UpdatedAt, now.Get())) }).
						Style(style.FontSize(metaSize), style.TextColor(tk.TextMuted), style.SingleLine(true), style.NoShrink(true))
				})
			})
		})
		ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(actionsGap)).Children(func() {
			copyLabel := locales.EnvConfigCopyKey(env.Key)
			kit.Tooltip(tk, kit.CopyIconButton(tk, env.Key, copyLabel), copyLabel)
			kit.IconButton(tk, "pencil", locales.EnvConfigEditAction(), kit.ButtonOpts{Variant: kit.Ghost, Size: kit.SizeSM}).
				Label(locales.EnvConfigEditLabel(env.Key)).OnClick(func() { st.edit.show(env) })
			kit.IconButton(tk, "trash-2", locales.EnvConfigDeleteAction(), kit.ButtonOpts{Variant: kit.Ghost, Size: kit.SizeSM}).
				Label(locales.EnvConfigDeleteLabel(env.Key)).OnClick(func() { st.del.show(env) })
		})
	})
}

func skeletonRowsView(tk theme.Tokens) {
	for i := range skeletonRows {
		row := ui.Row().Style(style.MinHeight(rowMin), style.Align(style.Center), style.Gap(rowGap), style.Padding(rowPadY, rowPadEnd, rowPadY, rowPadStart))
		if i > 0 {
			row.Style(style.BorderWidth(1, 0, 0, 0), style.BorderColor(tk.BorderSubtle))
		}
		row.Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(skeletonCopyGap)).Children(func() {
				kit.SkeletonBar(tk, skeletonKeyW, skeletonKeyH).Style(style.MaxWidth(style.Percent(100)))
				kit.SkeletonBar(tk, skeletonMetaW, skeletonMetaH).Style(style.MaxWidth(style.Percent(100)))
			})
			kit.SkeletonBar(tk, skeletonActionW, skeletonActionH)
		})
	}
}

func relative(ts int64, now time.Time) string {
	r := model.RelativeTime(ts, now)
	switch r.Unit {
	case "now":
		return locales.TimeJustNow()
	case "minutes":
		return locales.TimeMinutesAgo(r.N)
	case "hours":
		return locales.TimeHoursAgo(r.N)
	case "days":
		return locales.TimeDaysAgo(r.N)
	}
	return noTime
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
		ui.DynamicOn(func() string { return l10n.ErrorText(err.Get()) }, func(body string) {
			kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: title, Body: body})
		})
	})
}
