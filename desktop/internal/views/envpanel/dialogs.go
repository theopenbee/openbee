package envpanel

import (
	"errors"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/l10n"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	dialogGap   = 16
	valueGap    = 8
	footerGap   = 8
	footerBleed = 16
	valueRows   = 4
	stackBelow  = 640
	reservedKey = "env_reserved_key"
)

const (
	pendingNone = iota
	pendingClose
	pendingAnother
)

type valueState struct {
	text      *ui.Signal[string]
	shown     *ui.Signal[bool]
	multiline *ui.Signal[bool]
}

type addState struct {
	open     *ui.Signal[bool]
	key      *ui.Signal[string]
	keyErr   *ui.Signal[string]
	value    valueState
	formErr  *ui.Signal[error]
	added    *ui.Signal[string]
	pending  *ui.Signal[int]
	keyInput ui.Element
}

type editState struct {
	open   *ui.Signal[bool]
	target *ui.Signal[api.EnvConfig]
	value  valueState
	err    *ui.Signal[error]
	saving *ui.Signal[bool]
}

type deleteState struct {
	open     *ui.Signal[bool]
	target   *ui.Signal[api.EnvConfig]
	err      *ui.Signal[error]
	deleting *ui.Signal[bool]
}

func newValueState() valueState {
	return valueState{text: ui.NewSignal(""), shown: ui.NewSignal(false), multiline: ui.NewSignal(false)}
}

func (v valueState) reset() {
	v.text.Set("")
	v.shown.Set(false)
	v.multiline.Set(false)
}

func newAddState() *addState {
	return &addState{
		open: ui.NewSignal(false), key: ui.NewSignal(""), keyErr: ui.NewSignal(""), value: newValueState(),
		formErr: newError(), added: ui.NewSignal(""), pending: ui.NewSignal(pendingNone),
	}
}

func newEditState() *editState {
	return &editState{open: ui.NewSignal(false), target: ui.NewSignal(api.EnvConfig{}), value: newValueState(), err: newError(), saving: ui.NewSignal(false)}
}

func newDeleteState() *deleteState {
	return &deleteState{open: ui.NewSignal(false), target: ui.NewSignal(api.EnvConfig{}), err: newError(), deleting: ui.NewSignal(false)}
}

func (a *addState) show() {
	a.key.Set("")
	a.keyErr.Set("")
	a.value.reset()
	a.formErr.Set(nil)
	a.added.Set("")
	a.pending.Set(pendingNone)
	a.open.Set(true)
}

func (a *addState) clearFields() {
	a.key.Set("")
	a.keyErr.Set("")
	a.formErr.Set(nil)
	a.value.text.Set("")
}

func (a *addState) ready(existing []api.EnvConfig) bool {
	key := a.key.Get()
	return key != "" && a.value.text.Get() != "" && !model.EnvKeyExists(key, existing) && a.pending.Get() == pendingNone
}

func (e *editState) show(env api.EnvConfig) {
	e.target.Set(env)
	e.value.reset()
	e.err.Set(nil)
	e.saving.Set(false)
	e.open.Set(true)
}

func (d *deleteState) show(env api.EnvConfig) {
	d.target.Set(env)
	d.err.Set(nil)
	d.deleting.Set(false)
	d.open.Set(true)
}

func narrowWindow() func() bool {
	c := ui.Current()
	return func() bool { return c.Size().Get().Width < stackBelow }
}

func (p *Panel) addDialog(tk theme.Tokens, a *addState, existing func() []api.EnvConfig) {
	submit := func() { p.submitAdd(a, existing(), false) }
	another := func() { p.submitAdd(a, existing(), true) }
	ready := func() bool { return a.ready(existing()) }
	narrow := narrowWindow()
	kit.Dialog(tk, a.open, kit.DialogOpts{
		Title:       locales.EnvConfigAddTitle(),
		Description: locales.EnvConfigAddDescription(),
		Locked:      func() bool { return a.pending.Get() != pendingNone },
		Footer: func() {
			footer(narrow, true,
				func() ui.Element {
					return kit.Button(tk, locales.CommonCancel(), kit.ButtonOpts{Variant: kit.Ghost, Size: kit.SizeMD}).
						OnClick(func() { a.open.Set(false) })
				},
				func() ui.Element {
					return kit.Button(tk, locales.EnvConfigSaveAndAddAnother(), kit.ButtonOpts{
						Variant: kit.Secondary, Size: kit.SizeMD, Loading: func() bool { return a.pending.Get() == pendingAnother },
						Disabled: func() bool { return !ready() && a.pending.Get() != pendingAnother }}).OnClick(another)
				},
				func() ui.Element {
					return kit.Button(tk, locales.EnvConfigAdd(), kit.ButtonOpts{
						Size: kit.SizeMD, Loading: func() bool { return a.pending.Get() == pendingClose },
						Disabled: func() bool { return !ready() && a.pending.Get() != pendingClose }}).OnClick(submit)
				})
		},
	}, func() {
		ui.Column().Style(style.Gap(dialogGap)).Children(func() {
			ui.DynamicOn(a.added.Get, func(added string) {
				if added != "" {
					kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneSuccess, Title: locales.EnvConfigAdded(added), Body: locales.EnvConfigAddedDescription()})
				}
			})
			errorAlert(tk, locales.EnvConfigSaveError(), a.formErr)
			p.keyField(tk, a, existing, submit)
			valueField(tk, a.value, locales.EnvConfigValue(), false, submit, func() { a.formErr.Set(nil) })
		})
	})
}

