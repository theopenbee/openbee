package settings

import (
	"slices"
	"strconv"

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
	tablePadX       = 24
	tableHeadTop    = 20
	tableHeadBottom = 16
	tableHeadGap    = 16
	tableBottom     = 8
	tableColumnsPad = 8
	tableGap        = 16
	tableRowPadY    = 16
	tableRowGap     = 12
	statusColumn    = 192
	actionsColumn   = 176
	actionsGap      = 8
	nameGap         = 12
	errorGap        = 4
	rowMenuWidth    = 192
	rowMenuGlyph    = 16
	menuItemHeight  = 36
	menuItemPadX    = 11
	menuItemGap     = 10
	menuItemInset   = 6
	menuSeparatorY  = 4
	menuDangerTint  = 0.08
	menuDisabled    = 0.25
	skeletonRows    = 4
	skeletonColumns = 3
	skeletonColumnW = 80
	skeletonColumnH = 12
	skeletonFace    = 32
	skeletonNameW   = 128
	skeletonCellW   = 80
	skeletonCellH   = 16
	skeletonGapX    = 32
	skeletonFaceGap = 12
	groupPadTop     = 16
	groupPadBottom  = 8
)

type installedLoad struct {
	loadState
	empty bool
}

func (d *Page) installedTab(tk theme.Tokens) {
	p := d.s.Plugins()
	r := p.List
	d.ensure(p.Catalog.Ensure)
	remove := newUninstallState()
	load := ui.NewMemo(store.Get(d.s, func() installedLoad {
		if r.Err != nil {
			return installedLoad{loadState: loadState{failed: true, err: l10n.ErrorText(r.Err)}}
		}
		return installedLoad{loadState: loadState{loaded: r.Loaded}, empty: len(r.Data) == 0}
	}))
	ui.Column().Style(s.MinWidth(0)).Children(func() {
		ui.DynamicOn(load.Get, func(l installedLoad) {
			switch {
			case l.failed:
				kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: locales.PluginsInstalledError(), Body: l.err,
					ActionLabel: locales.CommonRetry(), ActionLoading: loading(d.s, r), OnAction: r.Invalidate})
			case !l.loaded:
				installedSkeleton(tk)
			case l.empty:
				insetCard(tk).Children(func() {
					kit.EmptyState(tk, "puzzle", locales.PluginsEmptyInstalledTitle(), locales.PluginsEmptyInstalledDescription(), func() {
						kit.Button(tk, locales.PluginsEmptyInstalledAction, kit.ButtonOpts{Variant: kit.Primary, Size: kit.SizeMD}).
							OnClick(func() { d.pluginsTab.Set(tabMarket) })
					})
				})
			default:
				d.installedPanel(tk, remove)
			}
		})
		d.uninstallDialog(tk, remove)
	})
}

