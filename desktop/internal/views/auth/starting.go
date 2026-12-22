package auth

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const startingSpinner = 24

func (a *Screens) Starting(tk theme.Tokens) {
	a.layout(tk, columnWidth, locales.StartingTitle(), locales.StartingDescription(), func() {
		ui.Row().Style(s.Justify(s.Center)).Role(ui.RoleStatus).Children(func() {
			kit.Spinner(tk, startingSpinner)
		})
	})
}
