package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/theme"
)

const (
	emptyPaddingY  = 48
	emptyPaddingX  = 20
	emptyIconBox   = 48
	emptyGlyph     = 24
	emptyTitleSize = 16
	emptyTitleGap  = 20
	emptyBodyGap   = 8
	emptyBodyWidth = 288
	emptyActionGap = 20
	emptyActionsX  = 12
)

func EmptyState(tk theme.Tokens, icon, title, body string, action func()) ui.Element {
	return ui.Column().Style(s.Align(s.Center), s.Padding(emptyPaddingY, emptyPaddingX)).Children(func() {
		if icon != "" {
			ui.Box().Style(s.Width(emptyIconBox), s.Height(emptyIconBox), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.RadiusPanel), s.Background(tk.SurfaceMuted), s.BorderWidth(1), s.BorderColor(tk.Border), s.TextColor(tk.TextSecondary)).Children(func() {
				ui.Icon(icons.Get(icon)).Style(s.Width(emptyGlyph), s.Height(emptyGlyph))
			})
		}
		ui.Text(title).Style(s.FontSize(emptyTitleSize), s.FontWeight(s.Weight(mediumWeight)), s.TextAlign(s.Center), s.Margin(emptyTitleGap, 0, 0, 0))
		if body != "" {
			ui.Text(body).Style(s.TextColor(tk.TextSecondary), s.TextAlign(s.Center), s.MaxWidth(emptyBodyWidth), s.Margin(emptyBodyGap, 0, 0, 0))
		}
		if action != nil {
			ui.Row().Style(s.Gap(emptyActionsX), s.Wrap(true), s.Justify(s.Center), s.Margin(emptyActionGap, 0, 0, 0)).Children(action)
		}
	})
}