func (p *Panel) keyField(tk theme.Tokens, a *addState, existing func() []api.EnvConfig, submit func()) {
	problem := func() string {
		if key := a.key.Get(); model.EnvKeyExists(key, existing()) {
			return locales.EnvConfigKeyExists(key)
		}
		return a.keyErr.Get()
	}
	help := func() string {
		if problem() != "" {
			return ""
		}
		return locales.EnvConfigKeyHint()
	}
	kit.Field(tk, locales.EnvConfigKey(), help, problem, func() {
		in := kit.TextInput(tk, a.key, locales.EnvConfigKey(), locales.EnvConfigKeyPlaceholder()).OnSubmit(submit)
		in.OnChange(func() {
			normalizeKey(in, a.key)
			a.keyErr.Set("")
			a.formErr.Set(nil)
		})
		a.keyInput = in.AutoFocus()
	})
}

func normalizeKey(in *ui.TextInputElement, key *ui.Signal[string]) {
	typed := key.Peek()
	normalized := model.NormalizeEnvKey(typed)
	if normalized == typed {
		return
	}
	_, caret := in.TextSelection()
	runes := []rune(typed)
	head := model.NormalizeEnvKey(string(runes[:min(caret, len(runes))]))
	key.Set(normalized)
	at := utf8.RuneCountInString(head)
	in.SetTextSelection(at, at)
}

func (p *Panel) submitAdd(a *addState, existing []api.EnvConfig, another bool) {
	if !a.ready(existing) {
		return
	}
	key := a.key.Peek()
	a.keyErr.Set("")
	a.formErr.Set(nil)
	if another {
		a.pending.Set(pendingAnother)
	} else {
		a.pending.Set(pendingClose)
	}
	req := api.CreateEnvRequest{Scope: p.scope, ScopeID: p.scopeID, Key: key, Value: a.value.text.Peek()}
	p.s.CreateEnv(req, func(err error) {
		a.pending.Set(pendingNone)
		var apiErr *api.Error
		switch {
		case err == nil && another:
			a.clearFields()
			a.added.Set(key)
			if a.keyInput.Valid() {
				a.keyInput.Focus()
			}
		case err == nil || failure(err) == nil:
			a.open.Set(false)
		case errors.As(err, &apiErr) && apiErr.Code == reservedKey:
			a.keyErr.Set(l10n.ErrorText(err))
		default:
			a.formErr.Set(err)
		}
	})
}

func (p *Panel) editDialog(tk theme.Tokens, e *editState) {
	save := func() { p.saveEdit(e) }
	narrow := narrowWindow()
	ui.DynamicOn(func() string { return e.target.Get().Key }, func(key string) {
		kit.Dialog(tk, e.open, kit.DialogOpts{
			Title:       locales.EnvConfigEditTitle(key),
			Description: locales.EnvConfigEditDescription(),
			Locked:      e.saving.Get,
			Footer: func() {
				footer(narrow, false,
					func() ui.Element {
						return kit.Button(tk, locales.CommonCancel(), kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeMD, Disabled: e.saving.Get}).
							OnClick(func() { e.open.Set(false) })
					},
					func() ui.Element {
						return kit.Button(tk, locales.EnvConfigSaveValue(), kit.ButtonOpts{
							Size: kit.SizeMD, Loading: e.saving.Get, Disabled: func() bool { return e.value.text.Get() == "" && !e.saving.Get() }}).OnClick(save)
					})
			},
		}, func() {
			ui.Column().Style(style.Gap(dialogGap)).Children(func() {
				errorAlert(tk, locales.EnvConfigSaveError(), e.err)
				valueField(tk, e.value, locales.EnvConfigNewValue(), true, save, func() { e.err.Set(nil) })
			})
		})
	})
}