func (d *Page) installedPanel(tk theme.Tokens, remove *uninstallState) {
	p := d.s.Plugins()
	list := ui.NewMemoFunc(store.Get(d.s, func() []api.PluginStatus { return p.List.Data }), sameDeep)
	groups := func() []model.TypeGroup[api.PluginStatus] {
		return model.GroupByType(list.Get(), func(p api.PluginStatus) string { return p.Type })
	}
	types := ui.NewMemoFunc(func() []string {
		var out []string
		for _, g := range groups() {
			out = append(out, g.Type)
		}
		return out
	}, slices.Equal)
	wide := ui.NewMemo(func() bool { return d.contentWidth() >= container3XL })
	summary := func() string {
		l := list.Get()
		return locales.PluginsInstalledSummary(len(l), strconv.Itoa(model.CountActive(l)))
	}
	insetCard(tk).Style(s.Overflow(s.Clip), s.Padding(0, 0, tableBottom, 0)).Children(func() {
		ui.Row().Style(s.MinWidth(0), s.Align(s.Start), s.Justify(s.SpaceBetween), s.Gap(tableHeadGap), s.Padding(tableHeadTop, tablePadX, tableHeadBottom, tablePadX)).Children(func() {
			heading(locales.PluginsInstalledTitle).Style(s.SingleLine(true), s.MinWidth(0))
			ui.Text(summary).Style(s.FontSize(metaSize), s.FontFeatures("tnum"), s.TextColor(tk.TextSecondary), s.SingleLine(true), s.NoShrink(true))
		})
		ui.DynamicOn(wide.Get, func(wide bool) {
			if wide {
				tableColumns(tk)
			}
			ui.For(types, func(t string) string { return t }, func(t string) {
				items := func() []api.PluginStatus {
					for _, g := range groups() {
						if g.Type == t {
							return g.Items
						}
					}
					return nil
				}
				ui.Text(store.Get(d.s, func() string { return typeName(t, p.Catalog.Data.Categories) })).Style(s.FontSize(textSize), s.FontWeight(s.Weight(mediumWeight)), s.Padding(groupPadTop, tablePadX, groupPadBottom, tablePadX)).
					Role(ui.RoleHeading).Level(3)
				ui.For(items, func(plugin api.PluginStatus) string { return plugin.ID }, func(plugin api.PluginStatus) {
					d.installedRow(tk, remove, plugin, wide)
				})
			})
		})
	})
}

func tableColumns(tk theme.Tokens) {
	ui.Row().Style(s.MinWidth(0), s.Gap(tableGap), s.Padding(0, tablePadX, tableColumnsPad, tablePadX), s.TextColor(tk.TextSecondary)).Children(func() {
		column := func(text func() string, width float32) {
			cell := ui.Text(text).Style(s.FontSize(metaSize), s.SingleLine(true), s.MinWidth(0))
			if width > 0 {
				cell.Style(s.Width(width), s.NoShrink(true))
			} else {
				cell.Style(s.Grow(1), s.Basis(0))
			}
		}
		column(locales.PluginsColumnsPlugin, 0)
		column(locales.PluginsColumnsStatus, statusColumn)
		ui.Box().Style(s.Width(actionsColumn), s.NoShrink(true))
	})
}

func (d *Page) installedRow(tk theme.Tokens, remove *uninstallState, plugin api.PluginStatus, wide bool) {
	p := d.s.Plugins()
	name := displayName(plugin.Name, plugin.ID)
	busy := store.Get(d.s, func() bool { return p.Uninstalling(plugin.ID) })
	var row ui.Element
	if wide {
		row = ui.Row().Style(s.Align(s.Center), s.Gap(tableGap))
	} else {
		row = ui.Column().Style(s.Gap(tableRowGap))
	}
	row.Style(s.MinWidth(0), s.Padding(tableRowPadY, tablePadX), s.BorderColor(tk.BorderSubtle), s.BorderWidth(cardBorder, 0, 0, 0)).Children(func() {
		if wide {
			d.pluginLink(tk, plugin, name).Style(s.Grow(1), s.Basis(0))
			stateCell(tk, plugin, busy).Style(s.Width(statusColumn), s.NoShrink(true))
			d.rowActions(tk, remove, plugin, name, busy).Style(s.Width(actionsColumn), s.NoShrink(true))
			return
		}
		ui.Row().Style(s.MinWidth(0), s.Align(s.Center), s.Gap(tableGap)).Children(func() {
			d.pluginLink(tk, plugin, name).Style(s.Grow(1))
			d.rowActions(tk, remove, plugin, name, busy).Style(s.NoShrink(true))
		})
		stateCell(tk, plugin, busy)
	})
}

