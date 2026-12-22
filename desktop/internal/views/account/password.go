package account

import (
	"context"
	"errors"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/l10n"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	minPasswordLength = 6
	formGap           = 16
	errorWrongCurrent = "old_password_incorrect"
)

const (
	fieldCurrent = iota
	fieldNext
	fieldConfirm
	fieldCount
)

type passwordForm struct {
	open       *ui.Signal[bool]
	attempt    int
	current    *ui.Signal[string]
	next       *ui.Signal[string]
	confirm    *ui.Signal[string]
	reveal     [fieldCount]*ui.Signal[bool]
	currentErr *ui.Signal[string]
	nextErr    *ui.Signal[string]
	confirmErr *ui.Signal[string]
	failure    *ui.Signal[error]
	loading    *ui.Signal[bool]
	done       *ui.Signal[bool]
	inputs     [fieldCount]*ui.TextInputElement
}

func newPasswordForm() *passwordForm {
	p := &passwordForm{
		open:       ui.NewSignal(false),
		current:    ui.NewSignal(""),
		next:       ui.NewSignal(""),
		confirm:    ui.NewSignal(""),
		currentErr: ui.NewSignal(""),
		nextErr:    ui.NewSignal(""),
		confirmErr: ui.NewSignal(""),
		failure:    ui.NewSignalFunc[error](nil, nil),
		loading:    ui.NewSignal(false),
		done:       ui.NewSignal(false),
	}
	for i := range p.reveal {
		p.reveal[i] = ui.NewSignal(false)
	}
	return p
}

func (p *passwordForm) clear() {
	p.done.Set(false)
	p.loading.Set(false)
	p.failure.Set(nil)
	p.current.Set("")
	p.next.Set("")
	p.confirm.Set("")
	p.currentErr.Set("")
	p.nextErr.Set("")
	p.confirmErr.Set("")
	for _, r := range p.reveal {
		r.Set(false)
	}
}

func (p *passwordForm) show() {
	p.clear()
	p.open.Set(true)
}

func (p *passwordForm) reset() {
	p.attempt++
	p.clear()
	p.open.Set(false)
}

func (p *passwordForm) focus(field int) {
	if in := p.inputs[field]; in != nil && in.Valid() {
		in.Focus()
	}
}

func (a *Account) Dialogs() {
	tk := theme.Adaptive()
	p := a.password
	ui.Watch(p.open.Get, func(on, was bool) {
		if on || !was || p.loading.Peek() {
			return
		}
		finished := p.done.Peek()
		p.reset()
		if finished {
			a.s.Logout()
		}
	})
	kit.Dialog(tk, p.open, kit.DialogOpts{
		Title:       locales.AccountChangePassword(),
		Description: locales.AccountChangePasswordDescription(),
		Locked:      p.loading.Get,
		Footer:      func() { a.footer(tk) },
	}, func() { a.body(tk) })
}

func (a *Account) footer(tk theme.Tokens) {
	p := a.password
	ui.Show(p.done, func() {
		kit.Button(tk, locales.AccountSignInAgain(), kit.ButtonOpts{Size: kit.SizeMD}).AutoFocus().
			OnClick(func() { p.open.Set(false) })
	}, func() {
		kit.Button(tk, locales.CommonCancel(), kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeMD, Disabled: p.loading.Get}).
			OnClick(func() { p.open.Set(false) })
		kit.Button(tk, locales.AccountChangePassword(), kit.ButtonOpts{Size: kit.SizeMD, Loading: p.loading.Get}).
			OnClick(a.submit)
	})
}

func (a *Account) body(tk theme.Tokens) {
	p := a.password
	ui.Show(p.done, func() {
		kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneSuccess, Title: locales.AccountPasswordChanged(), Body: locales.AccountPasswordChangedRelogin()})
	}, func() {
		ui.Column().Style(style.Gap(formGap)).Disabled(p.loading).Children(func() {
			ui.DynamicOn(p.failure.Get, func(err error) {
				if err != nil {
					kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: locales.AccountErrorTitle(), Body: l10n.ErrorText(err)})
				}
			})
			kit.Field(tk, locales.AccountCurrentPassword(), "", p.currentErr, func() {
				in := kit.PasswordInput(tk, p.current, p.reveal[fieldCurrent], locales.AccountCurrentPassword(), "").
					OnSubmit(a.submit).OnChange(func() { p.currentErr.Set("") })
				in.AutoFocus()
				p.inputs[fieldCurrent] = in
			})
			hint := func() string {
				if p.nextErr.Get() != "" {
					return ""
				}
				return locales.AccountNewPasswordHint()
			}
			kit.Field(tk, locales.AccountNewPassword(), hint, p.nextErr, func() {
				p.inputs[fieldNext] = kit.PasswordInput(tk, p.next, p.reveal[fieldNext], locales.AccountNewPassword(), "").
					OnSubmit(a.submit).OnChange(func() { p.nextErr.Set("") })
			})
			kit.Field(tk, locales.AccountConfirmPassword(), "", p.confirmErr, func() {
				p.inputs[fieldConfirm] = kit.PasswordInput(tk, p.confirm, p.reveal[fieldConfirm], locales.AccountConfirmPassword(), "").
					OnSubmit(a.submit).OnChange(func() { p.confirmErr.Set("") })
			})
		})
	})
}

func (a *Account) submit() {
	p := a.password
	if p.loading.Peek() || p.done.Peek() || !p.open.Peek() {
		return
	}
	current, next := p.current.Peek(), p.next.Peek()
	currentErr, nextErr, confirmErr := validate(current, next, p.confirm.Peek())
	p.currentErr.Set(currentErr)
	p.nextErr.Set(nextErr)
	p.confirmErr.Set(confirmErr)
	p.failure.Set(nil)
	switch {
	case currentErr != "":
		p.focus(fieldCurrent)
		return
	case nextErr != "":
		p.focus(fieldNext)
		return
	case confirmErr != "":
		p.focus(fieldConfirm)
		return
	}
	p.loading.Set(true)
	attempt := p.attempt
	a.s.ChangePassword(current, next, func(err error) {
		if p.attempt != attempt {
			return
		}
		p.loading.Set(false)
		a.changed(err)
	})
}

func (a *Account) changed(err error) {
	p := a.password
	var apiErr *api.Error
	switch {
	case err == nil:
		p.done.Set(true)
	case errors.Is(err, context.Canceled):
	case errors.As(err, &apiErr) && apiErr.Code == errorWrongCurrent:
		p.currentErr.Set(l10n.ErrorText(err))
		ui.Flush()
		p.focus(fieldCurrent)
		if in := p.inputs[fieldCurrent]; in != nil && in.Valid() {
			in.SetTextSelection(0, utf8.RuneCountInString(p.current.Peek()))
		}
	default:
		p.failure.Set(err)
	}
}

func validate(current, next, confirm string) (currentErr, nextErr, confirmErr string) {
	if current == "" {
		currentErr = locales.AccountCurrentRequired()
	}
	switch {
	case utf8.RuneCountInString(next) < minPasswordLength:
		nextErr = locales.AccountErrorTooShort()
	case next == current:
		nextErr = locales.AccountErrorSameAsOld()
	}
	if nextErr == "" && confirm != next {
		confirmErr = locales.AccountErrorMismatch()
	}
	return
}
