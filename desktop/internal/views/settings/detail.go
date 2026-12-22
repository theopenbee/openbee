package settings

import (
	"slices"
	"strings"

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
	backGap          = 6
	backGlyph        = 16
	backBottom       = 16
	detailNameSize   = 22
	detailSectionGap = 24
	detailHeadGapX   = 24
	detailHeadGapY   = 16
	detailMetaTop    = 8
	detailMetaGap    = 8
	detailActionsGap = 8
	detailInfoWidth  = 320
	detailSkeletons  = 2
	setupCardPadX    = 24
	setupCardPadY    = 20
	setupCardGap     = 16
	setupHintGap     = 4
	setupTitleSize   = 16
	infoFieldGap     = 20
	infoLabelGap     = 4
	infoNoteGap      = 8
	infoUpdateGap    = 12
	linkGlyph        = 14
	linkGap          = 4
	stateFailed      = "failed"
	sourceNpm        = "npm"
	sourcePath       = "path"
	metaJoin         = " · "
)

var linkSchemes = []string{"https://", "http://"}

type detailState struct {
	c         *ui.Context
	remove    *uninstallState
	reset     *ui.Signal[int]
	saving    *ui.Signal[bool]
	saved     *ui.Signal[bool]
	stopSaved func()
}

func newDetailState() *detailState {
	st := &detailState{
		c: ui.Current(), remove: newUninstallState(), reset: ui.NewSignal(0),
		saving: ui.NewSignal(false), saved: ui.NewSignal(false), stopSaved: func() {},
	}
	ui.OnCleanup(func() { st.stopSaved() })
	return st
}

func (st *detailState) flash() {
	st.stopSaved()
	st.saved.Set(true)
	st.stopSaved = st.c.After(detailSavedFlash, func() { st.saved.Set(false) })
}

func (d *Page) pluginDetail(tk theme.Tokens, id string) {
	p := d.s.Plugins()
	r := p.Detail(id)
	if r.Err != nil {
		r.Invalidate()
	}
	d.ensure(func() { p.Watch(id) }, p.List.Ensure, p.Ops.Ensure, p.Catalog.Ensure, r.Ensure)
	st := newDetailState()
	load := loadOf(d.s, r)
	ui.Column().Style(s.MinWidth(0)).Children(func() {
		ui.DynamicOn(load.Get, func(l loadState) {
			switch {
			case l.failed:
				d.backLink(tk)
				d.detailError(tk, r, l)
			case !l.loaded:
				detailSkeleton(tk)
			default:
				d.detailPage(tk, st, r)
			}
		})
	})
}

func (d *Page) backLink(tk theme.Tokens) {
	lit := s.TextColor(tk.Foreground)
	ui.ButtonBase().Label(locales.PluginsDetailBack).Role(ui.RoleLink).Style(
		s.AlignSelf(s.Start), s.MinHeight(theme.ControlSM), s.Gap(backGap), s.Align(s.Center), s.FontSize(textSize),
		s.Margin(0, 0, backBottom, 0), s.TextColor(tk.TextSecondary), s.Hover(lit), s.Pressed(lit), navColors,
	).OnClick(func() { d.showPlugins(tabInstalled) }).Children(func() {
		ui.Icon(icons.Get("arrow-left")).Style(s.Size(backGlyph))
		ui.Text(locales.PluginsDetailBack).Style(s.SingleLine(true))
	})
}

func (d *Page) detailError(tk theme.Tokens, r *store.Resource[api.PluginDetail], l loadState) {
	if l.notFound {
		insetCard(tk).Children(func() {
			kit.EmptyState(tk, "package-x", locales.PluginsDetailNotFound(), locales.PluginsDetailNotFoundHint(), func() {
				kit.Button(tk, locales.PluginsEmptyInstalledAction, kit.ButtonOpts{Variant: kit.Primary, Size: kit.SizeMD}).
					OnClick(func() { d.showPlugins(tabMarket) })
			})
		})
		return
	}
	kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: locales.PluginsDetailLoadError(), Body: l.err,
		ActionLabel: locales.CommonRetry(), ActionLoading: loading(d.s, r), OnAction: r.Invalidate})
}

func detailSkeleton(tk theme.Tokens) {
	ui.Column().Style(s.MinWidth(0), s.Gap(detailSectionGap)).Children(func() {
		for range detailSkeletons {
			skeletonCard(tk)
		}
	})
}

type detailShape struct {
	name          string
	kind          string
	setup         bool
	setupLabel    string
	settingsShown bool
	hint          string
}

