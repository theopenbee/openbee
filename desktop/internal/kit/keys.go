package kit

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/theme"
)

const (
	keyCapHeight   = 20
	keyCapMinWidth = 20
	keyCapPadX     = 5
	keyCapSize     = 11
	keyCapGap      = 3
	keyCapInset    = 4
)

func Keys(tk theme.Tokens, caps []string) ui.Element {
	return ui.Row().Style(s.NoShrink(true), s.Gap(keyCapGap), s.Align(s.Center)).Label(strings.Join(caps, " ")).Children(func() {
		for _, key := range caps {
			ui.Box().Style(s.Height(keyCapHeight), s.MinWidth(keyCapMinWidth), s.Padding(0, keyCapPadX, 0, keyCapPadX), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.Concentric(theme.RadiusInset, keyCapInset)), s.BorderWidth(1), s.BorderColor(tk.Border), s.Background(tk.Surface)).Children(func() {
				ui.Text(key).Style(s.FontSize(keyCapSize), s.FontWeight(s.Weight(mediumWeight)), s.TextColor(tk.TextMuted), s.LineHeight(1), s.SingleLine(true))
			})
		}
	})
}
