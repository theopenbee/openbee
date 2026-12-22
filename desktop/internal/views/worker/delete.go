package worker

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
	"github.com/theopenbee/openbee/desktop/locales"
)

const deleteGap = 16

type deleteTarget struct {
	id, name, workDir string
}

type deleteState struct {
	open     *ui.Signal[bool]
	target   *ui.Signal[deleteTarget]
	typed    *ui.Signal[string]
	workDir  *ui.Signal[bool]
	err      *ui.Signal[error]
	deleting *ui.Signal[bool]
}

func newDeleteState() *deleteState {
	return &deleteState{
		open:     ui.NewSignal(false),
		target:   ui.NewSignal(deleteTarget{}),
		typed:    ui.NewSignal(""),
		workDir:  ui.NewSignal(false),
		err:      newError(),
		deleting: ui.NewSignal(false),
	}
}

func (d *deleteState) show(w api.Worker) {
	d.target.Set(deleteTarget{id: w.ID, name: w.Name, workDir: w.WorkDir})
	d.typed.Set("")
	d.workDir.Set(false)
	d.err.Set(nil)
	d.deleting.Set(false)
	d.open.Set(true)
}

func (d *deleteState) confirmed() bool {
	return d.typed.Get() == d.target.Get().name
}

func (p *Panel) deleteDialog(tk theme.Tokens, d *deleteState) {
	ui.DynamicOn(func() string { return d.target.Get().name }, func(name string) {
		p.deleteDialogFor(tk, d, name)
	})
}

func (p *Panel) deleteDialogFor(tk theme.Tokens, d *deleteState, name string) {
	confirm := func() { p.confirmDelete(d) }
	kit.Dialog(tk, d.open, kit.DialogOpts{
		Title:       locales.WorkersDeleteDialogTitle(name),
		Description: locales.WorkersDeleteDialogDescription(),
		Locked:      d.deleting.Get,
		Footer: func() {
			kit.Button(tk, locales.CommonCancel(), kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeMD, Disabled: d.deleting.Get}).
				OnClick(func() { d.open.Set(false) })
			kit.Button(tk, locales.WorkersDeleteDialogConfirm(), kit.ButtonOpts{
				Variant: kit.Danger, Size: kit.SizeMD, Loading: d.deleting.Get, Disabled: kit.Not(d.confirmed)}).OnClick(confirm)
		},
	}, func() {
		ui.Column().Style(style.Gap(deleteGap)).Children(func() {
			kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneWarning, Title: locales.WorkersDeleteDialogChatWarning()})
			ui.Column().Style(style.Gap(deleteGap)).Disabled(d.deleting).Children(func() {
				label := locales.WorkersDeleteDialogConfirmNameLabel(name)
				kit.Field(tk, label, "", "", func() {
					kit.TextInput(tk, d.typed, label, locales.WorkersDeleteDialogConfirmNamePlaceholder()).
						OnSubmit(confirm).AutoFocus()
				})
				hint := ""
				if workDir := d.target.Peek().workDir; workDir != "" {
					hint = locales.WorkersDeleteDialogDeleteWorkDirHint(workDir)
				}
				kit.CheckboxRow(tk, d.workDir, locales.WorkersDeleteDialogDeleteWorkDir(), hint)
			})
			errorAlert(tk, locales.WorkersDeleteDialogError(), d.err)
		})
	})
}

func (p *Panel) confirmDelete(d *deleteState) {
	if d.deleting.Peek() || !ui.Untrack(d.confirmed) {
		return
	}
	target := d.target.Peek()
	d.deleting.Set(true)
	d.err.Set(nil)
	p.s.DeleteWorker(target.id, d.workDir.Peek(), func(err error) {
		d.deleting.Set(false)
		if err != nil {
			d.err.Set(failure(err))
			return
		}
		d.open.Set(false)
		p.nav.Replace(route.Chat(api.BeeConversation))
	})
}
