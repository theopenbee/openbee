package kit

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/theme"
)

//go:embed avatars.json
var avatarPaths []byte

type faceParts struct {
	head     *ui.SVG
	antennae []*ui.SVG
	eyes     map[string]*ui.SVG
}

func loadFaceParts() faceParts {
	var paths struct {
		Head     string
		Antennae []string
		Eyes     map[string]string
	}
	if err := json.Unmarshal(avatarPaths, &paths); err != nil {
		panic(err)
	}
	svg := func(body string) *ui.SVG {
		return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100">` + body + `</svg>`))
	}
	stroke := func(d string, width int) *ui.SVG {
		return svg(fmt.Sprintf(`<path fill="none" stroke="currentColor" stroke-linejoin="round" stroke-linecap="round" stroke-width="%d" d="%s"/>`, width, d))
	}
	parts := faceParts{
		head: svg(`<path fill="currentColor" d="` + paths.Head + `"/>`),
		eyes: make(map[string]*ui.SVG),
	}
	for _, d := range paths.Antennae {
		parts.antennae = append(parts.antennae, stroke(d, 9))
	}
	for state, d := range paths.Eyes {
		width := 8
		if state == "idle" {
			width = 10
		}
		parts.eyes[state] = stroke(d, width)
	}
	return parts
}

var faces = loadFaceParts()

func workerAntennae(hash uint32) int {
	return 1 + int(hash>>8)%(len(faces.antennae)-1)
}

func avatarPose(r ui.Rect, x, y, degrees, sx, sy float32) ui.Matrix {
	sin, cos := math.Sincos(float64(degrees) * math.Pi / 180)
	m := ui.Matrix{A: float32(cos) * sx, B: float32(sin) * sx, C: -float32(sin) * sy, D: float32(cos) * sy}
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	m.X = cx + x*r.W/100 - m.A*cx - m.C*cy
	m.Y = cy + y*r.H/100 - m.B*cx - m.D*cy
	return m
}

const (
	blinkPeriod = 5400 * time.Millisecond
	blinkSpan   = 200 * time.Millisecond
	leanPeriod  = 1280 * time.Millisecond
)

type faceMotion struct {
	id         string
	status     string
	start      time.Time
	returning  bool
	hovered    bool
	hoverStart time.Time
}

func (m *faceMotion) paint(p *ui.Painter, r ui.Rect, data AvatarData, tk theme.Tokens, bee bool) {
	now := p.Now()
	if data.ID != m.id || data.Status != m.status {
		m.returning = data.ID == m.id && m.status == "working" && data.Status == "idle"
		m.id, m.status, m.start = data.ID, data.Status, now
	}
	hash := model.AvatarHash(data.ID)
	elapsed := now.Sub(m.start)
	phase := elapsed + time.Duration((hash>>16)%5400)*time.Millisecond
	expression := m.status
	body, eyes := ui.Identity, ui.Identity
	var flick float32
	if !p.ReduceMotion() {
		if p.Hovered() != m.hovered {
			m.hovered, m.hoverStart = p.Hovered(), now
		}
		switch m.status {
		case "working":
			t := 2 * math.Pi * float64(phase%leanPeriod) / float64(leanPeriod)
			lean := float32(-math.Cos(t))
			body = avatarPose(r, 2*lean, -1-2*lean, 1.5+3.5*lean, 1, 1)
			eyes = avatarPose(r, 1.5+5.5*lean, 0, 0, 1, 1)
			flick = float32(.5 - .5*math.Cos(2*t))
			p.AnimationFrameRate(30)
		case "error":
			if elapsed < 380*time.Millisecond {
				t := float64(elapsed) / float64(380*time.Millisecond)
				body = avatarPose(r, float32(-5*math.Sin(4*math.Pi*t)*(1-t)), 0, 0, 1, 1)
				p.AnimationFrameRate(30)
			}
		case "idle":
			switch {
			case m.returning && elapsed < 900*time.Millisecond:
				expression = "smile"
				if elapsed < 580*time.Millisecond {
					lift := float32(math.Sin(math.Pi * float64(elapsed) / float64(580*time.Millisecond)))
					body = avatarPose(r, 0, -9*lift, 0, 1-.04*lift, 1+.05*lift)
					p.AnimationFrameRate(30)
				} else {
					p.RepaintAfter(900*time.Millisecond - elapsed)
				}
			case m.hovered:
				body = avatarPose(r, 0, -3, -6, 1, 1)
				eyes = avatarPose(r, 9, -8, -15, 1, 1)
				const duration = 460 * time.Millisecond
				if age := now.Sub(m.hoverStart); age < duration {
					flick = float32(.5 - .5*math.Cos(2*math.Pi*float64(age)/float64(duration)))
					p.AnimationFrameRate(30)
				}
			default:
				t := phase % blinkPeriod
				if t < blinkSpan {
					close := float32(math.Sin(math.Pi * float64(t) / float64(blinkSpan)))
					eyes = avatarPose(r, 0, 0, 0, 1, 1-.88*close)
					p.AnimationFrameRate(30)
				} else {
					p.RepaintAfter(blinkPeriod - t)
				}
			}
		}
	}
	p.Transform(body, func() {
		fill, variant, ink := tk.Brand, 0, tk.BeeForeground
		if !bee {
			fill, variant, ink = tk.Avatars[model.AvatarIndex(data.ID)], workerAntennae(hash), tk.AvatarForeground
		}
		p.Icon(faces.head, r, fill)
		antennae := avatarPose(r, 0, -5*flick, 0, 1+.18*flick, 1-.25*flick)
		p.Transform(antennae, func() { p.Icon(faces.antennae[variant], r, fill) })
		glyph := faces.eyes[expression]
		if glyph == nil {
			glyph = faces.eyes["idle"]
		}
		eyes = eyes.Then(avatarPose(r, 0, 7, 0, 1, 1))
		p.Transform(eyes, func() { p.Icon(glyph, r, ink) })
	})
}
