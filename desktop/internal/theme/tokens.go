package theme

import s "github.com/egoist/mygo/style"

type Tokens struct {
	Dark bool

	Background, Surface, SurfaceRaised, SurfaceMuted s.Color
	Foreground, TextSecondary, TextMuted             s.Color
	Border, BorderSubtle, BorderStrong               s.Color
	Accent, AccentStrong, AccentSubtle               s.Color
	AccentForeground                                 s.Color
	Success, Warning, Danger, Brand                  s.Color
	ControlOn, ControlTrack, ControlThumb            s.Color
	ControlTrackHover                                s.Color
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

func scrim(alpha float32) s.Color {
	return s.Oklch(0.10, 0, 0).Alpha(alpha)
}

var orange = s.Hex("#f48120")

var (
	White = s.RGB(255, 255, 255)
	Black = s.RGB(0, 0, 0)
)

func Light() Tokens {
	surfaceMuted := s.Oklch(0.978, 0, 0)
	return Tokens{
		Dark:              false,
		Background:        s.Oklch(1, 0, 0),
		Surface:           s.Oklch(1, 0, 0),
		SurfaceRaised:     s.Oklch(1, 0, 0),
		SurfaceMuted:      surfaceMuted,
		Foreground:        s.Oklch(0.15, 0, 0),
		TextSecondary:     s.Oklch(0.46, 0, 0),
		TextMuted:         s.Oklch(0.59, 0, 0),
		Border:            s.Oklch(0.935, 0, 0),
		BorderSubtle:      s.Oklch(0.965, 0, 0),
		BorderStrong:      s.Oklch(0.82, 0, 0),
		Accent:            orange,
		AccentStrong:      s.Hex("#aa4700"),
		AccentSubtle:      orange.Alpha(0.13),
		AccentForeground:  s.Hex("#17130f"),
		Success:           s.Oklch(0.49, 0.19, 150),
		Warning:           s.Oklch(0.58, 0.18, 75),
		Danger:            s.Oklch(0.54, 0.21, 25),
		Brand:             s.Oklch(0.70, 0.161, 49),
		ControlOn:         s.Hex("#f07818"),
		ControlTrack:      s.Oklch(0.895, 0, 0),
		ControlThumb:      s.Oklch(1, 0, 0),
		ControlTrackHover: s.Oklch(0.86, 0, 0),
		AvatarForeground:  s.Oklch(0.15, 0, 0),
		BeeForeground:     s.Oklch(0.15, 0, 0),
		Avatars:           avatarPalette(0.72),
		Series:            [6]s.Color{orange, s.Oklch(0.47, 0.19, 111), s.Oklch(0.76, 0.18, 238), s.Oklch(0.72, 0.21, 346), s.Oklch(0.52, 0, 0), s.Oklch(0.64, 0, 0)},
		Scrim:             scrim(0.46),
		DrawerScrim:       scrim(0.38),
		ShadowResting: []Shadow{
			{0, 1, 2, 0, black(0.035)},
		},
		ShadowRaised: []Shadow{
			{0, 6, 18, 0, black(0.065)},
			{0, 1, 3, 0, black(0.035)},
		},
		ShadowFloating: []Shadow{
			{0, 20, 48, 0, black(0.105)},
			{0, 3, 10, 0, black(0.045)},
		},
		ShadowThumb: []Shadow{
			{0, 0, 0, 0.5, black(0.07)},
			{0, 1, 2, 0, black(0.14)},
			{0, 2, 6, 0, black(0.06)},
		},
	}
}

func Dark() Tokens {
	surfaceMuted := s.Oklch(0.26, 0, 0)
	return Tokens{
		Dark:              true,
		Background:        s.Oklch(0.19, 0, 0),
		Surface:           s.Oklch(0.215, 0, 0),
		SurfaceRaised:     s.Oklch(0.24, 0, 0),
		SurfaceMuted:      surfaceMuted,
		Foreground:        s.Oklch(0.96, 0, 0),
		TextSecondary:     s.Oklch(0.77, 0, 0),
		TextMuted:         s.Oklch(0.64, 0, 0),
		Border:            s.Oklch(0.29, 0, 0),
		BorderSubtle:      s.Oklch(0.25, 0, 0),
		BorderStrong:      s.Oklch(0.40, 0, 0),
		Accent:            s.Hex("#ffad5e"),
		AccentStrong:      s.Hex("#ffd0a0"),
		AccentSubtle:      orange.Alpha(0.12),
		AccentForeground:  s.Hex("#17130f"),
		Success:           s.Oklch(0.78, 0.18, 150),
		Warning:           s.Oklch(0.83, 0.17, 80),
		Danger:            s.Oklch(0.76, 0.2, 25),
		Brand:             s.Oklch(0.753, 0.135, 51),
		ControlOn:         s.Hex("#ef873a"),
		ControlTrack:      s.Oklch(0.33, 0, 0),
		ControlThumb:      s.Oklch(0.97, 0, 0),
		ControlTrackHover: s.Oklch(0.37, 0, 0),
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
			{0, 8, 22, 0, black(0.22)},
		},
		ShadowFloating: []Shadow{
			{0, 22, 55, 0, black(0.34)},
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
