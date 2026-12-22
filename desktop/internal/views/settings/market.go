package settings

import (
	"reflect"
	"slices"
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/l10n"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	marketGap       = 24
	toolbarGap      = 16
	searchWidth     = 288
	gridGap         = 16
	cardPad         = 20
	cardHeadGap     = 12
	cardTitleGap    = 8
	cardNameSize    = 16
	cardMetaGap     = 2
	cardDescGap     = 12
	cardDescLines   = 2
	cardFooterGap   = 12
	installedGlyph  = 14
	installedGap    = 6
	skeletonCards   = 6
	skeletonLineGap = 12
	skeletonLineTop = 4
	skeletonFirstW  = 48
	skeletonFirstH  = 16
	skeletonRestH   = 12
	skeletonLastW   = 72
	groupsGap       = 32
	groupHeadGap    = 12
	versionJoin     = " · v"
	specJoin        = "@"
)

type marketState struct {
	query      *ui.Signal[string]
	refreshing *ui.Signal[bool]
}

type cardAction struct {
	action  model.CardAction
	created time.Time
}

func sameDeep[T any](a, b T) bool { return reflect.DeepEqual(a, b) }

func (d *Page) marketTab(tk theme.Tokens) {
	r := d.s.Plugins().Catalog
	d.ensure(r.Ensure)
	st := &marketState{query: ui.NewSignal(""), refreshing: ui.NewSignal(false)}
	load := loadOf(d.s, r)
	ui.Column().Style(s.MinWidth(0), s.Gap(marketGap)).Children(func() {
		d.marketToolbar(tk, st, r)
		ui.DynamicOn(load.Get, func(l loadState) {
			switch {
			case l.failed:
				kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: locales.PluginsCatalogError(), Body: l.err,
					ActionLabel: locales.CommonRetry(), ActionLoading: loading(d.s, r), OnAction: r.Invalidate})
			case !l.loaded:
				d.marketSkeleton(tk)
			default:
				d.marketGrid(tk, st, r)
			}
		})
	})
}

func (d *Page) marketToolbar(tk theme.Tokens, st *marketState, r *store.Resource[api.PluginCatalog]) {
	ui.Row().Style(s.MinWidth(0), s.Wrap(true), s.Align(s.End), s.GapX(toolbarGap), s.GapY(toolbarGap)).Children(func() {
		kit.Field(tk, locales.PluginsSearch(), "", "", func() {
			kit.SearchField(tk, st.query, locales.PluginsSearch(), locales.PluginsSearchPlaceholder()).
				Disabled(store.Get(d.s, func() bool { return !r.Loaded }))
		}).Style(s.MinWidth(0), s.Width(func() s.Length {
			if d.contentWidth() >= containerXL {
				return s.Px(searchWidth)
			}
			return s.Percent(100)
		}))
		ui.Row().Style(s.Height(theme.ControlMD), s.Align(s.Center)).Children(func() {
			kit.Button(tk, locales.PluginsRefreshCatalog, kit.ButtonOpts{Variant: kit.Ghost, Size: kit.SizeSM, Icon: "refresh-cw", Loading: st.refreshing.Get}).
				OnClick(func() { d.refreshCatalog(st) })
		})
	})
}

func (d *Page) refreshCatalog(st *marketState) {
	if st.refreshing.Peek() {
		return
	}
	st.refreshing.Set(true)
	d.s.Plugins().RefreshCatalog(func(err error) {
		st.refreshing.Set(false)
		d.toastError(err)
	})
}

func (d *Page) gridColumns() int {
	switch w := d.contentWidth(); {
	case w >= container4XL:
		return 3
	case w >= container3XL:
		return 2
	}
	return 1
}

func (d *Page) gridTracks() s.TrackList {
	return s.Repeat(d.gridColumns(), s.Fr(1))
}

func (d *Page) marketGrid(tk theme.Tokens, st *marketState, r *store.Resource[api.PluginCatalog]) {
	p := d.s.Plugins()
	list := ui.NewMemoFunc(func() []api.CatalogPlugin {
		query := st.query.Get()
		d.s.Track()
		return model.FilterCatalog(r.Data, query)
	}, sameDeep)
	groups := func() []model.TypeGroup[api.CatalogPlugin] {
		return model.GroupByType(list.Get(), func(p api.CatalogPlugin) string { return p.Category })
	}
	types := ui.NewMemoFunc(func() []string {
		var out []string
		for _, g := range groups() {
			out = append(out, g.Type)
		}
		return out
	}, slices.Equal)
	ui.Show(func() bool { return len(list.Get()) == 0 }, func() {
		insetCard(tk).Children(func() {
			kit.EmptyState(tk, "search-x", locales.PluginsNoResults(), locales.PluginsNoResultsHint(), func() {
				kit.Button(tk, locales.PluginsClearSearch, kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeMD}).
					OnClick(func() { st.query.Set("") })
			})
		})
	}, func() {
		ui.Column().Style(s.MinWidth(0), s.Gap(groupsGap)).Children(func() {
			ui.For(types, func(t string) string { return t }, func(t string) {
				items := func() []api.CatalogPlugin {
					for _, g := range groups() {
						if g.Type == t {
							return g.Items
						}
					}
					return nil
				}
				ui.Column().Style(s.MinWidth(0), s.Gap(groupHeadGap)).Children(func() {
					ui.Text(store.Get(d.s, func() string { return typeName(t, r.Data.Categories) })).Style(s.FontSize(textSize), s.FontWeight(s.Weight(mediumWeight))).
						Role(ui.RoleHeading).Level(2)
					ui.Box().Style(s.Columns(d.gridTracks), s.GapX(gridGap), s.GapY(gridGap), s.MinWidth(0)).Children(func() {
						ui.For(items, func(plugin api.CatalogPlugin) string { return plugin.ID }, func(plugin api.CatalogPlugin) {
							action := store.Get(d.s, func() cardAction {
								op, installing := model.PendingInstalls(p.Ops.Data)[plugin.Package]
								return cardAction{model.CatalogAction(plugin, installing || p.Requested(plugin.Package)), op.CreatedAt}
							})
							d.marketCard(tk, plugin, action)
						})
					})
				})
			})
		})
	})
}