func shapeOf(detail api.PluginDetail) detailShape {
	name := displayName(detail.Name, detail.ID)
	setupLabel := l10n.Localized(detail.SetupLabel, i18n.Locale())
	if setupLabel == "" {
		setupLabel = locales.PluginsSetupDefaultLabel()
	}
	channel := model.IsChannel(detail.Type)
	hint := locales.PluginsDetailSettingsHint(name)
	if !channel {
		hint = locales.PluginsDetailSettingsHintEngine()
	}
	return detailShape{
		name: name, kind: detail.Type, setup: detail.HasSetup && channel, setupLabel: setupLabel,
		settingsShown: channel || len(detail.Fields) > 0, hint: hint,
	}
}

type setupDialogKey struct {
	shown bool
	title string
}

func (d *Page) detailPage(tk theme.Tokens, st *detailState, r *store.Resource[api.PluginDetail]) {
	detail := ui.NewMemoFunc(store.Get(d.s, func() api.PluginDetail { return r.Data }), sameDeep)
	shape := ui.NewMemo(func() detailShape { return shapeOf(detail.Get()) })
	ui.DynamicOn(shape.Get, func(sh detailShape) {
		d.detailBody(tk, st, detail, sh)
	})
	d.uninstallDialog(tk, st.remove)
	setupKey := func() setupDialogKey {
		sh := shape.Get()
		return setupDialogKey{shown: sh.setup, title: sh.setupLabel}
	}
	ui.DynamicOn(setupKey, func(k setupDialogKey) {
		if k.shown {
			d.setupDialog(tk, k.title)
		}
	})
}

func (d *Page) detailBody(tk theme.Tokens, st *detailState, detail *ui.Memo[api.PluginDetail], sh detailShape) {
	p := d.s.Plugins()
	id := detail.Peek().ID
	removing := store.Get(d.s, func() bool { return p.Uninstalling(id) })
	d.backLink(tk)
	d.detailHeader(tk, st, detail, sh, removing)
	d.detailBanner(tk, detail)
	hasMain := sh.setup || sh.settingsShown
	wide := func() bool { return hasMain && d.contentWidth() >= container3XL }
	ui.Column().Style(s.MinWidth(0), s.Gap(detailSectionGap), s.When(wide, s.Direction(s.Horizontal), s.Align(s.Start))).Children(func() {
		if hasMain {
			ui.Column().Style(s.MinWidth(0), s.Gap(detailSectionGap), s.When(wide, s.Grow(1), s.Basis(0))).Children(func() {
				if sh.setup {
					d.setupCard(tk, id, sh.setupLabel)
				}
				if sh.settingsShown {
					kit.Panel(tk, locales.PluginsDetailSettings(), sh.hint, nil, func() {
						d.settingsForm(tk, st, detail, sh.name)
					}).Style(s.Radius(theme.RadiusInset))
				}
			})
		}
		ui.Column().Style(s.MinWidth(0), s.When(wide, s.Width(detailInfoWidth), s.NoShrink(true))).Children(func() {
			d.infoPanel(tk, detail)
		})
	})
}

func catalogEntry(catalog api.PluginCatalog, id string) (api.CatalogPlugin, bool) {
	if i := slices.IndexFunc(catalog.Plugins, func(p api.CatalogPlugin) bool { return p.ID == id }); i >= 0 {
		return catalog.Plugins[i], true
	}
	return api.CatalogPlugin{}, false
}

func (d *Page) detailHeader(tk theme.Tokens, st *detailState, detail *ui.Memo[api.PluginDetail], sh detailShape, removing func() bool) {
	p := d.s.Plugins()
	id := detail.Peek().ID
	meta := func() string {
		v := detail.Get()
		if v.Package != "" {
			return v.Package + metaJoin + v.ID
		}
		return v.ID
	}
	official := store.Get(d.s, func() bool {
		entry, _ := catalogEntry(p.Catalog.Data, id)
		return entry.Official
	})
	ui.Row().Style(
		s.MinWidth(0), s.Wrap(true), s.Align(s.Start), s.Justify(s.SpaceBetween), s.GapX(detailHeadGapX), s.GapY(detailHeadGapY),
		s.Margin(0, 0, detailSectionGap, 0),
	).Children(func() {
		ui.Column().Style(s.MinWidth(0), s.Shrink(1)).Children(func() {
			ui.Text(sh.name).Style(s.FontSize(detailNameSize), s.FontWeight(s.Weight(mediumWeight))).Role(ui.RoleHeading).Level(2)
			ui.Row().Style(s.MinWidth(0), s.Wrap(true), s.Align(s.Center), s.Gap(detailMetaGap), s.Margin(detailMetaTop, 0, 0, 0)).Role(ui.RoleStatus).Children(func() {
				stateBadge(tk, func() string { return detail.Get().State }, removing)
				ui.Show(official, func() { kit.SmallBadge(tk, locales.PluginsOfficial(), kit.ToneNeutral) })
				ui.Text(meta).Style(s.Font(theme.FontMono), s.FontSize(metaSize), s.TextColor(tk.TextSecondary), s.MinWidth(0))
			})
		})
		d.detailActions(tk, st, detail, sh, removing)
	})
}

