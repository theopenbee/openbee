package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	serverRowGap = 4
	serverSize   = 12
)

type loginForm struct {
	username, password *ui.Signal[string]
	shown              *ui.Signal[bool]
	usernameMissing    *ui.Signal[bool]
	passwordMissing    *ui.Signal[bool]
	failure            *ui.Signal[error]
	loading            *ui.Signal[bool]
	user, pass         *ui.TextInputElement
}

func (a *Screens) Login(tk theme.Tokens, _ ui.Element) {
	remembered := a.s.Prefs.Username
	f := &loginForm{
		username: ui.NewSignal(remembered), password: ui.NewSignal(""), shown: ui.NewSignal(false),
		usernameMissing: ui.NewSignal(false), passwordMissing: ui.NewSignal(false),
		failure: ui.NewSignalFunc[error](nil, nil), loading: ui.NewSignal(false),
	}
	submit := func() { a.login(f) }
	a.layout(tk, columnWidth, locales.LoginTitle(), locales.LoginDescription(), func() {
		ui.Column().Style(style.Gap(formGap)).Children(func() {
			ui.DynamicOn(f.failure.Get, func(err error) {
				if err != nil {
					kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: locales.LoginErrorTitle(), Body: loginError(err)})
				}
			})
			kit.Field(tk, locales.LoginUsername(), "", missing(f.usernameMissing, locales.LoginUsernameRequired), func() {
				f.user = kit.TextInput(tk, f.username, locales.LoginUsername(), "").OnSubmit(submit).
					OnChange(func() { f.usernameMissing.Set(false) })
				if remembered == "" {
					f.user.AutoFocus()
				}
			})
			kit.Field(tk, locales.LoginPassword(), "", missing(f.passwordMissing, locales.LoginPasswordRequired), func() {
				f.pass = kit.PasswordInput(tk, f.password, f.shown, locales.LoginPassword(), "").OnSubmit(submit).
					OnChange(func() { f.passwordMissing.Set(false) })
				if remembered != "" {
					f.pass.AutoFocus()
				}
			})
			kit.Button(tk, locales.LoginSubmit(), kit.ButtonOpts{Loading: f.loading.Get}).
				Style(style.AlignSelf(style.Stretch), style.Margin(submitGap, 0, 0, 0)).OnClick(submit)
			a.serverRow(tk)
		})
	})
}

func (a *Screens) login(f *loginForm) {
	if f.loading.Peek() {
		return
	}
	username, password := f.username.Peek(), f.password.Peek()
	usernameMissing, passwordMissing := strings.TrimSpace(username) == "", password == ""
	f.usernameMissing.Set(usernameMissing)
	f.passwordMissing.Set(passwordMissing)
	switch {
	case usernameMissing:
		focus(f.user)
		return
	case passwordMissing:
		focus(f.pass)
		return
	}
	f.failure.Set(nil)
	f.loading.Set(true)
	a.s.Login(username, password, func(err error) {
		f.loading.Set(false)
		if err == nil || errors.Is(err, context.Canceled) {
			return
		}
		f.failure.Set(err)
		if api.IsStatus(err, http.StatusUnauthorized) {
			focus(f.pass)
			if f.pass != nil && f.pass.Valid() {
				f.pass.SetTextSelection(0, utf8.RuneCountInString(f.password.Peek()))
			}
		}
	})
}

func (a *Screens) serverRow(tk theme.Tokens) {
	server := store.Get(a.s, func() string { return locales.LoginServer(a.s.Server) })
	ui.Row().Style(style.Justify(style.Center), style.Align(style.Center), style.Gap(serverRowGap), style.Wrap(true)).Children(func() {
		ui.Text(server).Style(style.FontSize(serverSize), style.TextColor(tk.TextSecondary), style.MinWidth(0))
		kit.Button(tk, locales.LoginChangeServer(), kit.ButtonOpts{Variant: kit.Ghost, Size: kit.SizeSM}).
			OnClick(a.s.ChangeServer)
	})
}

func loginError(err error) string {
	switch {
	case api.IsStatus(err, http.StatusUnauthorized):
		return locales.LoginError401()
	case api.IsStatus(err, http.StatusTooManyRequests):
		return locales.LoginError429()
	}
	return locales.LoginErrorGeneric()
}

func missing(on *ui.Signal[bool], text func() string) func() string {
	return func() string {
		if on.Get() {
			return text()
		}
		return ""
	}
}

func focus(in *ui.TextInputElement) {
	if in != nil && in.Valid() {
		in.Focus()
	}
}
