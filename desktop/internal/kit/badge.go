package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/theme"
)

const (
	badgeHeight        = 26
	badgePaddingX      = 10
	smallBadgeHeight   = 22
	smallBadgePaddingX = 8
	smallBadgeFontSize = 11
	badgeTracking      = -0.01
	smallBadgeIconGap  = 4
	countBadgeHeight   = 18
	countBadgePadX     = 6
)

func badgeColors(tk theme.Tokens, tone Tone) (fg, bg, border s.Color) {
	switch tone {
	case ToneInfo:
		return tk.AccentStrong, tk.AccentSubtle, tk.Border.Mix(tk.Accent, 0.24)
	case ToneSuccess:
		return tk.Success, tk.Surface.Mix(tk.Success, 0.10), tk.Border.Mix(tk.Success, 0.25)
	case ToneWarning:
		return tk.Warning, tk.Surface.Mix(tk.Warning, 0.11), tk.Border.Mix(tk.Warning, 0.27)
	case ToneDanger:
		return tk.Danger, tk.Surface.Mix(tk.Danger, 0.10), tk.Border.Mix(tk.Danger, 0.26)
	}
	return tk.TextSecondary, tk.SurfaceMuted, tk.Border
}

func Badge(tk theme.Tokens, text string, tone Tone) ui.Element {
	return badge(tk, text, tone, badgeHeight, badgePaddingX, smallFontSize, nil)
}

func SmallBadge(tk theme.Tokens, text string, tone Tone) ui.Element {
	return badge(tk, text, tone, smallBadgeHeight, smallBadgePaddingX, smallBadgeFontSize, nil)
}

func SmallBadgeIcon(tk theme.Tokens, text string, tone Tone, icon func()) ui.Element {
	return badge(tk, text, tone, smallBadgeHeight, smallBadgePaddingX, smallBadgeFontSize, icon).Style(s.Gap(smallBadgeIconGap))
}

func CountBadge(tk theme.Tokens, text string) ui.Element {
	return ui.Row().Style(s.MinHeight(countBadgeHeight), s.MinWidth(countBadgeHeight), s.Padding(0, countBadgePadX, 0, countBadgePadX), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.RadiusPill), s.Background(tk.Ink)).Children(func() {
		ui.Text(text).Style(s.FontSize(smallBadgeFontSize), s.FontWeight(s.Weight(mediumWeight)), s.TextColor(tk.OnInk), s.FontFeatures("tnum"), s.LineHeight(1), s.SingleLine(true))
	})
}

func badge(tk theme.Tokens, text string, tone Tone, height, padX, size float32, icon func()) ui.Element {
	fg, bg, border := badgeColors(tk, tone)
	return ui.Row().Style(s.MinHeight(height), s.Padding(0, padX, 0, padX), s.NoShrink(true), s.Align(s.Center), s.Radius(theme.RadiusPill), s.Background(bg), s.BorderWidth(1), s.BorderColor(border)).Children(func() {
		if icon != nil {
			icon()
		}
		ui.Text(text).Style(s.FontSize(size), s.FontWeight(s.Weight(mediumWeight)), s.TextColor(fg), s.LetterSpacing(badgeTracking*size), s.FontFeatures("tnum"), s.LineHeight(1), s.SingleLine(true))
	})
}
