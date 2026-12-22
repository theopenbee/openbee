package chat

import (
	"context"
	"errors"
	"net/http"

	"github.com/egoist/mygo/style"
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
	choicesTop    = 8
	choicesGap    = 8
	choiceChecked = "check"
)

type choosing struct {
	index    int
	inFlight bool
}

func (v *View) choices(tk theme.Tokens, p pane, m model.Message) {
	if len(m.Buttons) == 0 {
		return
	}
	pending := ui.NewMemo(store.Get(v.s, func() choosing {
		index, ok := p.ch.Choosing(m.ID)
		return choosing{index: index, inFlight: ok}
	}))
	ui.Row().Style(style.Wrap(true), style.Gap(choicesGap), style.Margin(choicesTop, 0, 0, 0), style.MinWidth(0), style.MaxWidth(style.Percent(100))).Children(func() {
		for i, b := range m.Buttons {
			o := kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM, Wrap: true}
			if b.Style == api.ButtonDanger {
				o.Variant = kit.Danger
			}
			switch {
			case m.Choice != nil && *m.Choice == i:
				o.Inert, o.Icon = true, choiceChecked
			case m.Choice != nil:
				o.Disabled = func() bool { return true }
			default:
				o.Loading = func() bool { st := pending.Get(); return st.inFlight && st.index == i }
				o.Disabled = func() bool { st := pending.Get(); return st.inFlight && st.index != i }
			}
			el := kit.Button(tk, b.Label, o).Style(style.MinWidth(0), style.MaxWidth(style.Percent(100)))
			if o.Inert {
				el.Description(locales.ChatChoiceChosen())
				continue
			}
			el.OnClick(func() {
				if pending.Peek().inFlight || m.Choice != nil {
					return
				}
				v.choose(p, m.ID, i)
			})
		}
	})
}

func (v *View) choose(p pane, id string, index int) {
	p.cs.scrollToEnd()
	p.ch.Choose(id, index, func(err error) {
		switch {
		case err == nil, errors.Is(err, context.Canceled):
		case api.IsStatus(err, http.StatusConflict):
			v.s.Toast(kit.Toast{Tone: kit.ToneDanger, Title: locales.ChatChoiceTaken()})
		default:
			v.s.Toast(kit.Toast{Tone: kit.ToneDanger, Title: locales.ChatChoiceFailed(), Description: l10n.ErrorText(err)})
		}
	})
}
