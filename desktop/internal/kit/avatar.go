package kit

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/theme"
)

type AvatarSize int

const (
	AvatarSM AvatarSize = iota
	AvatarMD
	AvatarLG
	AvatarXL
	AvatarXS
)

const unknownInitials = "?"

func (s AvatarSize) diameter() float32 {
	switch s {
	case AvatarSM:
		return 28
	case AvatarLG:
		return 48
	case AvatarXL:
		return 88
	case AvatarXS:
		return 20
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
	case AvatarXS:
		return 8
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
	case AvatarXS:
		return 12
	}
	return 20
}

type AvatarData struct {
	ID, Name, Status string
	Image            ui.ImageSource
}

func WorkerAvatar(tk theme.Tokens, data func() AvatarData, size AvatarSize, withStatus bool) ui.Element {
	now := ui.NewMemo(func() AvatarData {
		d := data()
		if !withStatus {
			d.Status = ""
		}
		return d
	})
	avatar := faceBox(size.diameter())
	if withStatus {
		label := func() string { return statusLabel(now.Get().Status) }
		Tooltip(tk, avatar.Label(label).Role(ui.RoleImage), label)
	}
	return avatar.Children(func() {
		ui.Show(func() bool { return now.Get().Image != nil }, func() {
			avatarRing(tk).Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip), style.Background(tk.SurfaceMuted)).Children(func() {
				ui.Image(func() ui.ImageSource { return now.Get().Image }).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill))
			})
			if withStatus {
				ring := ui.Box().Style(fillParent).Draw(func(p *ui.Painter, r ui.Rect) {
					photoStatus(p, r, now.Peek().Status, tk)
				})
				ui.Watch(now.Get, func(_, _ AvatarData) { ring.Repaint() })
			}
		}, func() {
			drawFace(tk, faceBox(size.diameter()), now.Get, false)
		})
	})
}

func faceBox(d float32) ui.Element {
	return ui.Box().Style(style.Width(d), style.Height(d), style.NoShrink(true))
}

func drawFace(tk theme.Tokens, box ui.Element, data func() AvatarData, bee bool) ui.Element {
	var motion faceMotion
	var current AvatarData
	ui.Watch(data, func(next, _ AvatarData) {
		current = next
		box.Repaint()
	})
	return box.Draw(func(p *ui.Painter, r ui.Rect) {
		motion.paint(p, r, current, tk, bee)
	})
}

func BeeAvatar(tk theme.Tokens, size AvatarSize) ui.Element {
	return beeFace(tk, size.diameter(), nil)
}

func LiveBeeAvatar(tk theme.Tokens, size AvatarSize, status func() string) ui.Element {
	return beeFace(tk, size.diameter(), status)
}

func beeFace(tk theme.Tokens, diameter float32, status func() string) ui.Element {
	return drawFace(tk, faceBox(diameter), func() AvatarData {
		data := AvatarData{ID: "bee"}
		if status != nil {
			data.Status = status()
		}
		return data
	}, true)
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
