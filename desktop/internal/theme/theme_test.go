package theme

import (
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestLightTokens(t *testing.T) {
	l := Light()
	if l.Dark {
		t.Error("Light().Dark = true")
	}
	if l.Foreground != s.Oklch(0.15, 0, 0) {
		t.Errorf("Light().Foreground = %+v", l.Foreground)
	}
	if l.Background != s.Oklch(1, 0, 0) {
		t.Errorf("Light().Background = %+v", l.Background)
	}
	if l.TextSecondary != s.Oklch(0.46, 0, 0) {
		t.Errorf("Light().TextSecondary = %+v", l.TextSecondary)
	}
	if l.Danger != s.Oklch(0.54, 0.21, 25) {
		t.Errorf("Light().Danger = %+v", l.Danger)
	}
}

func TestDarkTokens(t *testing.T) {
	d := Dark()
	if !d.Dark {
		t.Error("Dark().Dark = false")
	}
	if d.Background != s.Oklch(0.19, 0, 0) {
		t.Errorf("Dark().Background = %+v", d.Background)
	}
	if d.Foreground != s.Oklch(0.96, 0, 0) {
		t.Errorf("Dark().Foreground = %+v", d.Foreground)
	}
	if d.Success != s.Oklch(0.78, 0.18, 150) {
		t.Errorf("Dark().Success = %+v", d.Success)
	}
}

func TestAvatarPalette(t *testing.T) {
	if got := Light().Avatars[0]; got != s.Oklch(0.72, 0.11, 25) {
		t.Errorf("Light().Avatars[0] = %+v", got)
	}
	if got := Dark().Avatars[7]; got != s.Oklch(0.58, 0.11, 330) {
		t.Errorf("Dark().Avatars[7] = %+v", got)
	}
	if got := Light().Avatars[1]; got != s.Oklch(0.72, 0.11, 122) {
		t.Errorf("Light().Avatars[1] = %+v", got)
	}
}

func luminance(c s.Color) float64 {
	channel := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(c.R) + 0.7152*channel(c.G) + 0.0722*channel(c.B)
}

func contrast(a, b s.Color) float64 {
	la, lb := luminance(a), luminance(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

func TestAvatarEyesStayLegible(t *testing.T) {
	for _, tk := range []Tokens{Light(), Dark()} {
		if got := contrast(tk.Brand, tk.BeeForeground); got < 4.5 {
			t.Errorf("Bee eyes contrast %.2f (dark=%v), want at least 4.5", got, tk.Dark)
		}
		for i, fill := range tk.Avatars {
			if got := contrast(fill, tk.AvatarForeground); got < 3 {
				t.Errorf("avatar %d eyes contrast %.2f (dark=%v), want at least 3", i, got, tk.Dark)
			}
		}
	}
}

func TestConcentric(t *testing.T) {
	cases := []struct{ outer, padding, want float32 }{
		{34, 24, 10},
		{18, 16, 6},
		{26, 8, 18},
	}
	for _, c := range cases {
		if got := Concentric(c.outer, c.padding); got != c.want {
			t.Errorf("Concentric(%v, %v) = %v, want %v", c.outer, c.padding, got, c.want)
		}
	}
}

func TestInstallSetsThemes(t *testing.T) {
	var applied ui.Theme
	view := func() {
		Install()
		c := ui.Current()
		ui.Text(func() string {
			applied = *c.Theme()
			return "probe"
		})
	}
	tt := ui.NewTester(view, 200, 100)
	tt.Frame()
	if applied.Dark {
		t.Error("Install gave a dark theme in the light tester")
	}
	if applied.Background != Light().Background {
		t.Errorf("theme background = %+v, want %+v", applied.Background, Light().Background)
	}
	if applied.Radius != RadiusControl {
		t.Errorf("theme radius = %v, want %v", applied.Radius, RadiusControl)
	}
	if !strings.HasPrefix(applied.Font, FontBody) {
		t.Errorf("theme font = %q, want prefix %q", applied.Font, FontBody)
	}
	if applied.Accent != Light().ControlOn {
		t.Errorf("theme accent = %+v, want %+v", applied.Accent, Light().ControlOn)
	}
	tt.SetDark(true)
	tt.Frame()
	if !applied.Dark || applied.Background != Dark().Background {
		t.Errorf("dark theme background = %+v, want %+v", applied.Background, Dark().Background)
	}
}

func TestNowFollowsTheWindow(t *testing.T) {
	var dark bool
	view := func() {
		Install()
		ui.Text(func() string {
			dark = Now().Dark
			return "probe"
		})
	}
	tt := ui.NewTester(view, 200, 100)
	tt.Frame()
	if dark {
		t.Error("Now() is dark in the light tester")
	}
	tt.SetDark(true)
	tt.Frame()
	if !dark {
		t.Error("Now() stayed light after SetDark(true)")
	}
}

func TestInstallSetsBodyLineHeight(t *testing.T) {
	view := func() {
		Install()
		ui.Column().Style(s.Padding(8)).Children(func() {
			ui.Text("probe")
			ui.Text("tight").Style(s.LineHeight(1))
		})
	}
	tt := ui.NewTester(view, 200, 100)
	body, ok := tt.Find("probe")
	if !ok {
		t.Fatal("probe text not found")
	}
	tight, ok := tt.Find("tight")
	if !ok {
		t.Fatal("tight text not found")
	}
	if want := baseFontSize * BodyLineHeight; body.H < want-0.5 || body.H > want+0.5 {
		t.Errorf("body text height = %v, want %v", body.H, want)
	}
	if tight.H >= body.H {
		t.Errorf("text with its own line height is %v high, want less than %v", tight.H, body.H)
	}
}

func TestRegisterFonts(t *testing.T) {
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	registered := map[string]bool{}
	for _, f := range ui.FontFamilies() {
		if f.Registered {
			registered[f.Name] = true
		}
	}
	for _, name := range []string{FontBody, FontDisplay, FontMono} {
		if !registered[name] {
			t.Errorf("font family %q is not registered; registered: %v", name, registered)
		}
	}
}
