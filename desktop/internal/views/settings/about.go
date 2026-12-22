package settings

import (
	"time"

	s "github.com/egoist/mygo/style"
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
	ReleasesURL       = "https://github.com/theopenbee/openbee/releases"
	LatestReleaseURL  = ReleasesURL + "/latest"
	UpgradeCommand    = "openbee upgrade"
	commandPadStart   = 16
	commandPadEnd     = 4
	commandPadY       = 4
	commandGap        = 8
	versionSkeletonW  = 64
	versionSkeletonH  = 20
	relativeMinutes   = "minutes"
	relativeHours     = "hours"
	relativeDays      = "days"
	switchRowMinH     = 64
	inlineTextGap     = 2
	aboutSwitchBorder = 1
	lastCheckedTick   = time.Minute
)

func (d *Page) about(tk theme.Tokens) {
	r := d.s.ServerVersion
	d.ensure(r.Ensure)
	ui.Column().Style(s.MinWidth(0), s.Gap(formGap)).Children(func() {
		d.desktopGroup(tk)
		d.serverGroup(tk, r)
	})
}

func (d *Page) desktopGroup(tk theme.Tokens) {
	c := ui.Current()
	ui.Column().Style(s.MinWidth(0), s.Gap(groupGap)).Children(func() {
		heading(locales.AboutDesktopTitle)
		card(tk, func() {
			d.inlineRow(tk, true, locales.AboutVersion(), locales.AboutDesktopDescription, func() {
				infoValue(tk, d.s.AppVersion(), true)
			})
			if u := d.s.Updater(); u != nil {
				d.updaterRows(tk, u)
			} else {
				d.inlineRow(tk, false, locales.AboutUpdates(), locales.AboutManualUpdates, func() {
					kit.Button(tk, locales.AboutDownloadLatest, kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM, Icon: "download"}).
						OnClick(func() { c.OpenURL(LatestReleaseURL) })
				})
			}
			d.inlineRow(tk, false, locales.AboutReleasesTitle(), locales.AboutReleasesDescription, func() {
				externalLink(tk, ReleasesURL, locales.AboutReleasesLink())
			})
		})
	})
}

func (d *Page) updaterRows(tk theme.Tokens, u store.Updater) {
	c := ui.Current()
	tick := kit.Clock(func(time.Time) time.Duration { return lastCheckedTick })
	checked := func() string {
		tick.Get()
		d.s.Track()
		return lastChecked(u.LastCheck(), c.Now())
	}
	d.inlineRow(tk, false, locales.AboutUpdates(), checked, func() {
		kit.Button(tk, locales.AboutCheckUpdates, kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM, Icon: "refresh-cw"}).
			OnClick(u.Check)
	})
	auto := ui.NewSignal(u.AutomaticChecks())
	d.switchRow(tk, auto, locales.AboutAutoCheck(), locales.AboutAutoCheckDescription(), nil).
		OnChange(func() { u.SetAutomaticChecks(auto.Peek()) })
	install := ui.NewSignal(u.AutomaticDownloads())
	d.switchRow(tk, install, locales.AboutAutoInstall(), locales.AboutAutoInstallDescription(), kit.Not(auto.Get)).
		OnChange(func() { u.SetAutomaticDownloads(install.Peek()) })
}

func (d *Page) rowEdges() s.Edges {
	return s.Pad(rowPadY, d.rowPadX())
}

func (d *Page) inlineRow(tk theme.Tokens, first bool, title string, description func() string, control func()) {
	row := ui.Row().Style(s.MinWidth(0), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(rowGapWide), s.Padding(d.rowEdges))
	if !first {
		row.Style(s.BorderWidth(cardBorder, 0, 0, 0), s.BorderColor(tk.BorderSubtle))
	}
	row.Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(inlineTextGap)).Children(func() {
			ui.Text(title).Style(s.FontSize(rowTitleSize), s.FontWeight(s.Weight(mediumWeight))).Role(ui.RoleHeading).Level(3)
			ui.Text(description).Style(s.TextColor(tk.TextSecondary))
		})
		ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(control)
	})
}

func (d *Page) switchRow(tk theme.Tokens, on *ui.Signal[bool], title, description string, disabled func() bool) ui.Element {
	return kit.SwitchRow(tk, on, title, description, disabled).Style(s.MinHeight(switchRowMinH), s.Padding(d.rowEdges),
		s.BorderWidth(aboutSwitchBorder, 0, 0, 0), s.BorderColor(tk.BorderSubtle))
}

type serverView struct {
	failed  bool
	err     string
	loaded  bool
	bundled bool
	version string
}

func (d *Page) serverGroup(tk theme.Tokens, r *store.Resource[api.ServerVersion]) {
	view := store.Get(d.s, func() serverView {
		if r.Err != nil {
			return serverView{failed: true, err: l10n.ErrorText(r.Err)}
		}
		return serverView{loaded: r.Loaded, bundled: r.Data.Bundled, version: r.Data.Version}
	})
	ui.Column().Style(s.MinWidth(0), s.Gap(groupGap)).Children(func() {
		heading(locales.AboutServerTitle)
		ui.DynamicOn(view, func(v serverView) {
			if v.failed {
				kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: locales.AboutLoadError(), Body: v.err,
					ActionLabel: locales.CommonRetry(), ActionLoading: loading(d.s, r), OnAction: r.Invalidate})
				return
			}
			card(tk, func() {
				description := locales.AboutServerDescription
				if v.bundled {
					description = locales.AboutServerBundledDescription
				}
				d.inlineRow(tk, true, locales.AboutVersion(), description, func() {
					switch {
					case !v.loaded:
						kit.SkeletonBar(tk, versionSkeletonW, versionSkeletonH)
					case v.version == "":
						infoValue(tk, locales.AboutVersionUnknown(), false)
					default:
						infoValue(tk, v.version, true)
					}
				})
				if v.loaded && !v.bundled {
					d.inlineRow(tk, false, locales.AboutServerUpgrade(), locales.AboutServerUpgradeDescription, func() {
						upgradeCommand(tk)
					})
				}
			})
		})
	})
}

func upgradeCommand(tk theme.Tokens) {
	ui.Row().Style(
		s.MinWidth(0), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(commandGap),
		s.Padding(commandPadY, commandPadEnd, commandPadY, commandPadStart), s.Radius(theme.RadiusControl),
		s.BorderWidth(cardBorder), s.BorderColor(tk.Border), s.Background(tk.SurfaceMuted),
	).Children(func() {
		ui.Text(UpgradeCommand).Style(s.Font(theme.FontMono), s.FontSize(textSize), s.TextColor(tk.Foreground), s.SingleLine(true), s.MinWidth(0)).Selectable()
		kit.CopyIconButton(tk, UpgradeCommand, locales.AboutServerCopyCommand())
	})
}

func lastChecked(at, now time.Time) string {
	if at.IsZero() {
		return locales.AboutNeverChecked()
	}
	r := model.RelativeTime(at.UnixMilli(), now)
	switch r.Unit {
	case relativeMinutes:
		return locales.AboutLastChecked(locales.TimeMinutesAgo(r.N))
	case relativeHours:
		return locales.AboutLastChecked(locales.TimeHoursAgo(r.N))
	case relativeDays:
		return locales.AboutLastChecked(locales.TimeDaysAgo(r.N))
	}
	return locales.AboutLastChecked(locales.TimeJustNow())
}