func (d *Page) detailActions(tk theme.Tokens, st *detailState, detail *ui.Memo[api.PluginDetail], sh detailShape, removing func() bool) {
	p := d.s.Plugins()
	id := detail.Peek().ID
	busy := store.Get(d.s, func() bool { return p.Acting() || p.Pending[id] })
	kind := store.Get(d.s, func() string { return p.Action(id) })
	enabled := store.Get(d.s, func() bool { return p.Enabled(detail.Get().PluginStatus) })
	toggling := func() bool { k := kind(); return k == store.ActionEnable || k == store.ActionDisable }
	restarting := func() bool { return kind() == store.ActionRestart }
	opts := func(loading, blocked func() bool) kit.ButtonOpts {
		return kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM, Loading: loading, Disabled: func() bool {
			return removing() || blocked() || (busy() && !loading())
		}}
	}
	toggleText := func() string {
		if enabled() {
			return locales.PluginsActionDisable()
		}
		return locales.PluginsActionEnable()
	}
	unconfigured := func() bool { return !enabled() && detail.Get().State == stateNoConfig }
	ui.Row().Style(s.NoShrink(true), s.Wrap(true), s.Align(s.Center), s.Gap(detailActionsGap)).Children(func() {
		kit.Button(tk, toggleText, opts(toggling, unconfigured)).OnClick(func() { p.Toggle(id, !ui.Untrack(enabled), nil) })
		restart := opts(restarting, kit.Not(enabled))
		restart.Icon = "rotate-cw"
		kit.Button(tk, locales.PluginsActionRestart, restart).OnClick(func() { p.Restart(id, nil) })
		kit.Button(tk, locales.PluginsActionUninstall, kit.ButtonOpts{Variant: kit.Danger, Size: kit.SizeSM, Icon: "trash-2", Disabled: removing}).
			OnClick(func() { st.remove.showLeaving(id, sh.name, sh.kind) })
	})
}

type bannerKey struct {
	shown   bool
	failed  bool
	enabled bool
	err     string
}

func (d *Page) detailBanner(tk theme.Tokens, detail *ui.Memo[api.PluginDetail]) {
	p := d.s.Plugins()
	id := detail.Peek().ID
	key := store.Get(d.s, func() bannerKey {
		v := detail.Get()
		if !showsError(v.PluginStatus) {
			return bannerKey{}
		}
		return bannerKey{shown: true, failed: v.State == stateFailed, enabled: p.Enabled(v.PluginStatus), err: v.Error}
	})
	ui.DynamicOn(key, func(k bannerKey) {
		if !k.shown {
			return
		}
		o := kit.AlertOpts{Tone: kit.ToneWarning, Title: locales.PluginsDetailRetryingTitle(), Body: k.err, Mono: true}
		if k.failed {
			o.Tone, o.Title = kit.ToneDanger, locales.PluginsDetailFailedTitle()
			if k.enabled {
				restarting := store.Get(d.s, func() bool { return p.Action(id) == store.ActionRestart })
				o.ActionLabel, o.ActionLoading = locales.PluginsDetailRestartNow(), restarting
				o.ActionDisabled = store.Get(d.s, func() bool { return !restarting() && (p.Acting() || p.Pending[id]) })
				o.OnAction = func() { p.Restart(id, nil) }
			}
		}
		kit.Alert(tk, o).Style(s.Margin(0, 0, detailSectionGap, 0))
	})
}

func (d *Page) setupCard(tk theme.Tokens, id, label string) {
	insetCard(tk).Style(s.Padding(setupCardPadY, setupCardPadX)).Children(func() {
		ui.Row().Style(s.MinWidth(0), s.Wrap(true), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(setupCardGap)).Children(func() {
			ui.Column().Style(s.MinWidth(0), s.Shrink(1)).Children(func() {
				ui.Text(label).Style(s.FontSize(setupTitleSize), s.FontWeight(s.Weight(mediumWeight))).Role(ui.RoleHeading).Level(3)
				ui.Text(locales.PluginsSetupCardHint).Style(s.TextColor(tk.TextSecondary), s.Margin(setupHintGap, 0, 0, 0))
			})
			kit.Button(tk, locales.PluginsSetupStart, kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeMD, Icon: "qr-code"}).
				OnClick(func() { d.startSetup(id) })
		})
	})
}

type infoView struct {
	pkg, version, source, path string
	repository, license        string
	listed                     bool
	update, installable        bool
	latest, entryPackage       string
}

