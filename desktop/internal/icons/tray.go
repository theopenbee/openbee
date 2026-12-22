package icons

import (
	"bytes"
	"image"
	"image/png"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/theme"
)

const (
	appIconCorner   = 0.224
	appIconMark     = 0.8
	badgeDiameter   = 0.62
	badgeFontScale  = 0.74
	wideFontScale   = 0.6
	badgeFontWeight = 700
)

func MenuBarIcon(size int) []byte {
	s := float32(size)
	mark := LogoMarkSmall(theme.Light())
	img := RenderTransparent(size, func() {
		ui.Image(mark).Style(style.Width(s), style.Height(s))
	})
	ink := make([]float64, len(img.Pix)/4)
	darkest := 0.0
	for i := range ink {
		p := img.Pix[i*4 : i*4+4]
		lum := (0.299*float64(p[0]) + 0.587*float64(p[1]) + 0.114*float64(p[2])) / 255
		ink[i] = 1 - lum
		if p[3] == 255 {
			darkest = max(darkest, ink[i])
		}
	}
	for i := range ink {
		p := img.Pix[i*4 : i*4+4]
		alpha := float64(p[3])
		if darkest > 0 {
			alpha *= min(ink[i]/darkest, 1)
		}
		p[0], p[1], p[2], p[3] = 0, 0, 0, uint8(alpha+0.5)
	}
	return encode(img)
}

func AppIcon(size int, badge string) []byte {
	s := float32(size)
	mark := LogoMarkSmall(theme.Light())
	img := RenderTransparent(size, func() {
		ui.Box().Style(style.Width(s), style.Height(s), style.Align(style.Center), style.Justify(style.Center), style.Background(theme.White), style.Radius(s*appIconCorner)).Children(func() {
			ui.Image(mark).Style(style.Width(s*appIconMark), style.Height(s*appIconMark))
		})
		if badge != "" {
			countBadge(badge, s*badgeDiameter)
		}
	})
	return encode(img)
}

func CountBadge(size int, badge string) []byte {
	img := RenderTransparent(size, func() {
		countBadge(badge, float32(size))
	})
	return encode(img)
}

func countBadge(badge string, d float32) {
	scale := float32(badgeFontScale)
	if len(badge) > 1 {
		scale = wideFontScale
	}
	ui.Row().Style(style.Position(style.Absolute), style.Right(0), style.Bottom(0), style.Height(d), style.MinWidth(d), style.Radius(d/2), style.Background(theme.Light().Danger), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
		ui.Text(badge).Style(style.FontSize(d*scale), style.FontWeight(style.Weight(badgeFontWeight)), style.TextColor(theme.White), style.FontFeatures("tnum"), style.LineHeight(1), style.SingleLine(true))
	})
}

func RenderTransparent(size int, content func()) *image.NRGBA {
	s := float32(size)
	over := func(bg style.Color) *image.RGBA {
		return ui.Render(func() {
			ui.Box().Style(style.Width(s), style.Height(s), style.Background(bg)).Children(func() { content() })
		}, size, size, 1)
	}
	onWhite, onBlack := over(theme.White), over(theme.Black)
	out := image.NewNRGBA(onWhite.Rect)
	for i := 0; i < len(out.Pix); i += 4 {
		var sum int
		for k := range 3 {
			sum += int(onWhite.Pix[i+k]) - int(onBlack.Pix[i+k])
		}
		a := 255 - min(max(sum/3, 0), 255)
		out.Pix[i+3] = uint8(a)
		if a == 0 {
			continue
		}
		for k := range 3 {
			out.Pix[i+k] = uint8(min(int(onBlack.Pix[i+k])*255/a, 255))
		}
	}
	return out
}

func encode(img image.Image) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}
