package settings

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/l10n"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
	"github.com/theopenbee/openbee/desktop/locales"
)

const dialogFooterGap = 16

type uninstallTarget struct {
	id, name, kind string
	leave          bool
}

type uninstallState struct {
	open    *ui.Signal[bool]
	target  *ui.Signal[uninstallTarget]
	err     *ui.Signal[string]
	pending *ui.Signal[bool]
}

func newUninstallState() *uninstallState {
	return &uninstallState{open: ui.NewSignal(false), target: ui.NewSignal(uninstallTarget{}), err: ui.NewSignal(""), pending: ui.NewSignal(false)}
}

func (u *uninstallState) show(id, name, kind string) {
	u.present(uninstallTarget{id: id, name: name, kind: model.PluginType(kind)})
}

func (u *uninstallState) showLeaving(id, name, kind string) {
	u.present(uninstallTarget{id: id, name: name, kind: model.PluginType(kind), leave: true})
}

func (u *uninstallState) present(t uninstallTarget) {
	u.target.Set(t)
	u.err.Set("")
	u.pending.Set(false)
	u.open.Set(true)
}

func (d *Page) uninstallDialog(tk theme.Tokens, u *uninstallState) {
	confirm := func() {
		if u.pending.Peek() {
			return
		}
		u.pending.Set(true)
		u.err.Set("")
		id := u.target.Peek().id
		d.s.Plugins().Uninstall(id, func(_ api.PluginOperation, err error) {
			u.pending.Set(false)
			if err != nil {
				if err = failure(err); err != nil {
					u.err.Set(l10n.ErrorText(err))
				}
				return
			}
			t := u.target.Peek()
			if t.id != id {
				return
			}
			u.open.Set(false)
			if t.leave && d.shown && d.pluginID == id {
				d.pluginsTab.Set(tabInstalled)
				d.router.Replace(route.Settings(SectionPlugins, ""))
			}
		})
	}
	ui.DynamicOn(u.target.Get, func(t uninstallTarget) {
		description := locales.PluginsUninstallDialogDescription()
		switch t.kind {
		case model.PluginEngine:
			description = locales.PluginsUninstallDialogDescriptionEngine()
		case model.PluginAvatar:
			description = locales.PluginsUninstallDialogDescriptionAvatar()
		}
		kit.Dialog(tk, u.open, kit.DialogOpts{
			Title:       locales.PluginsUninstallDialogTitle(t.name),
			Description: description,
			Footer: func() {
				kit.Button(tk, locales.CommonCancel, kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeMD}).
					OnClick(func() { u.open.Set(false) })
				kit.Button(tk, locales.PluginsUninstallDialogConfirm, kit.ButtonOpts{Variant: kit.Danger, Size: kit.SizeMD, Loading: u.pending.Get}).
					OnClick(confirm)
			},
		}, func() {
			ui.DynamicOn(u.err.Get, func(text string) {
				if text == "" {
					ui.Box().Style(s.MarginTop(-dialogFooterGap))
					return
				}
				kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: locales.PluginsUninstallDialogError(), Body: text})
			})
		})
	})
}
