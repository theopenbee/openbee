package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Shadow struct {
	X, Y, Blur, Spread float32
	Color              s.Color
}

type Elevation int

const (
	Resting Elevation = iota
	Raised
	Floating
	Thumb
)

func (e Elevation) of(tk Tokens) []Shadow {
	switch e {
	case Raised:
		return tk.ShadowRaised
	case Floating:
		return tk.ShadowFloating
	case Thumb:
		return tk.ShadowThumb
	}
	return tk.ShadowResting
}

func (e Elevation) Boxes(tk Tokens) []s.BoxShadow {
	src := e.of(tk)
	out := make([]s.BoxShadow, len(src))
	for i, sh := range src {
		out[i] = s.BoxShadow{X: sh.X, Y: sh.Y, Blur: sh.Blur, Spread: sh.Spread, Color: sh.Color}
	}
	return out
}

func (e Elevation) Attr() s.Attr {
	if boxes, ok := e.adaptive(); ok {
		return s.Shadow(boxes)
	}
	lightBoxes, darkBoxes := e.Boxes(light), e.Boxes(dark)
	c := ui.Current()
	return s.Shadow(func() []s.BoxShadow {
		if c.Theme().Dark {
			return darkBoxes
		}
		return lightBoxes
	})
}

func (e Elevation) Constant() s.Attr {
	if boxes, ok := e.adaptive(); ok {
		return s.Shadow(boxes)
	}
	return s.Shadow(e.Boxes(light))
}

func (e Elevation) adaptive() ([]s.BoxShadow, bool) {
	l, d := e.of(light), e.of(dark)
	if len(l) != len(d) {
		return nil, false
	}
	out := make([]s.BoxShadow, len(l))
	for i := range l {
		a, b := l[i], d[i]
		if a.X != b.X || a.Y != b.Y || a.Blur != b.Blur || a.Spread != b.Spread {
			return nil, false
		}
		out[i] = s.BoxShadow{X: a.X, Y: a.Y, Blur: a.Blur, Spread: a.Spread, Color: s.LightDark(a.Color, b.Color)}
	}
	return out, true
}

func WithShadow(e ui.Element, level Elevation) ui.Element {
	return e.Style(level.Attr())
}
