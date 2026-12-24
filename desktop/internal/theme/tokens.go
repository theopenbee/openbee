package theme

import s "github.com/egoist/mygo/style"

type Tokens struct {
	Dark bool

	Background, Surface, SurfaceRaised, SurfaceMuted s.Color
	Sidebar, Selected                                s.Color
	Foreground, TextSecondary, TextMuted             s.Color
	Border, BorderSubtle, BorderStrong               s.Color
	Accent, AccentStrong, AccentSubtle               s.Color
	AccentForeground                                 s.Color
	Ink, OnInk                                       s.Color
	Success, Warning, Danger, Brand                  s.Color
	ControlOn, ControlTrack, ControlThumb            s.Color
	ControlThumbOn, ControlTrackHover                s.Color
	AvatarForeground, BeeForeground                  s.Color
	Avatars                                          [8]s.Color
	Series                                           [6]s.Color
	Scrim, DrawerScrim                               s.Color

	ShadowResting, ShadowRaised, ShadowFloating []Shadow
	ShadowThumb                                 []Shadow
}

var avatarHues = [8]float32{25, 122, 95, 150, 195, 240, 285, 330}

func avatarPalette(lightness float32) [8]s.Color {
	var out [8]s.Color
	for i, hue := range avatarHues {
		out[i] = s.Oklch(lightness, 0.11, hue)
	}
	return out
}

func black(alpha float32) s.Color {
	return s.Oklch(0, 0, 0).Alpha(alpha)
}

func umber(alpha float32) s.Color {
	return s.RGB(70, 37, 0).Alpha(alpha)
}

func soot(alpha float32) s.Color {
	return s.RGB(15, 13, 10).Alpha(alpha)
}

func scrim(alpha float32) s.Color {
	return s.Oklch(0.10, 0, 0).Alpha(alpha)
}

var (
	orange    = s.Hex("#f48120")
	linkBlue  = s.Hex("#1084fe")
	nightBlue = s.Hex("#4b9cff")
)

var (
	White = s.RGB(255, 255, 255)
	Black = s.RGB(0, 0, 0)
)

func Light() Tokens {
	ink := s.Hex("#111110")
	return Tokens{
		Dark:              false,
		Background:        s.Hex("#fcfcfb"),
		Surface:           White,
		SurfaceRaised:     White,
		SurfaceMuted:      s.Hex("#f3f3f1"),
		Sidebar:           s.Hex("#f7f6f4"),
		Selected:          s.Hex("#ebeae7"),
		Foreground:        s.Hex("#141413"),
		TextSecondary:     s.Hex("#6c6964"),
		TextMuted:         s.Hex("#9b9891"),
		Border:            s.Hex("#e8e7e4"),
		BorderSubtle:      s.Hex("#f0efec"),
		BorderStrong:      s.Hex("#d3d2ce"),
		Accent:            linkBlue,
		AccentStrong:      s.Hex("#0469d9"),
		AccentSubtle:      linkBlue.Alpha(0.14),
		AccentForeground:  White,
		Ink:               ink,
		OnInk:             White,
		Success:           s.Oklch(0.49, 0.19, 150),
		Warning:           s.Oklch(0.58, 0.18, 75),
		Danger:            s.Oklch(0.54, 0.21, 25),
		Brand:             s.Oklch(0.70, 0.161, 49),
		ControlOn:         ink,
		ControlTrack:      s.Hex("#e3e2df"),
		ControlThumb:      White,
		ControlThumbOn:    White,
		ControlTrackHover: s.Hex("#d7d6d2"),
		AvatarForeground:  s.Oklch(0.15, 0, 0),
		BeeForeground:     s.Oklch(0.15, 0, 0),
		Avatars:           avatarPalette(0.72),
		Series:            [6]s.Color{orange, s.Oklch(0.47, 0.19, 111), s.Oklch(0.76, 0.18, 238), s.Oklch(0.72, 0.21, 346), s.Oklch(0.52, 0, 0), s.Oklch(0.64, 0, 0)},
		Scrim:             scrim(0.46),
		DrawerScrim:       scrim(0.38),
		ShadowResting: []Shadow{
			{0, 1, 2, 0, soot(0.05)},
		},
		ShadowRaised: []Shadow{
			{0, 2, 6, 0, umber(0.04)},
			{0, 8, 12, 0, umber(0.04)},
		},
		ShadowFloating: []Shadow{
			{0, 12, 32, 0, umber(0.08)},
			{0, 2, 8, 0, soot(0.06)},
		},
		ShadowThumb: []Shadow{
			{0, 0, 0, 0.5, black(0.07)},
			{0, 1, 2, 0, black(0.14)},
			{0, 2, 6, 0, black(0.06)},
		},
	}
}

func Dark() Tokens {
	paper := s.Hex("#f5f5f3")
	return Tokens{
		Dark:              true,
		Background:        s.Hex("#232322"),
		Surface:           s.Hex("#2a2a28"),
		SurfaceRaised:     s.Hex("#2f2f2d"),
		SurfaceMuted:      s.Hex("#31312f"),
		Sidebar:           s.Hex("#1a1a18"),
		Selected:          s.Hex("#2e2e2c"),
		Foreground:        paper,
		TextSecondary:     s.Hex("#a5a39e"),
		TextMuted:         s.Hex("#7d7b76"),
		Border:            s.Hex("#363634"),
		BorderSubtle:      s.Hex("#2d2d2b"),
		BorderStrong:      s.Hex("#4a4946"),
		Accent:            nightBlue,
		AccentStrong:      s.Hex("#7ab5ff"),
		AccentSubtle:      nightBlue.Alpha(0.18),
		AccentForeground:  s.Hex("#141413"),
		Ink:               s.Hex("#565552"),
		OnInk:             s.Hex("#fcfcfa"),
		Success:           s.Oklch(0.78, 0.18, 150),
		Warning:           s.Oklch(0.83, 0.17, 80),
		Danger:            s.Oklch(0.76, 0.2, 25),
		Brand:             s.Oklch(0.753, 0.135, 51),
		ControlOn:         paper,
		ControlTrack:      s.Hex("#40403d"),
		ControlThumb:      paper,
		ControlThumbOn:    s.Hex("#1a1a18"),
		ControlTrackHover: s.Hex("#4a4946"),
		AvatarForeground:  White,
		BeeForeground:     s.Oklch(0.15, 0, 0),
		Avatars:           avatarPalette(0.58),
		Series:            [6]s.Color{s.Hex("#ffad5e"), s.Oklch(0.62, 0.21, 129), s.Oklch(0.665, 0.21, 238), s.Oklch(0.665, 0.18, 333), s.Oklch(0.63, 0, 0), s.Oklch(0.53, 0, 0)},
		Scrim:             scrim(0.46),
		DrawerScrim:       scrim(0.38),
		ShadowResting: []Shadow{
			{0, 1, 2, 0, black(0.18)},
		},
		ShadowRaised: []Shadow{
			{0, 2, 6, 0, black(0.12)},
			{0, 8, 12, 0, black(0.10)},
		},
		ShadowFloating: []Shadow{
			{0, 12, 32, 0, black(0.30)},
			{0, 2, 8, 0, black(0.20)},
		},
		ShadowThumb: []Shadow{
			{0, 0, 0, 0.5, black(0.3)},
			{0, 1, 2, 0, black(0.35)},
			{0, 2, 6, 0, black(0.2)},
		},
	}
}

func Swatch(hex string) s.Color {
	c, err := s.ParseHex(hex)
	if err != nil {
		return Black.Alpha(0)
	}
	return c
}