func (d *Page) infoPanel(tk theme.Tokens, detail *ui.Memo[api.PluginDetail]) {
	p := d.s.Plugins()
	view := store.Get(d.s, func() infoView {
		v := detail.Get()
		entry, listed := catalogEntry(p.Catalog.Data, v.ID)
		return infoView{
			pkg: v.Package, version: v.Version, source: v.Source, path: v.Path,
			repository: entry.Repository, license: entry.License, listed: listed,
			update: entry.UpdateAvailable, installable: entry.Installable, latest: entry.Version, entryPackage: entry.Package,
		}
	})
	ui.DynamicOn(view, func(v infoView) {
		kit.Panel(tk, locales.PluginsDetailInfo(), "", nil, func() {
			ui.Column().Style(s.MinWidth(0), s.Gap(infoFieldGap)).Children(func() {
				if v.pkg != "" {
					infoField(tk, locales.PluginsDetailPackage(), func() { infoValue(tk, v.pkg, true) })
				}
				infoField(tk, locales.PluginsDetailVersion(), func() { d.versionValue(tk, v) })
				infoField(tk, locales.PluginsDetailSource(), func() { infoValue(tk, sourceLabel(v.source), false) })
				if v.source == sourcePath {
					infoField(tk, locales.PluginsDetailPath(), func() { infoValue(tk, v.path, true) })
				}
				if v.repository != "" {
					infoField(tk, locales.PluginsDetailRepository(), func() { repositoryLink(tk, v.repository) })
				}
				if v.license != "" {
					infoField(tk, locales.PluginsDetailLicense(), func() { infoValue(tk, v.license, false) })
				}
			})
		}).Style(s.Radius(theme.RadiusInset))
	})
}

func infoField(tk theme.Tokens, label string, value func()) {
	ui.Column().Style(s.MinWidth(0), s.Gap(infoLabelGap)).Children(func() {
		ui.Text(label).Style(s.FontSize(metaSize), s.TextColor(tk.TextSecondary))
		value()
	})
}

func infoValue(tk theme.Tokens, text string, mono bool) ui.Element {
	t := ui.Text(text).Style(s.FontSize(textSize), s.TextColor(tk.Foreground), s.MinWidth(0)).Selectable()
	if mono {
		t.Style(s.Font(theme.FontMono))
	}
	return t
}

func sourceLabel(source string) string {
	switch source {
	case sourceNpm:
		return locales.PluginsDetailSourceNpm()
	case sourcePath:
		return locales.PluginsDetailSourcePath()
	}
	return source
}

func (d *Page) versionValue(tk theme.Tokens, v infoView) {
	p := d.s.Plugins()
	version := v.version
	if version == "" {
		version = noValue
	}
	ui.Column().Style(s.MinWidth(0), s.Align(s.Start), s.Gap(infoUpdateGap)).Children(func() {
		ui.Row().Style(s.MinWidth(0), s.Wrap(true), s.Align(s.Center), s.Gap(infoNoteGap)).Children(func() {
			infoValue(tk, version, true).Style(s.FontFeatures("tnum"))
			if v.listed && v.source == sourceNpm {
				note := locales.PluginsDetailLatest()
				if v.update {
					note = locales.PluginsDetailNewer(v.latest)
				}
				ui.Text(note).Style(s.FontSize(metaSize), s.TextColor(tk.TextSecondary))
			}
		})
		if !v.listed || !v.update || !v.installable {
			return
		}
		pending := store.Get(d.s, func() bool {
			_, installing := model.PendingInstalls(p.Ops.Data)[v.entryPackage]
			return installing || p.Requested(v.entryPackage)
		})
		spec := v.entryPackage + specJoin + v.latest
		kit.Button(tk, locales.PluginsActionUpdate(v.latest), kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM, Loading: pending}).
			OnClick(func() {
				p.Install(spec, func(_ api.PluginOperation, err error) { d.toastError(err) })
			})
	})
}

func repositoryLink(tk theme.Tokens, repo string) {
	shown := repo
	for _, scheme := range linkSchemes {
		if rest, ok := strings.CutPrefix(repo, scheme); ok {
			shown = rest
			break
		}
	}
	if !ui.SafeToOpen(repo) {
		infoValue(tk, shown, false)
		return
	}
	externalLink(tk, repo, shown)
}

func externalLink(tk theme.Tokens, url, shown string) {
	c := ui.Current()
	ui.ButtonBase().Label(shown).Role(ui.RoleLink).Group().Style(
		s.AlignSelf(s.Start), s.MinWidth(0), s.Align(s.Center), s.Gap(linkGap), s.FontSize(textSize), s.TextColor(tk.AccentStrong),
	).OnClick(func() { c.OpenURL(url) }).Children(func() {
		ui.Text(shown).Style(s.MinWidth(0), s.GroupHover(s.Underline(true)))
		ui.Icon(icons.Get("external-link")).Style(s.Size(linkGlyph), s.NoShrink(true))
	})
}
