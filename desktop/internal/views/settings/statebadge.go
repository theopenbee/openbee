package settings

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	stateDot        = 6
	stateSpinner    = 12
	statePulse      = 1500 * time.Millisecond
	statePulseFloor = 0.3
)

type stateLook struct {
	tone  kit.Tone
	label func() string
	dot   func(theme.Tokens) s.Color
	pulse bool
}

var stateLooks = map[string]stateLook{
	"running":        {kit.ToneSuccess, locales.PluginsStateRunning, func(tk theme.Tokens) s.Color { return tk.Success }, false},
	"ready":          {kit.ToneSuccess, locales.PluginsStateReady, func(tk theme.Tokens) s.Color { return tk.Success }, false},
	"starting":       {kit.ToneInfo, locales.PluginsStateStarting, func(tk theme.Tokens) s.Color { return tk.Accent }, true},
	"retrying":       {kit.ToneWarning, locales.PluginsStateRetrying, func(tk theme.Tokens) s.Color { return tk.Warning }, true},
	"failed":         {kit.ToneDanger, locales.PluginsStateFailed, func(tk theme.Tokens) s.Color { return tk.Danger }, false},
	"not_configured": {kit.ToneWarning, locales.PluginsStateNotConfigured, func(tk theme.Tokens) s.Color { return tk.Warning }, false},
	"disabled":       {kit.ToneNeutral, locales.PluginsStateDisabled, func(tk theme.Tokens) s.Color { return tk.BorderStrong }, false},
}

type badgeKey struct {
	state        string
	uninstalling bool
}

func stateBadge(tk theme.Tokens, state func() string, uninstalling func() bool) {
	ui.DynamicOn(func() badgeKey { return badgeKey{state(), uninstalling()} }, func(k badgeKey) {
		stateBadgeOf(tk, k.state, k.uninstalling)
	})
}

func stateBadgeOf(tk theme.Tokens, state string, uninstalling bool) ui.Element {
	if uninstalling {
		return kit.SmallBadgeIcon(tk, locales.PluginsStateUninstalling(), kit.ToneNeutral, func() {
			kit.Spinner(tk, stateSpinner).Style(s.TextColor(tk.TextSecondary))
		})
	}
	look, known := stateLooks[state]
	label := state
	dot := tk.BorderStrong
	if known {
		label, dot = look.label(), look.dot(tk)
	}
	return kit.SmallBadgeIcon(tk, label, look.tone, func() {
		mark := ui.Box().Style(s.Width(stateDot), s.Height(stateDot), s.NoShrink(true), s.Radius(theme.RadiusPill), s.Background(dot))
		if look.pulse {
			loop := kit.Forever(statePulse, ui.Bounce(ui.EaseInOut))
			mark.Style(ui.LiveOpacity(func() float32 { return 1 - (1-statePulseFloor)*loop.Get() }))
		}
	})
}
