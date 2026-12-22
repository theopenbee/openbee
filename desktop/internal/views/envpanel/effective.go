package envpanel

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	effectiveHeaderTop    = 20
	effectiveHeaderBottom = 16
	effectivePadX         = 24
	effectiveBodyBottom   = 8
	effectiveRowPadY      = 12
	effectiveRowGap       = 4
	effectiveRowColumnGap = 16
	effectiveSkeletonGap  = 12
	effectiveSkeletonH    = 20
	effectiveNoteBottom   = 16
	sourceSize            = 12
)

func Effective(s *store.Store, workerID string) {
	tk := theme.Adaptive()
	global, worker := s.Envs("global", ""), s.Envs("worker", workerID)
	ensure(s, global, worker)
	rows := ui.NewMemoFunc(store.Get(s, func() []model.EffectiveVar {
		return model.EffectiveEnv(global.Data, worker.Data)
	}), slices.Equal)
	mode := store.Get(s, func() int {
		switch {
		case awaiting(global) || awaiting(worker):
			return listLoading
		case len(rows.Get()) == 0:
			return listEmpty
		}
		return listRows
	})
	ui.Column().Style(style.MinWidth(0), style.Overflow(style.Clip), style.Radius(theme.RadiusSurface), style.Background(tk.Surface), style.BorderWidth(cardBorder), style.BorderColor(tk.Border)).Children(func() {
		ui.Column().Style(style.Padding(effectiveHeaderTop, effectivePadX, effectiveHeaderBottom, effectivePadX)).Children(func() {
			ui.Text(locales.EnvConfigEffectiveTitle()).Style(style.FontSize(titleSize), style.FontWeight(style.Weight(mediumWeight)), style.SingleLine(true)).Role(ui.RoleHeading).Level(2)
			ui.Text(locales.WorkerDetailEffectiveEnvDescription()).Style(style.TextColor(tk.TextSecondary), style.Margin(descriptionGap, 0, 0, 0))
		})
		ui.Column().Style(style.Padding(0, 0, effectiveBodyBottom, 0)).Children(func() {
			ui.DynamicOn(mode, func(m int) {
				switch m {
				case listLoading:
					ui.Column().Style(style.Gap(effectiveSkeletonGap), style.Padding(0, effectivePadX, effectiveNoteBottom, effectivePadX)).Children(func() {
						for range skeletonRows {
							kit.SkeletonBar(tk, 0, effectiveSkeletonH)
						}
					})
				case listEmpty:
					ui.Text(locales.EnvConfigNoEffective()).Style(style.TextColor(tk.TextSecondary), style.Padding(0, effectivePadX, effectiveNoteBottom, effectivePadX))
				default:
					ui.For(rows, func(v model.EffectiveVar) string { return v.Key }, func(v model.EffectiveVar) { effectiveRow(tk, v) })
				}
			})
		})
	})
}

func awaiting(r *store.Resource[[]api.EnvConfig]) bool {
	return !r.Loaded && r.Err == nil
}

func effectiveRow(tk theme.Tokens, v model.EffectiveVar) {
	ui.Column().Style(style.Gap(effectiveRowGap), style.Padding(effectiveRowPadY, effectivePadX), style.BorderColor(tk.BorderSubtle), style.BorderWidth(1, 0, 0, 0)).Children(func() {
		ui.Row().Style(style.Align(style.Baseline), style.Gap(effectiveRowColumnGap)).Children(func() {
			ui.Text(v.Key).Style(style.Font(theme.FontMono), style.FontSize(keySize), style.TextColor(tk.Foreground), style.Grow(1), style.MinWidth(0))
			source := ui.Text(sourceLabel(v.Source)).Style(style.FontSize(sourceSize), style.SingleLine(true), style.NoShrink(true))
			if v.Source == "worker" {
				source.Style(style.FontWeight(style.Weight(mediumWeight)), style.TextColor(tk.Foreground))
			} else {
				source.Style(style.TextColor(tk.TextSecondary))
			}
		})
		ui.Text(v.Masked).Style(style.Font(theme.FontMono), style.FontSize(sourceSize), style.TextColor(tk.TextSecondary))
	})
}

func sourceLabel(source string) string {
	if source == "worker" {
		return locales.EnvConfigSourceWorker()
	}
	return locales.EnvConfigSourceGlobal()
}
