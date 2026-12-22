package auth

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
)

const (
	columnWidth   = 420
	columnGap     = 32
	screenPadY    = 48
	screenPadX    = 16
	toolbarInset  = 16
	dragBand      = 32
	logoHeight    = 32
	logoAspect    = 1386.4 / 420.0
	cardPadding   = 32
	headingGap    = 8
	headingBottom = 24
	titleSize     = 36
	titleTracking = -0.03
	titleLeading  = 1.1
	regularWeight = 400
	bodySize      = 14
	formGap       = 16
	submitGap     = 8
)

const (
	ringCount    = 12
	ringBase     = 232
	ringStep     = 64
	ringMajor    = 3
	ringSegment  = 12
	lineWidth    = 1
	maskWidth    = 0.72
	maskHeight   = 0.78
	maskSolid    = 0.38
	axisSegments = 96
)

type Screens struct {
	s            *store.Store
	nav          route.Nav
	langOpen     *ui.Signal[bool]
	welcomeShown bool
}

func New(s *store.Store, nav route.Nav) *Screens {
	return &Screens{s: s, nav: nav, langOpen: ui.NewSignal(false)}
}

func (a *Screens) layout(tk theme.Tokens, column float32, title, description string, body func()) {
	c := ui.Current()
	size := c.Size()
	bar := c.TitleBar()
	root := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(tk.Background), style.Overflow(style.Clip)).Draw(backdrop)
	ui.Effect(func() {
		c.Theme()
		root.Repaint()
	})
	root.Children(func() {
		ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Column().Style(style.MinHeight(func() float32 { return size.Get().Height }), style.Align(style.Center), style.Justify(style.Center), style.Padding(screenPadY, screenPadX)).Children(func() {
				ui.Column().Style(style.Width(func() float32 { return min(column, size.Get().Width-2*screenPadX) }), style.Gap(columnGap), style.Align(style.Center)).Children(func() {
					ui.Image(func() ui.ImageSource { return icons.LogoFull(theme.Now()) }).Style(style.Width(logoHeight*logoAspect), style.Height(logoHeight))
					card(tk, title, description, body)
				})
			})
		})
		ui.Show(func() bool { return bar.Get().Height > 0 }, func() {
			ui.Row().Style(style.Position(style.Absolute), style.Top(0), style.Left(0),
				style.Width(func() float32 { return size.Get().Width }), style.Height(func() float32 { return max(bar.Get().Height, dragBand) })).DragWindow()
		})
		ui.Row().Style(style.Position(style.Absolute), style.Top(toolbarInset), style.Right(func() float32 { return toolbarInset + bar.Get().Right })).Children(func() {
			a.languageMenu(tk)
		})
	})
}

func card(tk theme.Tokens, title, description string, body func()) {
	ui.Column().Style(style.AlignSelf(style.Stretch), style.Padding(cardPadding), style.Radius(theme.RadiusSurface), style.Background(tk.Surface), style.BorderWidth(1), style.BorderColor(tk.Border), style.TextColor(tk.Foreground)).Children(func() {
		ui.Column().Style(style.Gap(headingGap), style.Margin(0, 0, headingBottom, 0)).Children(func() {
			ui.Text(title).Style(style.Font(theme.FontDisplay), style.FontSize(titleSize), style.FontWeight(style.Weight(regularWeight)), style.LetterSpacing(titleTracking*titleSize), style.LineHeight(titleLeading)).Role(ui.RoleHeading).Level(1)
			if description != "" {
				ui.Text(description).Style(style.FontSize(bodySize), style.TextColor(tk.TextSecondary))
			}
		})
		body()
	})
}

type fade struct {
	bounds         ui.Rect
	cx, cy, rx, ry float32
	background     style.Color
}

func (f fade) color(line style.Color, x, y float32) (style.Color, bool) {
	b := f.bounds
	if x < b.X-ringSegment || x > b.X+b.W+ringSegment || y < b.Y-ringSegment || y > b.Y+b.H+ringSegment {
		return line, false
	}
	dx, dy := (x-f.cx)/f.rx, (y-f.cy)/f.ry
	t := float32(math.Sqrt(float64(dx*dx + dy*dy)))
	switch {
	case t >= 1:
		return line, false
	case t <= maskSolid:
		return line, true
	}
	return f.background.Mix(line, (1-t)/(1-maskSolid)), true
}

func backdrop(p *ui.Painter, r ui.Rect) {
	tk := theme.Light()
	if p.Theme().Dark {
		tk = theme.Dark()
	}
	f := fade{bounds: r, cx: r.X + r.W/2, cy: r.Y + r.H/2, rx: r.W * maskWidth, ry: r.H * maskHeight, background: tk.Background}
	trace(p, f, tk.BorderSubtle, axisSegments, func(i int) (float32, float32) {
		return r.X + r.W*float32(i)/axisSegments, f.cy
	})
	trace(p, f, tk.BorderSubtle, axisSegments, func(i int) (float32, float32) {
		return f.cx, r.Y + r.H*float32(i)/axisSegments
	})
	for i := range ringCount {
		line := tk.BorderSubtle
		if i%ringMajor == ringMajor-1 {
			line = tk.Border
		}
		radius := float32(ringBase + ringStep*i)
		steps := int(math.Ceil(2 * math.Pi * float64(radius) / ringSegment))
		trace(p, f, line, steps, func(i int) (float32, float32) {
			angle := 2 * math.Pi * float64(i) / float64(steps)
			return f.cx + radius*float32(math.Cos(angle)), f.cy + radius*float32(math.Sin(angle))
		})
	}
}

func trace(p *ui.Painter, f fade, line style.Color, steps int, point func(i int) (float32, float32)) {
	x0, y0 := point(0)
	for i := 1; i <= steps; i++ {
		x1, y1 := point(i)
		if c, ok := f.color(line, (x0+x1)/2, (y0+y1)/2); ok {
			segment(p, x0, y0, x1, y1, c)
		}
		x0, y0 = x1, y1
	}
}

func segment(p *ui.Painter, x0, y0, x1, y1 float32, c style.Color) {
	dx, dy := x1-x0, y1-y0
	length := float32(math.Hypot(float64(dx), float64(dy)))
	degrees := float32(math.Atan2(float64(dy), float64(dx)) * 180 / math.Pi)
	p.Transform(ui.Rotation(degrees).Around(x0, y0), func() {
		p.Fill(ui.Rect{X: x0, Y: y0 - lineWidth/2, W: length, H: lineWidth}, c, 0)
	})
}
