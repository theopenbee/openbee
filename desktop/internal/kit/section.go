package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/theme"
)

const (
	panelPaddingX   = 24
	panelHeaderTop  = 20
	panelHeaderEnd  = 16
	panelBodyBottom = 24
	panelTitleSize  = 16
	panelHeaderGap  = 16
	panelTrailGap   = 8
	panelDescGap    = 4
)

func Panel(tk theme.Tokens, title, description string, trailing, body func()) ui.Element {
	return ui.Column().Style(s.MinWidth(0), s.Overflow(s.Clip), s.Radius(theme.RadiusSurface), s.Background(tk.Surface), s.BorderWidth(1), s.BorderColor(tk.Border)).Children(func() {
		ui.Row().Style(s.Align(s.Start), s.Gap(panelHeaderGap), s.Padding(panelHeaderTop, panelPaddingX, panelHeaderEnd, panelPaddingX)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(title).Style(s.FontSize(panelTitleSize), s.FontWeight(s.Weight(mediumWeight)), s.SingleLine(true)).Role(ui.RoleHeading).Level(2)
				if description != "" {
					ui.Text(description).Style(s.TextColor(tk.TextSecondary), s.Margin(panelDescGap, 0, 0, 0))
				}
			})
			if trailing != nil {
				ui.Row().Style(s.NoShrink(true), s.Gap(panelTrailGap)).Children(trailing)
			}
		})
		if body != nil {
			ui.Column().Style(s.Padding(0, panelPaddingX, panelBodyBottom, panelPaddingX)).Children(body)
		}
	})
}
