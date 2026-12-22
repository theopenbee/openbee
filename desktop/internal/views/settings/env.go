package settings

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/views/envpanel"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	panelsGap   = 40
	scopeGlobal = "global"
	scopeBee    = "bee"
)

func (d *Page) env() {
	ui.Column().Style(s.MinWidth(0), s.Gap(panelsGap)).Children(func() {
		envpanel.New(d.s, scopeGlobal, "", locales.EnvConfigGlobalTitle(), locales.EnvConfigGlobalDescription(), true).View()
		envpanel.New(d.s, scopeBee, api.DefaultBeeID, locales.EnvConfigBeeTitle(), locales.EnvConfigBeeDescription(), true).View()
	})
}