func (d *Page) marketCard(tk theme.Tokens, plugin api.CatalogPlugin, action func() cardAction) {
	lang := i18n.Locale()
	name := displayName(plugin.Name, plugin.ID)
	insetCard(tk).Style(s.Padding(cardPad)).Children(func() {
		ui.Row().Style(s.MinWidth(0), s.Align(s.Center), s.Gap(cardHeadGap)).Children(func() {
			kit.PluginAvatar(tk, name, plugin.Icon, kit.AvatarMD)
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Row().Style(s.MinWidth(0), s.Wrap(true), s.Align(s.Center), s.Gap(cardTitleGap)).Children(func() {
					ui.Text(name).Style(s.FontSize(cardNameSize), s.FontWeight(s.Weight(mediumWeight)), s.SingleLine(true), s.MinWidth(0)).
						Role(ui.RoleHeading).Level(3)
					if plugin.Official {
						kit.SmallBadge(tk, locales.PluginsOfficial(), kit.ToneNeutral)
					}
					if notice := l10n.Localized(plugin.Deprecated, lang); notice != "" {
						kit.Tooltip(tk, kit.SmallBadge(tk, locales.PluginsDeprecated(), kit.ToneWarning), notice)
					}
				})
				ui.Text(plugin.ID+versionJoin+plugin.Version).Style(s.Font(theme.FontMono), s.FontSize(metaSize), s.TextColor(tk.TextSecondary), s.SingleLine(true), s.MinWidth(0), s.Margin(cardMetaGap, 0, 0, 0))
			})
			ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(func() {
				ui.DynamicOn(action, func(a cardAction) {
					d.marketAction(tk, plugin, a)
				})
			})
		})
		if desc := l10n.Localized(plugin.Description, lang); desc != "" {
			ui.Text(desc).Style(s.TextColor(tk.TextSecondary), s.MaxLines(cardDescLines), s.Margin(cardDescGap, 0, 0, 0))
		}
		if !plugin.Installed {
			return
		}
		ui.Box().Style(s.Grow(1))
		installedNote(tk, plugin).Style(s.Margin(cardFooterGap, 0, 0, 0))
	})
}

func installedNote(tk theme.Tokens, plugin api.CatalogPlugin) ui.Element {
	text := locales.PluginsInstalledVersion(plugin.InstalledVersion)
	if plugin.UpdateAvailable {
		text = locales.PluginsUpdateAvailable(plugin.InstalledVersion)
	}
	return ui.Row().Style(s.MinWidth(0), s.Align(s.Center), s.Gap(installedGap)).Children(func() {
		ui.Icon(icons.Get("check")).Style(s.Width(installedGlyph), s.Height(installedGlyph), s.NoShrink(true), s.TextColor(tk.Success))
		ui.Text(text).Style(s.FontSize(metaSize), s.TextColor(tk.TextSecondary), s.SingleLine(true), s.MinWidth(0))
	})
}

func (d *Page) marketAction(tk theme.Tokens, plugin api.CatalogPlugin, a cardAction) {
	secondary := kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM}
	install := func() {
		d.s.Plugins().Install(plugin.Package+specJoin+plugin.Version, func(_ api.PluginOperation, err error) { d.toastError(err) })
	}
	switch a.action {
	case model.ActionInstalling:
		kit.OperationProgress(tk, locales.PluginsActionInstallingShort(), a.created)
	case model.ActionUpdate:
		kit.Button(tk, locales.PluginsActionUpdate(plugin.Version), secondary).OnClick(install)
	case model.ActionConfigure:
		kit.Button(tk, locales.PluginsActionConfigure, secondary).OnClick(func() { d.Open(SectionPlugins, plugin.ID) })
	case model.ActionIncompatible:
		ui.Text(locales.PluginsActionIncompatible).Style(s.FontSize(metaSize), s.TextColor(tk.TextSecondary))
	default:
		secondary.Icon = "download"
		kit.Button(tk, locales.PluginsActionInstall, secondary).OnClick(install)
	}
}

func (d *Page) marketSkeleton(tk theme.Tokens) {
	ui.Box().Style(s.Columns(d.gridTracks), s.GapX(gridGap), s.GapY(gridGap), s.MinWidth(0)).Children(func() {
		for range skeletonCards {
			skeletonCard(tk)
		}
	})
}

func skeletonCard(tk theme.Tokens) {
	insetCard(tk).Style(s.Padding(cardPad+skeletonLineTop, cardPad, cardPad, cardPad), s.Gap(skeletonLineGap)).Children(func() {
		kit.SkeletonBar(tk, 0, skeletonFirstH).Style(s.Width(s.Percent(skeletonFirstW)))
		kit.SkeletonBar(tk, 0, skeletonRestH)
		kit.SkeletonBar(tk, 0, skeletonRestH).Style(s.Width(s.Percent(skeletonLastW)))
	})
}

func insetCard(tk theme.Tokens) ui.Element {
	return ui.Column().Style(s.MinWidth(0), s.Radius(theme.RadiusInset), s.BorderWidth(cardBorder), s.BorderColor(tk.Border), s.Background(tk.Surface))
}
