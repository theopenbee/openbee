package settings

import (
	"github.com/theopenbee/openbee/desktop/internal/views/envpanel"
	"github.com/theopenbee/openbee/desktop/locales"
)

const scopeGlobal = "global"

func (d *Page) env() {
	envpanel.New(d.s, scopeGlobal, "", locales.EnvConfigGlobalTitle(), locales.EnvConfigGlobalDescription(), true).View()
}