func (p *Panel) saveEdit(e *editState) {
	value := e.value.text.Peek()
	if e.saving.Peek() || value == "" {
		return
	}
	e.saving.Set(true)
	e.err.Set(nil)
	p.s.UpdateEnv(p.scope, p.scopeID, e.target.Peek().ID, value, func(err error) {
		e.saving.Set(false)
		if err = failure(err); err != nil {
			e.err.Set(err)
			return
		}
		e.open.Set(false)
	})
}

func (p *Panel) deleteDialog(tk theme.Tokens, d *deleteState) {
	narrow := narrowWindow()
	ui.DynamicOn(func() string { return d.target.Get().Key }, func(key string) {
		kit.Dialog(tk, d.open, kit.DialogOpts{
			Title:       locales.EnvConfigDeleteTitle(key),
			Description: locales.EnvConfigDeleteConfirm(),
			Locked:      d.deleting.Get,
			Footer: func() {
				ui.Column().Style(style.Grow(1), style.Gap(dialogGap)).Children(func() {
					errorAlert(tk, locales.EnvConfigDeleteError(), d.err)
					footer(narrow, false,
						func() ui.Element {
							return kit.Button(tk, locales.CommonCancel(), kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeMD, Disabled: d.deleting.Get}).
								OnClick(func() { d.open.Set(false) })
						},
						func() ui.Element {
							return kit.Button(tk, locales.EnvConfigDeleteAction(), kit.ButtonOpts{Variant: kit.Danger, Size: kit.SizeMD, Loading: d.deleting.Get}).
								OnClick(func() { p.confirmDelete(d) })
						})
				})
			},
		}, nil)
	})
}

func (p *Panel) confirmDelete(d *deleteState) {
	if d.deleting.Peek() {
		return
	}
	d.deleting.Set(true)
	d.err.Set(nil)
	p.s.DeleteEnv(p.scope, p.scopeID, d.target.Peek().ID, func(err error) {
		d.deleting.Set(false)
		if err = failure(err); err != nil {
			d.err.Set(err)
			return
		}
		d.open.Set(false)
	})
}

func footer(narrow func() bool, spreadFirst bool, buttons ...func() ui.Element) {
	ui.Show(narrow, func() {
		ui.Column().Style(style.Grow(1), style.Align(style.Stretch), style.Gap(footerGap)).Children(func() {
			for i := len(buttons) - 1; i >= 0; i-- {
				buttons[i]().Style(style.AlignSelf(style.Stretch))
			}
		})
	}, func() {
		ui.Row().Style(style.Grow(1), style.Justify(style.End), style.Gap(footerGap)).Children(func() {
			for i, build := range buttons {
				button := build()
				if i == 0 && spreadFirst {
					button.Style(style.MarginStart(-footerBleed), style.MarginEnd(style.AutoMargin))
				}
			}
		})
	})
}

func valueField(tk theme.Tokens, v valueState, label string, autoFocus bool, submit, changed func()) {
	note := func() string { return valueNote(v.text.Get()) }
	ui.Column().Style(style.Gap(valueGap)).Children(func() {
		ui.Show(v.multiline, func() {
			kit.Field(tk, label, note, "", func() {
				in := kit.TextArea(tk, v.text, label, locales.EnvConfigValuePlaceholder(), valueRows, valueRows).OnChange(changed)
				if autoFocus {
					in.AutoFocus()
				}
			})
		}, func() {
			kit.Field(tk, label, note, "", func() {
				in := kit.PasswordInputNamed(tk, v.text, v.shown, label, "", locales.EnvConfigShowValue(), locales.EnvConfigHideValue()).
					OnSubmit(submit).OnChange(changed)
				if autoFocus {
					in.AutoFocus()
				}
			})
		})
		kit.SwitchRow(tk, v.multiline, locales.EnvConfigMultiline(), "", nil)
	})
}

func valueNote(value string) string {
	switch {
	case value == "":
		return ""
	case model.HasEdgeSpace(value):
		return locales.EnvConfigValueLengthSpace(utf16Length(value))
	}
	return locales.EnvConfigValueLength(utf16Length(value))
}

func utf16Length(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}
