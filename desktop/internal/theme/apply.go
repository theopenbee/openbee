package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	baseFontSize      float32 = 14
	focusAlpha        float32 = 0.72
	accentHoverMix    float32 = 0.25
	accentPressedMix  float32 = 0.5
	surfacePressedMix float32 = 0.5
	FontStack                 = FontBody + ", system-ui"
)

const BodyLineHeight float32 = 1.4

var (
	light    = Light()
	dark     = Dark()
	adaptive = adapt(light, dark)
)

func Install() {
	c := ui.Current()
	c.SetThemes(windowTheme(*ui.LightTheme(), light), windowTheme(*ui.DarkTheme(), dark))
	c.Root().Style(LayerText())
}

func LayerText() s.Attr {
	return s.Of(s.LineHeight(BodyLineHeight), s.CaretColor(s.Palette.Accent))
}

func Adaptive() Tokens {
	return adaptive
}

func Now() Tokens {
	if ui.Current().Theme().Dark {
		return dark
	}
	return light
}

func windowTheme(t ui.Theme, tk Tokens) *ui.Theme {
	t.Background = tk.Background
	t.Surface = tk.Surface
	t.SurfaceHover = tk.SurfaceMuted
	t.SurfacePressed = tk.SurfaceMuted.Mix(tk.Border, surfacePressedMix)
	t.Border = tk.Border
	t.Text = tk.Foreground
	t.TextMuted = tk.TextSecondary
	t.Accent = tk.ControlOn
	t.AccentHover = tk.ControlOn.Mix(tk.TextSecondary, accentHoverMix)
	t.AccentPressed = tk.ControlOn.Mix(tk.TextSecondary, accentPressedMix)
	t.AccentText = tk.AccentForeground
	t.Danger = tk.Danger
	t.Warning = tk.Warning
	t.Success = tk.Success
	t.Selection = tk.AccentSubtle
	t.Focus = tk.AccentStrong.Alpha(focusAlpha)
	t.Inverse = tk.Foreground
	t.InverseText = tk.Background
	t.Radius = RadiusControl
	t.Font = FontStack
	t.FontSize = baseFontSize
	return &t
}

func adapt(l, d Tokens) Tokens {
	pair := s.LightDark
	out := Tokens{
		Background:        pair(l.Background, d.Background),
		Surface:           pair(l.Surface, d.Surface),
		SurfaceRaised:     pair(l.SurfaceRaised, d.SurfaceRaised),
		SurfaceMuted:      pair(l.SurfaceMuted, d.SurfaceMuted),
		Sidebar:           pair(l.Sidebar, d.Sidebar),
		Selected:          pair(l.Selected, d.Selected),
		Foreground:        pair(l.Foreground, d.Foreground),
		TextSecondary:     pair(l.TextSecondary, d.TextSecondary),
		TextMuted:         pair(l.TextMuted, d.TextMuted),
		Border:            pair(l.Border, d.Border),
		BorderSubtle:      pair(l.BorderSubtle, d.BorderSubtle),
		BorderStrong:      pair(l.BorderStrong, d.BorderStrong),
		Accent:            pair(l.Accent, d.Accent),
		AccentStrong:      pair(l.AccentStrong, d.AccentStrong),
		AccentSubtle:      pair(l.AccentSubtle, d.AccentSubtle),
		AccentForeground:  pair(l.AccentForeground, d.AccentForeground),
		Ink:               pair(l.Ink, d.Ink),
		OnInk:             pair(l.OnInk, d.OnInk),
		Success:           pair(l.Success, d.Success),
		Warning:           pair(l.Warning, d.Warning),
		Danger:            pair(l.Danger, d.Danger),
		Brand:             pair(l.Brand, d.Brand),
		ControlOn:         pair(l.ControlOn, d.ControlOn),
		ControlTrack:      pair(l.ControlTrack, d.ControlTrack),
		ControlThumb:      pair(l.ControlThumb, d.ControlThumb),
		ControlThumbOn:    pair(l.ControlThumbOn, d.ControlThumbOn),
		ControlTrackHover: pair(l.ControlTrackHover, d.ControlTrackHover),
		AvatarForeground:  pair(l.AvatarForeground, d.AvatarForeground),
		BeeForeground:     pair(l.BeeForeground, d.BeeForeground),
		Scrim:             pair(l.Scrim, d.Scrim),
		DrawerScrim:       pair(l.DrawerScrim, d.DrawerScrim),
	}
	for i := range out.Avatars {
		out.Avatars[i] = pair(l.Avatars[i], d.Avatars[i])
	}
	for i := range out.Series {
		out.Series[i] = pair(l.Series[i], d.Series[i])
	}
	return out
}
