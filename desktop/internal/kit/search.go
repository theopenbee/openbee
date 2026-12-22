package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	searchPadX  = 12
	searchGap   = 8
	searchGlyph = 18
	clearBox    = 24
	clearGlyph  = 16
)

func SearchField(tk theme.Tokens, query *ui.Signal[string], label, placeholder string) ui.Element {
	field := ui.Row().Style(
		s.MinHeight(theme.ControlMD), s.Gap(searchGap), s.Padding(0, searchPadX, 0, searchPadX),
		s.Radius(theme.RadiusControl), s.Background(tk.Surface), s.BorderWidth(1), s.BorderColor(tk.BorderStrong),
		s.Hover(s.BorderColor(tk.Foreground)), s.FocusWithin(s.BorderColor(tk.Foreground)), fastColors,
	)
	filled := func() bool { return query.Get() != "" }
	return field.Children(func() {
		ui.Icon(icons.Get("search")).Style(
			s.Width(searchGlyph), s.Height(searchGlyph), s.NoShrink(true), s.TextColor(tk.TextMuted),
			s.When(func() bool { return field.FocusWithin() || filled() }, s.TextColor(tk.Foreground)), fastColors,
		)
		var input ui.Element
		ui.TextInputBase(query).Placeholder(placeholder).OnTextKey(clearOnEscape).
			Label(label).Ref(&input).
			Style(s.FontSize(bodyFontSize), s.Grow(1), s.MinWidth(0), s.AlignSelf(s.Stretch)).FocusRing(false)
		ui.Box().Style(s.Width(clearBox), s.Height(clearBox), s.NoShrink(true)).Children(func() {
			ui.Show(filled, func() {
				clearSearch(tk).OnClick(func() {
					query.Set("")
					input.Focus()
				})
			})
		})
	})
}

func clearOnEscape(k ui.TextKey) bool {
	if k.Key != ui.KeyEscape || k.Mods != 0 || k.Text() == "" {
		return false
	}
	k.SetText("")
	return true
}

func clearSearch(tk theme.Tokens) ui.Element {
	return quiet(tk, ui.ButtonBase().KeepFocus(), "x", locales.ArcSearchFieldClear(), clearBox, clearGlyph, theme.RadiusControl)
}