func (d *Page) pluginLink(tk theme.Tokens, plugin api.PluginStatus, name string) ui.Element {
	icon := store.Get(d.s, func() string { return model.PluginIcon(plugin, d.s.Plugins().Catalog.Data.Plugins) })
	return ui.ButtonBase().Label(name).Group().Style(s.MinWidth(0), s.Align(s.Center), s.Justify(s.Start), s.Gap(nameGap)).
		OnClick(func() { d.Open(SectionPlugins, plugin.ID) }).Children(func() {
		ui.DynamicOn(icon, func(icon string) {
			kit.PluginAvatar(tk, name, icon, kit.AvatarMD)
		})
		ui.Column().Style(s.MinWidth(0), s.Shrink(1)).Children(func() {
			ui.Text(name).Style(
				s.FontSize(textSize), s.FontWeight(s.Weight(mediumWeight)), s.TextColor(tk.Foreground),
				s.GroupHover(s.TextColor(tk.TextSecondary)), s.GroupPressed(s.TextColor(tk.TextSecondary)), navColors,
				s.SingleLine(true), s.MinWidth(0),
			)
			ui.Text(plugin.ID).Style(s.Font(theme.FontMono), s.FontSize(metaSize), s.TextColor(tk.TextSecondary), s.SingleLine(true), s.MinWidth(0))
		})
	})
}

func showsError(plugin api.PluginStatus) bool {
	return plugin.Error != "" && (plugin.State == "failed" || plugin.State == "retrying")
}

func stateCell(tk theme.Tokens, plugin api.PluginStatus, uninstalling func() bool) ui.Element {
	return ui.Column().Style(s.MinWidth(0), s.Gap(errorGap), s.Align(s.Start)).Children(func() {
		stateBadge(tk, func() string { return plugin.State }, uninstalling)
		if showsError(plugin) {
			text := ui.Text(plugin.Error).Style(s.FontSize(metaSize), s.TextColor(tk.Danger), s.SingleLine(true), s.MinWidth(0), s.MaxWidth(s.Percent(100)))
			kit.Tooltip(tk, text, plugin.Error)
		}
	})
}

func (d *Page) rowActions(tk theme.Tokens, remove *uninstallState, plugin api.PluginStatus, name string, busy func() bool) ui.Element {
	p := d.s.Plugins()
	acting := store.Get(d.s, func() bool { return p.Acting() || p.Pending[plugin.ID] })
	enabled := ui.NewSignal(false)
	ui.Watch(store.Get(d.s, func() bool { return p.Enabled(plugin) }), func(on, _ bool) { enabled.Set(on) })
	locked := func() bool { return busy() || acting() || (!plugin.Enabled && plugin.State == stateNoConfig) }
	return ui.Row().Style(s.Align(s.Center), s.Justify(s.End), s.Gap(actionsGap)).Children(func() {
		kit.Switch(tk, enabled, locales.PluginsActionToggle(name), locked).
			OnChange(func() { p.Toggle(plugin.ID, enabled.Peek(), nil) })
		ui.Show(func() bool { return d.contentWidth() >= containerLG }, func() {
			kit.Button(tk, locales.PluginsActionConfigure, kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM, Disabled: busy}).
				OnClick(func() { d.Open(SectionPlugins, plugin.ID) })
		})
		d.rowMenu(tk, remove, plugin, name, busy, acting)
	})
}

