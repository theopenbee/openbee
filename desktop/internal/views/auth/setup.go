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
	"github.com/theopenbee/openbee/desktop/internal/l10n"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
	"github.com/theopenbee/openbee/desktop/locales"
)

const minPasswordLength = 6

type setupForm struct {
	username, displayName, password *ui.Signal[string]
	shown                           *ui.Signal[bool]
	usernameMissing                 *ui.Signal[bool]
	passwordShort                   *ui.Signal[bool]
	failure                         *ui.Signal[error]
	loading                         *ui.Signal[bool]
	user, pass                      *ui.TextInputElement
}

func (a *Screens) Setup(tk theme.Tokens, _ ui.Element) {
	f := &setupForm{
		username: ui.NewSignal(""), displayName: ui.NewSignal(""), password: ui.NewSignal(""), shown: ui.NewSignal(false),
		usernameMissing: ui.NewSignal(false), passwordShort: ui.NewSignal(false),
		failure: ui.NewSignalFunc[error](nil, nil), loading: ui.NewSignal(false),
	}
	submit := func() { a.setup(f) }
	hint := func() string {
		if f.passwordShort.Get() {
			return ""
		}
		return locales.SetupPasswordHint()
	}
	a.layout(tk, columnWidth, locales.SetupTitle(), locales.SetupDescription(), func() {
		ui.Column().Style(style.Gap(formGap)).Children(func() {
			ui.DynamicOn(f.failure.Get, func(err error) {
				if err != nil {
					a.setupAlert(tk, err)
				}
			})
			kit.Field(tk, locales.SetupUsername(), "", missing(f.usernameMissing, locales.SetupUsernameRequired), func() {
				f.user = kit.TextInput(tk, f.username, locales.SetupUsername(), locales.SetupUsernamePlaceholder()).OnSubmit(submit).
					OnChange(func() { f.usernameMissing.Set(false) })
				f.user.AutoFocus()
			})
			kit.Field(tk, locales.SetupDisplayName(), locales.SetupDisplayNameOptional(), "", func() {
				kit.TextInput(tk, f.displayName, locales.SetupDisplayName(), locales.SetupDisplayNamePlaceholder()).
					OnSubmit(submit)
			})
			kit.Field(tk, locales.SetupPassword(), hint, missing(f.passwordShort, locales.SetupErrorPasswordLength), func() {
				f.pass = kit.PasswordInput(tk, f.password, f.shown, locales.SetupPassword(), "").OnSubmit(submit).
					OnChange(func() { f.passwordShort.Set(false) })
			})
			kit.Button(tk, locales.SetupSubmit(), kit.ButtonOpts{Loading: f.loading.Get}).
				Style(style.AlignSelf(style.Stretch), style.Margin(submitGap, 0, 0, 0)).OnClick(submit)
			a.serverRow(tk)
		})
	})
}

func (a *Screens) setupAlert(tk theme.Tokens, err error) {
	o := kit.AlertOpts{Tone: kit.ToneDanger, Title: locales.SetupErrorTitle(), Body: setupError(err)}
	if api.IsStatus(err, http.StatusConflict) {
		o.ActionLabel = locales.SetupGoToLogin()
		o.OnAction = func() { a.nav.Replace(route.LoginPath) }
	}
	kit.Alert(tk, o)
}

func (a *Screens) setup(f *setupForm) {
	if f.loading.Peek() {
		return
	}
	username, password := strings.TrimSpace(f.username.Peek()), f.password.Peek()
	usernameMissing, passwordShort := username == "", utf8.RuneCountInString(password) < minPasswordLength
	f.usernameMissing.Set(usernameMissing)
	f.passwordShort.Set(passwordShort)
	switch {
	case usernameMissing:
		focus(f.user)
		return
	case passwordShort:
		focus(f.pass)
		return
	}
	f.failure.Set(nil)
	f.loading.Set(true)
	req := api.SetupRequest{Username: username, Password: password, DisplayName: strings.TrimSpace(f.displayName.Peek())}
	a.s.Setup(req, func(err error) {
		f.loading.Set(false)
		if err != nil && !errors.Is(err, context.Canceled) {
			f.failure.Set(err)
		}
	})
}

func setupError(err error) string {
	var apiErr *api.Error
	switch {
	case api.IsStatus(err, http.StatusConflict):
		return locales.SetupErrorConflict()
	case errors.As(err, &apiErr):
		if text := l10n.ErrorText(err); text != "" {
			return text
		}
	}
	return locales.SetupErrorGeneric()
}
