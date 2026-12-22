package auth

import (
	"context"
	"errors"
	"slices"

	"github.com/egoist/mygo/i18n"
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
	engineColumnWidth  = 560
	channelColumnWidth = 760
	channelGridMin     = 640
	choiceGap          = 12
	choicePadX         = 16
	choicePadY         = 12
	choiceTextGap      = 2
	choiceMetaSize     = 12
	choiceWeight       = 500
	choiceFace         = 36
	installedGlyph     = 16
	installedGap       = 6
	welcomeFooterTop   = 24
	welcomeFooterGap   = 12
	skeletonChoices    = 4
	skeletonLineGap    = 8
	skeletonNameW      = 40
	skeletonNameH      = 14
	skeletonDescW      = 72
	skeletonDescH      = 12
	specJoin           = "@"
)

type welcomeStep int

const (
	stepEngine welcomeStep = iota
	stepChannel
)

type welcomeTick struct {
	shown    bool
	revision uint64
}

type choiceItem struct {
	plugin     api.CatalogPlugin
	op         api.PluginOperation
	installing bool
}

var (
	oneColumn  = style.Repeat(1, style.Fr(1))
	twoColumns = style.Repeat(2, style.Fr(1))
)

func (a *Screens) Welcome(tk theme.Tokens, _ ui.Element, configure func(pluginID string)) {
	step := ui.NewSignal(stepEngine)
	skipping := ui.NewSignal(false)
	p := a.s.Plugins()
	ui.Watch(func() welcomeTick {
		a.s.Track()
		return welcomeTick{shown: a.nav.Path() == route.WelcomePath, revision: a.s.Revision()}
	}, func(v, _ welcomeTick) {
		if !v.shown {
			return
		}
		a.welcomeShown = true
		p.SetActive(true)
		p.Catalog.Ensure()
		p.Ops.Ensure()
	})
	ui.DynamicOn(step.Get, func(at welcomeStep) {
		if at == stepChannel {
			a.channelStep(tk, configure)
			return
		}
		a.layout(tk, engineColumnWidth, locales.WelcomeEngineTitle(), locales.WelcomeEngineDescription(), func() {
			a.choices(tk, model.PluginEngine, nil)
			ui.Row().Style(style.Align(style.Center), style.Gap(welcomeFooterGap), style.Margin(welcomeFooterTop, 0, 0, 0)).Children(func() {
				kit.Button(tk, locales.WelcomeSkip(), kit.ButtonOpts{Variant: kit.Ghost, Size: kit.SizeMD, Loading: skipping.Get}).
					OnClick(func() { a.skipWelcome(skipping) })
				ui.Text(locales.WelcomeEngineSkipHint()).Style(style.FontSize(choiceMetaSize), style.TextColor(tk.TextMuted), style.Grow(1), style.MinWidth(0))
				kit.Button(tk, locales.WelcomeNext(), kit.ButtonOpts{Size: kit.SizeMD, Disabled: store.Get(a.s, func() bool { return !engineInstalled(p.Catalog.Data) })}).
					OnClick(func() { step.Set(stepChannel) })
			})
		})
	})
}

func (a *Screens) channelStep(tk theme.Tokens, configure func(pluginID string)) {
	a.layout(tk, channelColumnWidth, locales.WelcomeChannelTitle(), locales.WelcomeChannelDescription(), func() {
		a.choices(tk, model.PluginChannel, func(id string) {
			a.s.FinishOnboarding()
			configure(id)
		})
		ui.Row().Style(style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(welcomeFooterGap), style.Margin(welcomeFooterTop, 0, 0, 0)).Children(func() {
			kit.Button(tk, locales.WelcomeSkip(), kit.ButtonOpts{Variant: kit.Ghost, Size: kit.SizeMD}).OnClick(a.leaveWelcome)
			kit.Button(tk, locales.WelcomeDone(), kit.ButtonOpts{Size: kit.SizeMD}).OnClick(a.leaveWelcome)
		})
	})
}

func (a *Screens) HideWelcome() {
	if !a.welcomeShown {
		return
	}
	a.welcomeShown = false
	a.s.Plugins().SetActive(false)
}

func (a *Screens) skipWelcome(skipping *ui.Signal[bool]) {
	if skipping.Peek() {
		return
	}
	skipping.Set(true)
	a.s.SkipOnboarding(func(err error) {
		skipping.Set(false)
		if err != nil {
			a.toastError(err)
			return
		}
		a.nav.Replace(route.ChatPath)
	})
}

func (a *Screens) leaveWelcome() {
	a.s.FinishOnboarding()
	a.nav.Replace(route.ChatPath)
}

