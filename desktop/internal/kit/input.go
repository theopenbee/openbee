package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	inputPadding  = 12
	revealBox     = 30
	revealGlyph   = 18
	revealInset   = (theme.ControlMD - 2 - revealBox) / 2
	revealSpacing = 8
)

func TextInput(tk theme.Tokens, value *ui.Signal[string], label, placeholder string) *ui.TextInputElement {
	errText := fieldErr
	var in *ui.TextInputElement
	inputShell(tk, ui.Row().Style(s.MinHeight(theme.ControlMD), s.Align(s.Stretch)), errText).Children(func() {
		in = ui.TextInputBase(value).Placeholder(placeholder)
		editable(in.Element, label, errText).Style(s.Padding(0, inputPadding, 0, inputPadding), s.Grow(1))
	})
	return in
}

func PasswordInput(tk theme.Tokens, value *ui.Signal[string], shown *ui.Signal[bool], label, placeholder string) *ui.TextInputElement {
	return PasswordInputNamed(tk, value, shown, label, placeholder, locales.ArcPasswordFieldShow(), locales.ArcPasswordFieldHide())
}

func PasswordInputNamed(tk theme.Tokens, value *ui.Signal[string], shown *ui.Signal[bool], label, placeholder, showName, hideName string) *ui.TextInputElement {
	errText := fieldErr
	var in *ui.TextInputElement
	inputShell(tk, ui.Row().Style(s.MinHeight(theme.ControlMD), s.Align(s.Stretch)), errText).Children(func() {
		in = ui.TextInputBase(value).Placeholder(placeholder).Password(func() bool { return !shown.Get() })
		editable(in.Element, label, errText).Style(s.PaddingStart(inputPadding), s.PaddingEnd(revealSpacing), s.Grow(1))
		ui.ButtonBase().Label(func() string {
			if shown.Get() {
				return hideName
			}
			return showName
		}).Style(
			quietStyle(tk, revealBox, theme.RadiusControl), s.When(shown, s.TextColor(tk.Foreground)),
			s.AlignSelf(s.Center), s.MarginEnd(revealInset),
		).KeepFocus().OnClick(func() { shown.Update(func(v bool) bool { return !v }) }).Children(func() {
			ui.Icon(func() *ui.SVG {
				if shown.Get() {
					return icons.Get("eye-off")
				}
				return icons.Get("eye")
			}).Style(s.Width(revealGlyph), s.Height(revealGlyph))
		})
	})
	return in
}

func TextArea(tk theme.Tokens, value *ui.Signal[string], label, placeholder string, minLines, maxLines int) *ui.TextAreaElement {
	errText := fieldErr
	var in *ui.TextAreaElement
	inputShell(tk, ui.Column(), errText).Children(func() {
		in = ui.TextAreaBase(value).Placeholder(placeholder).Lines(minLines, maxLines)
		editable(in.Element, label, errText).Style(s.Padding(inputPadding))
	})
	return in
}

func inputShell(tk theme.Tokens, shell ui.Element, errText func() string) ui.Element {
	shell.Style(
		s.Radius(theme.RadiusControl), s.Background(tk.Surface), s.Overflow(s.Clip),
		s.BorderWidth(1), s.BorderColor(tk.BorderStrong),
		s.Hover(s.BorderColor(tk.Foreground)), s.FocusWithin(s.BorderColor(tk.Foreground)),
		fastColors,
	)
	if errText != nil {
		danger := s.BorderColor(tk.Danger)
		shell.Style(s.When(func() bool { return errText() != "" }, danger, s.Hover(danger), s.FocusWithin(danger)))
	}
	return shell
}

func editable(in ui.Element, label string, errText func() string) ui.Element {
	in.Label(label).Style(s.FontSize(bodyFontSize), s.MinWidth(0)).FocusRing(false)
	if errText != nil {
		in.Error(errText)
	}
	return in
}
