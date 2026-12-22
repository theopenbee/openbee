package worker

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const nameRowGap = 8

type nameState struct {
	naming    *ui.Signal[bool]
	exhausted *ui.Signal[bool]
}

func newNameState() *nameState {
	return &nameState{naming: ui.NewSignal(false), exhausted: ui.NewSignal(false)}
}

func (p *Panel) nameField(tk theme.Tokens, name *ui.Signal[string], ns *nameState, fail func(error), submit func()) {
	help := func() string {
		if ns.exhausted.Get() {
			return locales.WorkersFormRandomNameExhausted()
		}
		return locales.WorkersFormNameHelper()
	}
	kit.Field(tk, locales.WorkersFormName(), help, "", func() {
		ui.Row().Style(style.MinWidth(0), style.Align(style.End), style.Gap(nameRowGap)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
				kit.TextInput(tk, name, locales.WorkersFormName(), locales.WorkersFormNamePlaceholder()).
					OnSubmit(submit).AutoFocus()
			})
			kit.IconButton(tk, "shuffle", locales.WorkersFormRandomName(),
				kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeMD, Loading: ns.naming.Get, Disabled: ns.exhausted.Get}).
				Style(style.NoShrink(true)).OnClick(func() { p.randomName(name, ns, fail) })
		})
	})
}

func (p *Panel) randomName(name *ui.Signal[string], ns *nameState, fail func(error)) {
	if ns.naming.Peek() || ns.exhausted.Peek() {
		return
	}
	ns.naming.Set(true)
	p.s.RandomName(func(r api.RandomName, err error) {
		ns.naming.Set(false)
		if err != nil {
			if err = failure(err); err != nil {
				fail(err)
			}
			return
		}
		ns.exhausted.Set(r.Exhausted)
		if !r.Exhausted && r.Name != "" {
			name.Set(r.Name)
		}
	})
}