func (a *Screens) choices(tk theme.Tokens, category string, configure func(pluginID string)) {
	c := ui.Current()
	size := c.Size()
	p := a.s.Plugins()
	r := p.Catalog
	columns := func() style.TrackList {
		if category == model.PluginChannel && size.Get().Width >= channelGridMin {
			return twoColumns
		}
		return oneColumn
	}
	loaded := ui.NewMemo(store.Get(a.s, func() bool { return r.Loaded }))
	items := store.Get(a.s, func() []choiceItem {
		pending := model.PendingInstalls(p.Ops.Data)
		var out []choiceItem
		for _, plugin := range r.Data.Plugins {
			if plugin.Category != category {
				continue
			}
			op, installing := pending[plugin.Package]
			out = append(out, choiceItem{plugin: plugin, op: op, installing: installing || p.Requested(plugin.Package)})
		}
		return out
	})
	ui.DynamicOn(store.Get(a.s, func() error { return r.Err }), func(err error) {
		if err != nil {
			kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: locales.PluginsCatalogError(), Body: l10n.ErrorText(err),
				ActionLabel: locales.CommonRetry(), ActionLoading: store.Get(a.s, func() bool { return r.Loading }), OnAction: r.Invalidate})
			return
		}
		ui.Box().Style(style.Columns(columns), style.GapX(choiceGap), style.GapY(choiceGap), style.MinWidth(0)).Children(func() {
			ui.Show(loaded, func() {
				ui.For(items, func(it choiceItem) string { return it.plugin.ID }, func(it choiceItem) {
					a.choice(tk, it.plugin, it.op, it.installing, configure)
				})
			}, func() {
				for range skeletonChoices {
					choiceSkeleton(tk)
				}
			})
		})
	})
}

func choiceRow(tk theme.Tokens) ui.Element {
	return ui.Row().Style(style.MinWidth(0), style.Align(style.Center), style.Gap(choiceGap), style.Padding(choicePadY, choicePadX), style.Radius(theme.Concentric(theme.RadiusSurface, cardPadding)), style.BorderWidth(1), style.BorderColor(tk.Border), style.Background(tk.Surface))
}

func (a *Screens) choice(tk theme.Tokens, plugin api.CatalogPlugin, op api.PluginOperation, installing bool, configure func(pluginID string)) {
	lang := i18n.Locale()
	name := l10n.Localized(plugin.Name, lang)
	if name == "" {
		name = plugin.ID
	}
	choiceRow(tk).Children(func() {
		kit.PluginAvatar(tk, name, plugin.Icon, kit.AvatarMD)
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(choiceTextGap)).Children(func() {
			ui.Text(name).Style(style.FontSize(bodySize), style.FontWeight(style.Weight(choiceWeight)), style.SingleLine(true), style.MinWidth(0)).Role(ui.RoleHeading).Level(2)
			if description := l10n.Localized(plugin.Description, lang); description != "" {
				ui.Text(description).Style(style.FontSize(choiceMetaSize), style.TextColor(tk.TextSecondary), style.SingleLine(true), style.MinWidth(0))
			}
		})
		ui.Row().Style(style.NoShrink(true), style.Align(style.Center)).Children(func() {
			a.choiceAction(tk, plugin, op, installing, configure)
		})
	})
}

func (a *Screens) choiceAction(tk theme.Tokens, plugin api.CatalogPlugin, op api.PluginOperation, installing bool, configure func(pluginID string)) {
	secondary := kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM}
	switch model.CatalogAction(plugin, installing) {
	case model.ActionInstalling:
		kit.OperationProgress(tk, locales.PluginsActionInstallingShort(), op.CreatedAt)
	case model.ActionIncompatible:
		ui.Text(locales.PluginsActionIncompatible()).Style(style.FontSize(choiceMetaSize), style.TextColor(tk.TextSecondary))
	case model.ActionInstall:
		secondary.Icon = "download"
		kit.Button(tk, locales.PluginsActionInstall(), secondary).OnClick(func() { a.install(plugin) })
	default:
		if configure != nil {
			kit.Button(tk, locales.PluginsActionConfigure(), secondary).OnClick(func() { configure(plugin.ID) })
			return
		}
		ui.Row().Style(style.MinHeight(theme.ControlSM), style.Align(style.Center), style.Gap(installedGap)).Children(func() {
			ui.Icon(icons.Get("check")).Style(style.Width(installedGlyph), style.Height(installedGlyph), style.NoShrink(true), style.TextColor(tk.Success))
			ui.Text(locales.WelcomeInstalled()).Style(style.FontSize(bodySize), style.TextColor(tk.TextSecondary), style.SingleLine(true))
		})
	}
}

func (a *Screens) install(plugin api.CatalogPlugin) {
	a.s.Plugins().Install(plugin.Package+specJoin+plugin.Version, func(_ api.PluginOperation, err error) {
		if err != nil {
			a.toastError(err)
		}
	})
}

func (a *Screens) toastError(err error) {
	if !errors.Is(err, context.Canceled) {
		a.s.Toast(kit.Toast{Tone: kit.ToneDanger, Title: l10n.ErrorText(err)})
	}
}

func choiceSkeleton(tk theme.Tokens) {
	choiceRow(tk).Children(func() {
		kit.SkeletonCircle(tk, choiceFace)
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(skeletonLineGap)).Children(func() {
			kit.SkeletonBar(tk, 0, skeletonNameH).Style(style.Width(style.Percent(skeletonNameW)))
			kit.SkeletonBar(tk, 0, skeletonDescH).Style(style.Width(style.Percent(skeletonDescW)))
		})
	})
}

func engineInstalled(catalog api.PluginCatalog) bool {
	return slices.ContainsFunc(catalog.Plugins, func(p api.CatalogPlugin) bool {
		return p.Category == model.PluginEngine && p.Installed
	})
}
