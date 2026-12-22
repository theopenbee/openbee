package chat

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	dividerLineGap = 12
	dividerDotGap  = 5
	dividerDot     = 3
	dividerRule    = 1
)

func divider(tk theme.Tokens, ts int64) {
	ui.Row().Style(s.Gap(dividerLineGap), s.FontSize(metaSize), s.TextColor(tk.TextMuted)).Children(func() {
		ui.Box().Style(s.Height(dividerRule), s.Grow(1), s.Background(tk.Border))
		ui.Row().Style(s.NoShrink(true), s.Gap(dividerDotGap)).Children(func() {
			ui.Text(locales.ChatNewConversation()).Style(s.SingleLine(true))
			if ts != 0 {
				ui.Box().Style(s.Width(dividerDot), s.Height(dividerDot), s.Radius(theme.RadiusPill), s.Background(tk.TextMuted))
				ui.Text(stampText(ts)).Style(metaText)
			}
		})
		ui.Box().Style(s.Height(dividerRule), s.Grow(1), s.Background(tk.Border))
	})
}
