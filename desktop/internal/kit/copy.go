package kit

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	copyFeedback = 1900 * time.Millisecond
	copyIcon     = 16
	copyPaddingX = 12
)

var labelFont = s.Of(s.Font(theme.FontStack), s.FontSize(bodyFontSize), s.FontWeight(s.Weight(mediumWeight)))

func CopyButton[T ui.StringValue](tk theme.Tokens, text T, label string) ui.Element {
	if label == "" {
		label = locales.ArcCopyButtonCopy()
	}
	copiedText := locales.ArcCopyButtonCopied()
	b := ui.ButtonBase().Label(label).Style(
		s.MinHeight(theme.ControlSM), s.Padding(0, copyPaddingX, 0, copyPaddingX), s.Gap(buttonGap),
		s.Radius(theme.RadiusControl), s.FontSize(bodyFontSize), s.FontWeight(s.Weight(mediumWeight)),
		s.TextColor(tk.Foreground), s.Background(tk.Surface), s.BorderWidth(1), s.BorderColor(tk.Border),
		s.Hover(s.Background(tk.SurfaceMuted), s.BorderColor(tk.BorderStrong)),
		s.Pressed(s.Background(tk.SurfaceMuted), s.BorderColor(tk.BorderStrong), s.Scale(pressScale)),
		fastControl,
	)
	copied := copyFeedbackOn(b, Str(text), label)
	labelWidth := max(textWidth(label), textWidth(copiedText))
	return b.Children(func() {
		copyGlyph(tk, copied.Get)
		ui.Text(func() string {
			if copied.Get() {
				return copiedText
			}
			return label
		}).Style(s.SingleLine(true), s.MinWidth(labelWidth))
	})
}

func CopyIconButton[T ui.StringValue](tk theme.Tokens, text T, label string) ui.Element {
	if label == "" {
		label = locales.ArcCopyButtonCopy()
	}
	b := ui.ButtonBase().Label(label).Style(
		s.Width(theme.ControlSM), s.Height(theme.ControlSM), s.NoShrink(true), s.Radius(theme.RadiusControl),
		s.Background(tk.SurfaceMuted.Alpha(0)), s.TextColor(tk.TextSecondary),
		s.Hover(s.Background(tk.SurfaceMuted), s.TextColor(tk.Foreground)),
		s.Pressed(s.Background(tk.SurfaceMuted), s.TextColor(tk.Foreground), s.Scale(iconPressScale)),
		fastControl,
	)
	copied := copyFeedbackOn(b, Str(text), label)
	return b.Children(func() { copyGlyph(tk, copied.Get) })
}

func copyFeedbackOn(b ui.Element, text func() string, label string) *ui.Signal[bool] {
	c := ui.Current()
	copied := ui.NewSignal(false)
	cancel := func() {}
	ui.OnCleanup(func() { cancel() })
	b.OnClick(func() {
		c.WriteClipboard(text())
		copied.Set(true)
		cancel()
		cancel = c.After(copyFeedback, func() { copied.Set(false) })
		c.Announce(locales.ArcCopyButtonCopiedAnnouncement(label))
	})
	return copied
}

func copyGlyph(tk theme.Tokens, copied func() bool) {
	ui.Icon(func() *ui.SVG {
		if copied() {
			return icons.Get("check")
		}
		return icons.Get("copy")
	}).Style(s.Width(copyIcon), s.Height(copyIcon), s.NoShrink(true), s.When(copied, s.TextColor(tk.Success)))
}

func textWidth(text string) float32 {
	return ui.ShapeText(text, labelFont, 0).Width
}
