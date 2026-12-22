package kit

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/theme"
)

type AvatarSize int

const (
	AvatarSM AvatarSize = iota
	AvatarMD
	AvatarLG
	AvatarXL
)

const (
	avatarDot         = 10
	avatarDotXL       = 14
	avatarDotOffset   = -2
	avatarDotOffsetXL = 4
	unknownInitials   = "?"
)

func (s AvatarSize) diameter() float32 {
	switch s {
	case AvatarSM:
		return 28
	case AvatarLG:
		return 48
	case AvatarXL:
		return 88
	}
	return 36
}

func (s AvatarSize) fontSize() float32 {
	switch s {
	case AvatarSM:
		return 10
	case AvatarLG:
		return 14
	case AvatarXL:
		return 22
	}
	return 12
}

func (s AvatarSize) logo() float32 {
	switch s {
	case AvatarSM:
		return 16
	case AvatarLG:
		return 28
	case AvatarXL:
		return 50
	}
	return 20
}

func (s AvatarSize) beePadding() float32 {
	switch s {
	case AvatarSM:
		return 4
	case AvatarLG:
		return 8
	case AvatarXL:
		return 14
	}
	return 6
}

func (s AvatarSize) dot() (d, offset float32) {
	if s == AvatarXL {
		return avatarDotXL, avatarDotOffsetXL
	}
	return avatarDot, avatarDotOffset
}

type AvatarData struct {
	ID, Name, Status string
	Image            ui.ImageSource
}

func WorkerAvatar(tk theme.Tokens, data func() AvatarData, size AvatarSize, withStatus bool) ui.Element {
	d := size.diameter()
	now := ui.NewMemo(data)
	hasImage := func() bool { return now.Get().Image != nil }
	return ui.Box().Style(style.Width(d), style.Height(d), style.NoShrink(true), style.Radius(theme.RadiusPill), style.Background(func() style.Color {
		if hasImage() {
			return tk.SurfaceMuted
		}
		return tk.Avatars[model.AvatarIndex(now.Get().ID)]
	})).Children(func() {
		ui.Show(hasImage, func() {
			avatarRing(tk).Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip)).Children(func() {
				ui.Image(func() ui.ImageSource { return now.Get().Image }).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill))
			})
		}, func() {
			avatarFace(tk, func() string { return model.Initials(now.Get().Name) }, size).Style(style.Width(style.Fill), style.Height(style.Fill), style.TextColor(tk.AvatarForeground))
		})
		if withStatus {
			dot, offset := size.dot()
			StatusDot(tk, func() string { return now.Get().Status }, dot).Style(style.Position(style.Absolute), style.Right(offset), style.Bottom(offset))
		}
	})
}

func BeeAvatar(tk theme.Tokens, size AvatarSize) ui.Element {
	d := size.diameter()
	pad := size.beePadding()
	return ui.Box().Style(style.Width(d), style.Height(d), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Padding(pad), style.Radius(theme.RadiusPill), style.Background(tk.AvatarBee), style.BorderWidth(1), style.BorderColor(tk.Border)).Children(func() {
		inner := d - 2*(pad+1)
		ui.Image(func() ui.ImageSource { return beeMark(theme.Now(), inner) }).Style(style.Width(inner), style.Height(inner))
	})
}

func beeMark(tk theme.Tokens, inner float32) *ui.SVG {
	if inner < 24 {
		return icons.LogoMarkSmall(tk)
	}
	return icons.LogoMark(tk)
}

func UnknownAvatar(tk theme.Tokens, size AvatarSize) ui.Element {
	return InitialsAvatar(tk, unknownInitials, size)
}

func InitialsAvatar(tk theme.Tokens, name string, size AvatarSize) ui.Element {
	return mutedAvatar(avatarFace(tk, arcInitials(name), size), tk, size)
}

func PluginAvatar(tk theme.Tokens, name, icon string, size AvatarSize) ui.Element {
	logo := icons.Plugin(icon)
	if logo == nil {
		return InitialsAvatar(tk, name, size)
	}
	glyph := size.logo()
	return mutedAvatar(avatarRing(tk), tk, size).Children(func() {
		ui.Icon(logo).Style(style.Width(glyph), style.Height(glyph), style.NoShrink(true))
	})
}

func mutedAvatar(face ui.Element, tk theme.Tokens, size AvatarSize) ui.Element {
	d := size.diameter()
	return face.Style(style.Width(d), style.Height(d), style.Shrink(0), style.Background(tk.SurfaceMuted), style.TextColor(tk.Foreground))
}

func avatarFace[T ui.StringValue](tk theme.Tokens, initials T, size AvatarSize) ui.Element {
	return avatarRing(tk).Children(func() {
		ui.Text(initials).Style(style.FontSize(size.fontSize()), style.FontWeight(style.Weight(mediumWeight)), style.SingleLine(true))
	})
}

func avatarRing(tk theme.Tokens) ui.Element {
	return ui.Box().Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(theme.RadiusPill), style.BorderWidth(1), style.BorderColor(tk.Border))
}

func arcInitials(name string) string {
	var b strings.Builder
	for i, part := range strings.Fields(name) {
		if i == 2 {
			break
		}
		r, _ := utf8.DecodeRuneInString(part)
		b.WriteRune(unicode.ToUpper(r))
	}
	return b.String()
}