func (d *Page) rowMenu(tk theme.Tokens, remove *uninstallState, plugin api.PluginStatus, name string, busy, acting func() bool) {
	open := ui.NewSignal(false)
	ui.Watch(busy, func(b, _ bool) {
		if b {
			open.Set(false)
		}
	})
	hover := s.Of(s.Background(tk.SurfaceMuted), s.TextColor(tk.Foreground))
	b := ui.ButtonBase().Label(locales.PluginsActionMoreFor(name)).Role(ui.RoleMenuButton).Disabled(busy).Style(
		s.Width(theme.ControlSM), s.Height(theme.ControlSM), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		s.Radius(theme.RadiusControl), s.Background(tk.SurfaceMuted.Alpha(0)), s.TextColor(tk.TextSecondary),
		s.When(open, s.Background(tk.SurfaceMuted)), s.Hover(hover), s.Pressed(hover),
		s.Disabled(s.Background(tk.SurfaceMuted.Alpha(0)), s.TextColor(tk.TextMuted)), navColors,
	)
	b.Expanded(open).OnClick(func() { open.Set(!open.Peek()) }).Children(func() {
		ui.Icon(icons.Get("ellipsis")).Style(s.Width(rowMenuGlyph), s.Height(rowMenuGlyph))
	})
	p := d.s.Plugins()
	kit.Popover(tk, b, open, rowMenuWidth, func() {
		ui.Column().FocusGroup(ui.Vertical).Role(ui.RoleMenu).Children(func() {
			restartLocked := func() bool { return !plugin.Enabled || acting() }
			menuItem(tk, "rotate-cw", locales.PluginsActionRestart(), false, restartLocked, func() {
				open.Set(false)
				p.Restart(plugin.ID, nil)
			})
			ui.Box().Style(s.Height(cardBorder), s.Margin(menuSeparatorY, -menuSeparatorY), s.Background(tk.BorderSubtle))
			menuItem(tk, "trash-2", locales.PluginsActionUninstall(), true, nil, func() {
				open.Set(false)
				remove.show(plugin.ID, name, plugin.Type)
			})
		})
	})
}

func menuItem(tk theme.Tokens, icon, text string, danger bool, disabled func() bool, onClick func()) {
	fg, glyph, tint := tk.Foreground, tk.TextSecondary, tk.SurfaceMuted
	if danger {
		fg, glyph, tint = tk.Danger, tk.Danger, tk.SurfaceRaised.Mix(tk.Danger, menuDangerTint)
	}
	lit := s.Background(tint)
	item := ui.ButtonBase().Label(text).Role(ui.RoleMenuItem).Style(
		s.MinHeight(menuItemHeight), s.PaddingX(menuItemPadX), s.Gap(menuItemGap), s.Align(s.Center), s.Justify(s.Start),
		s.Radius(theme.Concentric(theme.RadiusPanel, menuItemInset)), s.FontSize(textSize), s.TextColor(fg),
		s.Background(tint.Alpha(0)), s.Hover(lit), s.Pressed(lit), s.FocusVisible(lit),
		s.Disabled(s.Background(tint.Alpha(0)), s.Opacity(menuDisabled)), navColors,
	)
	if disabled != nil {
		item.Disabled(disabled)
	}
	item.FocusRing(false).OnClick(onClick).Children(func() {
		ui.Icon(icons.Get(icon)).Style(s.Width(rowMenuGlyph), s.Height(rowMenuGlyph), s.NoShrink(true), s.TextColor(glyph))
		ui.Text(text).Style(s.SingleLine(true))
	})
}

func installedSkeleton(tk theme.Tokens) {
	insetCard(tk).Style(s.Overflow(s.Clip)).Children(func() {
		ui.Row().Style(s.Gap(skeletonGapX), s.Padding(tableRowPadY, tablePadX), s.BorderColor(tk.BorderSubtle), s.BorderWidth(0, 0, cardBorder, 0)).Children(func() {
			for range skeletonColumns {
				kit.SkeletonBar(tk, skeletonColumnW, skeletonColumnH)
			}
		})
		for i := range skeletonRows {
			row := ui.Row().Style(s.Align(s.Center), s.Gap(skeletonGapX), s.Padding(tableRowPadY, tablePadX))
			if i > 0 {
				row.Style(s.BorderColor(tk.BorderSubtle), s.BorderWidth(cardBorder, 0, 0, 0))
			}
			row.Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(skeletonFaceGap)).Children(func() {
					kit.SkeletonCircle(tk, skeletonFace)
					kit.SkeletonBar(tk, skeletonNameW, skeletonCellH)
				})
				for range skeletonColumns - 1 {
					kit.SkeletonBar(tk, skeletonCellW, skeletonCellH)
				}
			})
		}
	})
}
