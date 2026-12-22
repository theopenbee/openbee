package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/theme"
)

const fieldGap = 8

var fieldErr func() string

func Field[H, E ui.StringValue](tk theme.Tokens, label string, help H, errText E, control func()) ui.Element {
	var errFn func() string
	if t, ok := Static(errText); !ok || t != "" {
		errFn = Str(errText)
	}
	return ui.Field(label, func() {
		outer := fieldErr
		fieldErr = errFn
		control()
		fieldErr = outer
		fieldNote(help, tk.TextMuted)
		fieldNote(errText, tk.Danger)
	}).Style(s.Gap(fieldGap)).Element
}

func fieldNote[T ui.StringValue](text T, color s.Color) {
	look := s.Of(s.FontSize(smallFontSize), s.TextColor(color))
	if t, ok := Static(text); ok {
		if t != "" {
			ui.Text(text).Style(look)
		}
		return
	}
	read := Str(text)
	ui.Show(func() bool { return read() != "" }, func() { ui.Text(text).Style(look) })
}
