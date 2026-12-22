package auth

import (
	"cmp"
	"context"
	"errors"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const defaultServer = "http://localhost:19876"

type connectForm struct {
	address *ui.Signal[string]
	tried   *ui.Signal[string]
	err     *ui.Signal[error]
	loading *ui.Signal[bool]
}

func (a *Screens) Connect(tk theme.Tokens, _ ui.Element) {
	previous := a.s.Prefs.LastServer
	local := a.s.LocalServer()
	address, tried, failed := cmp.Or(previous, local, defaultServer), "", error(nil)
	if a.s.LocalErr != nil {
		address, tried, failed = local, local, a.s.LocalErr
	}
	f := &connectForm{address: ui.NewSignal(address), tried: ui.NewSignal(tried), err: ui.NewSignalFunc(failed, nil), loading: ui.NewSignal(false)}
	submit := func() { a.connect(f) }
	back := func() {
		f.address.Set(previous)
		a.connect(f)
	}
	errText := func() string { return connectError(f.err.Get(), f.tried.Get()) }
	help := func() string {
		if errText() != "" {
			return ""
		}
		return locales.ConnectServerHelp()
	}
	a.layout(tk, columnWidth, locales.ConnectTitle(), locales.ConnectDescription(), func() {
		ui.Column().Style(style.Gap(formGap)).Children(func() {
			kit.Field(tk, locales.ConnectServerLabel(), help, errText, func() {
				kit.TextInput(tk, f.address, locales.ConnectServerLabel(), "").OnSubmit(submit).
					OnChange(func() { f.err.Set(nil) }).AutoFocus()
			})
			kit.Button(tk, locales.ConnectSubmit(), kit.ButtonOpts{Loading: f.loading.Get}).
				Style(style.AlignSelf(style.Stretch), style.Margin(submitGap, 0, 0, 0)).OnClick(submit)
			if previous != "" {
				kit.Button(tk, locales.ConnectBackTo(previous), kit.ButtonOpts{Variant: kit.Ghost, Disabled: f.loading.Get}).
					Style(style.AlignSelf(style.Stretch)).OnClick(back)
			}
		})
	})
}

func (a *Screens) connect(f *connectForm) {
	if f.loading.Peek() {
		return
	}
	address := f.address.Peek()
	f.err.Set(nil)
	f.loading.Set(true)
	f.tried.Set(shownAddress(address))
	a.s.Connect(address, func(err error) {
		f.loading.Set(false)
		if !errors.Is(err, context.Canceled) {
			f.err.Set(err)
		}
	})
}

func shownAddress(raw string) string {
	if base, err := api.NormalizeBaseURL(raw); err == nil {
		return base
	}
	return strings.TrimSpace(raw)
}

func connectError(err error, tried string) string {
	var local *store.LocalServerError
	switch {
	case err == nil:
		return ""
	case errors.As(err, &local):
		return locales.ConnectErrorLocal(local.Err.Error())
	case errors.Is(err, store.ErrInvalidURL):
		return locales.ConnectErrorInvalid()
	case errors.Is(err, api.ErrNotOpenBee):
		return locales.ConnectErrorNotOpenBee(tried)
	}
	return locales.ConnectErrorUnreachable(tried)
}
