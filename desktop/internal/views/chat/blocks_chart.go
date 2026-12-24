package chat

import (
	"math"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
	"github.com/theopenbee/openbee/internal/uiblock"
)

const (
	chartHeight    = 200
	chartTicks     = 4
	chartAxisGap   = 8
	chartAxisSize  = 11
	chartLabels    = 8
	chartLabelRows = 2
	chartLabelGap  = 8
	chartLabelMin  = 44
	chartLineWidth = 2
	chartPointSize = 8
	chartRuleWidth = 1
	chartEdge      = 0.03
	chartBarInner  = 0.3
	chartBarOuter  = 0.15
	chartDecimals  = 100
	legendGapX     = 16
	legendGapY     = 6
	legendDot      = 8
	legendDotGap   = 6
	pieSize        = 168
	pieHole        = 0.62
	piePad         = 0.012
	pieGap         = 24
	pieTotalSize   = 18
	pieLegendMin   = 160
	pieLegendGap   = 8
	readoutHeight  = 18
)

func chartValue(v float64, unit string) string {
	text := uiblock.Number(math.Round(v*chartDecimals) / chartDecimals)
	if unit == "" {
		return text
	}
	return text + " " + unit
}

func seriesColor(tk theme.Tokens, i int) s.Color {
	return tk.Series[i%len(tk.Series)]
}

func chartBlock(tk theme.Tokens, b uiblock.Block) {
	var unit func()
	if b.Unit != "" && b.Chart != uiblock.ChartPie {
		unit = func() {
			blockNote(tk, locales.UiBlockUnit(b.Unit), tk.TextSecondary).Style(s.NoWrap(true))
		}
	}
	blockFrameWith(tk, b, unit, func() {
		switch b.Chart {
		case uiblock.ChartPie:
			pieChart(tk, b)
		case uiblock.ChartLine:
			lineChart(tk, b)
		default:
			barChart(tk, b)
		}
	})
}

func valueScale(b uiblock.Block, withZero bool) chart.Linear {
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, sr := range b.Series {
		for _, v := range sr.Values {
			lo, hi = min(lo, v), max(hi, v)
		}
	}
	if withZero {
		lo, hi = min(lo, 0), max(hi, 0)
	}
	if lo == hi {
		lo, hi = lo-1, hi+1
	}
	return chart.NewLinear(lo, hi).Nice(chartTicks)
}

type xAxis struct {
	ticks []chart.Tick
	step  float32
	lead  float32
	fit   *ui.Memo[axisFit]
}

type axisFit struct {
	every  int
	height float32
	labels []labelFit
}

type labelFit struct{ width, shift float32 }

var axisFont = s.Of(s.Font(theme.FontStack), s.FontSize(chartAxisSize), s.LineHeight(theme.BodyLineHeight), s.FontFeatures("tnum"), s.MaxLines(chartLabelRows))

func newXAxis(ticks []chart.Tick) *xAxis {
	a := &xAxis{ticks: ticks, step: 1}
	if len(ticks) > 1 {
		a.step = ticks[1].At - ticks[0].At
	}
	return a
}

func (a *xAxis) watch(area ui.Element) {
	size := area.Size()
	a.fit = ui.NewMemoFunc(func() axisFit { return a.layout(size.Get().Width) }, func(x, y axisFit) bool {
		return x.every == y.every && x.height == y.height && slices.Equal(x.labels, y.labels)
	})
}

func (a *xAxis) layout(w float32) axisFit {
	n := len(a.ticks)
	every := max(1, (n+chartLabels-1)/chartLabels)
	if w <= 0 || n == 0 {
		return axisFit{every: every}
	}
	if a.step > 0 {
		every = max(every, int(math.Ceil(float64(chartLabelMin/(a.step*w)))))
	}
	every = min(every, n)
	cell := min(a.step*float32(every)*w, w)
	fit := axisFit{every: every, labels: make([]labelFit, n)}
	var spans [][2]float32
	for i := 0; i < n; i += every {
		spans = append(spans, fit.place(a.ticks[i], i, w, cell, -a.lead, w))
	}
	for k, sp := range spans {
		first, last := k == 0, k == len(spans)-1
		if (first || sp[0] >= spans[k-1][1]+chartLabelGap) && (last || sp[1]+chartLabelGap <= spans[k+1][0]) {
			continue
		}
		i := k * every
		at := a.ticks[i].At * w
		lo, hi := at-cell/2+chartLabelGap/2, at+cell/2-chartLabelGap/2
		if first {
			lo = -a.lead
		}
		if last {
			hi = w
		}
		fit.place(a.ticks[i], i, w, cell, lo, hi)
	}
	return fit
}

func (f *axisFit) place(t chart.Tick, i int, w, cell, lo, hi float32) [2]float32 {
	room := max(min(cell-chartLabelGap, hi-lo), 1)
	l := ui.ShapeText(t.Label, axisFont, room)
	width := min(float32(math.Ceil(float64(l.Width)))+1, room)
	at := t.At * w
	center := max(lo+width/2, min(at, hi-width/2))
	f.labels[i] = labelFit{width: width, shift: center - at}
	f.height = max(f.height, l.Height)
	return [2]float32{center - width/2, center + width/2}
}

func (a *xAxis) shown() []chart.Tick {
	every := a.fit.Get().every
	var out []chart.Tick
	for i := 0; i < len(a.ticks); i += every {
		out = append(out, a.ticks[i])
	}
	return out
}

func (a *xAxis) label(tk theme.Tokens, t chart.Tick) {
	i := int(t.Value)
	ui.Text(t.Label).Style(axisFont, s.TextColor(tk.TextMuted), s.TextAlign(s.Center),
		s.Width(func() s.Length {
			if l := a.labelFit(i); l.width > 0 {
				return s.Px(l.width)
			}
			return s.MaxContent
		}),
		s.MinHeight(func() float32 { return a.fit.Get().height }),
		s.X(func() float32 { return a.labelFit(i).shift }))
}

func (a *xAxis) labelFit(i int) labelFit {
	if labels := a.fit.Get().labels; i >= 0 && i < len(labels) {
		return labels[i]
	}
	return labelFit{}
}

func (a *xAxis) axes(tk theme.Tokens, left []chart.Tick) chart.Axes {
	for _, t := range left {
		a.lead = max(a.lead, ui.ShapeText(t.Label, axisFont, 0).Width+chartAxisGap)
	}
	return chart.Axes{
		Gap: chartAxisGap,
		Ticks: func(side chart.Side) []chart.Tick {
			switch side {
			case chart.Left:
				return left
			case chart.Bottom:
				return a.shown()
			}
			return nil
		},
		Label: func(side chart.Side, t chart.Tick) {
			if side == chart.Bottom {
				a.label(tk, t)
				return
			}
			axisLabel(tk)(side, t)
		},
	}
}

func axisLabel(tk theme.Tokens) func(chart.Side, chart.Tick) {
	return func(_ chart.Side, t chart.Tick) {
		ui.Text(t.Label).Style(s.NoWrap(true), s.FontSize(chartAxisSize), s.TextColor(tk.TextMuted), s.FontFeatures("tnum"))
	}
}

func gridLines(tk theme.Tokens, area ui.Element, ticks []chart.Tick) {
	area.Draw(func(p *ui.Painter, r ui.Rect) {
		for _, t := range ticks {
			y := chart.Y(r, t.At)
			p.Line(r.X, y, r.X+r.W, y, chartRuleWidth, tk.BorderSubtle)
		}
	})
}

func labelRange(labels []string) string {
	first, last := labels[0], labels[len(labels)-1]
	if first == last {
		return first
	}
	return first + " – " + last
}

func chartReadout(tk theme.Tokens, sel *ui.Signal[int], idle string, describe func(i int) string) {
	ui.Text(func() string {
		if i := sel.Get(); i >= 0 {
			return describe(i)
		}
		return idle
	}).Style(s.FontSize(blockNoteSize), s.TextColor(tk.TextSecondary), s.FontFeatures("tnum"), s.MinHeight(readoutHeight))
}

func barChart(tk theme.Tokens, b uiblock.Block) {
	series := b.Series[0]
	x := chart.NewBand(b.Labels...).Padding(chartBarInner, chartBarOuter)
	y := valueScale(b, true)
	ticks := y.Ticks(chartTicks)
	xs := make([]float32, len(b.Labels))
	for i := range xs {
		xs[i] = x.At(i)
	}
	describe := func(i int) string { return b.Labels[i] + ": " + chartValue(series.Values[i], b.Unit) }
	idle := series.Name
	if idle == "" {
		idle = labelRange(b.Labels)
	}
	sel := ui.NewSignal(-1)
	chartReadout(tk, sel, idle, describe)
	radius := theme.Concentric(theme.RadiusInset, blockPad)
	bottom := newXAxis(x.Ticks())
	chart.Plot(bottom.axes(tk, ticks), func(area ui.Element) {
		bottom.watch(area)
		gridLines(tk, area, ticks)
		for i, v := range series.Values {
			dim := func() bool { at := sel.Get(); return at >= 0 && at != i }
			chart.Rect(x.Band(i), y.Span(0, v)).Style(s.Background(seriesColor(tk, 0)), s.Radius(radius), s.When(dim, s.Opacity(dimOpacity)), fadeOpacity)
		}
		chart.Select(area, chart.Selection{Index: sel, Xs: func() []float32 { return xs }, Label: blockName(b), Describe: describe})
	}).Style(s.Height(chartHeight), s.MinWidth(0))
}

func lineChart(tk theme.Tokens, b uiblock.Block) {
	n := len(b.Labels)
	y := valueScale(b, false)
	ticks := y.Ticks(chartTicks)
	xs := make([]float32, n)
	for i := range xs {
		xs[i] = 0.5
		if n > 1 {
			xs[i] = chartEdge + (1-2*chartEdge)*float32(i)/float32(n-1)
		}
	}
	ys := make([][]float32, len(b.Series))
	for j, sr := range b.Series {
		ys[j] = make([]float32, n)
		for i, v := range sr.Values {
			ys[j][i] = y.At(v)
		}
	}
	bottom := make([]chart.Tick, n)
	for i, l := range b.Labels {
		bottom[i] = chart.Tick{At: xs[i], Value: float64(i), Label: l}
	}
	describe := func(i int) string {
		parts := make([]string, 0, len(b.Series))
		for _, sr := range b.Series {
			parts = append(parts, strings.TrimSpace(sr.Name+" "+chartValue(sr.Values[i], b.Unit)))
		}
		return b.Labels[i] + ": " + strings.Join(parts, " · ")
	}
	if len(b.Series) > 1 || b.Series[0].Name != "" {
		legend(tk, b)
	}
	sel := ui.NewSignal(-1)
	chartReadout(tk, sel, labelRange(b.Labels), describe)
	axis := newXAxis(bottom)
	chart.Plot(axis.axes(tk, ticks), func(area ui.Element) {
		axis.watch(area)
		area.Draw(func(p *ui.Painter, r ui.Rect) {
			for _, t := range ticks {
				at := chart.Y(r, t.At)
				p.Line(r.X, at, r.X+r.W, at, chartRuleWidth, tk.BorderSubtle)
			}
			for j := range b.Series {
				if n == 1 {
					continue
				}
				p.StrokePath(chart.Line(r, xs, ys[j], chart.CurveMonotone), chartLineWidth, seriesColor(tk, j))
			}
		})
		ui.Dynamic(func() {
			i := sel.Get()
			if i < 0 && n > 1 {
				return
			}
			if i >= 0 {
				chart.RuleX(xs[i], chartRuleWidth).Style(s.Background(tk.BorderStrong))
			}
			for j := range b.Series {
				for k := range xs {
					if i >= 0 && k != i || i < 0 && n > 1 {
						continue
					}
					chart.Point(xs[k], ys[j][k], chartPointSize, chartPointSize).Style(s.Radius(theme.RadiusPill), s.Background(seriesColor(tk, j)), s.BorderWidth(2), s.BorderColor(tk.Surface))
				}
			}
		})
		chart.Select(area, chart.Selection{Index: sel, Xs: func() []float32 { return xs }, Label: blockName(b), Describe: describe})
	}).Style(s.Height(chartHeight), s.MinWidth(0))
}

func legend(tk theme.Tokens, b uiblock.Block) {
	ui.Row().Style(s.Wrap(true), s.GapX(legendGapX), s.GapY(legendGapY), s.MinWidth(0)).Children(func() {
		for j, sr := range b.Series {
			name := sr.Name
			if name == "" {
				name = strconv.Itoa(j + 1)
			}
			ui.Row().Style(s.Gap(legendDotGap), s.Align(s.Center), s.MinWidth(0)).Children(func() {
				ui.Box().Style(s.Width(legendDot), s.Height(legendDot), s.NoShrink(true), s.Radius(theme.RadiusPill), s.Background(seriesColor(tk, j)))
				blockNote(tk, name, tk.TextSecondary)
			})
		}
	})
}

func pieChart(tk theme.Tokens, b uiblock.Block) {
	values := b.Series[0].Values
	total := 0.0
	for _, v := range values {
		total += v
	}
	slices := chart.Pie(values, piePad)
	outer := float32(pieSize) / 2
	inner := outer * pieHole
	sel := ui.NewSignal(-1)
	share := func(i int) string {
		return strconv.Itoa(int(math.Round(values[i]/total*100))) + "%"
	}
	ui.Row().Style(s.Wrap(true), s.Gap(pieGap), s.Align(s.Center), s.MinWidth(0)).Children(func() {
		ring := ui.ZStack().Role(ui.RoleImage).Label(blockName(b)).Style(s.Width(pieSize), s.Height(pieSize), s.NoShrink(true))
		ring.Draw(func(p *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			at := sel.Peek()
			for i, sl := range slices {
				c := seriesColor(tk, i)
				if at >= 0 && at != i {
					c = c.Alpha(dimOpacity)
				}
				p.FillPath(chart.Sector(cx, cy, inner, outer, sl), c)
			}
		}).OnPointerMove(func(px, py float32) {
			i, ok := chart.SliceAt(slices, px-outer, py-outer, inner, outer)
			if !ok {
				i = -1
			}
			sel.Set(i)
		}).OnHover(func(in bool) {
			if !in {
				sel.Set(-1)
			}
		})
		ui.Effect(func() {
			sel.Get()
			ring.Repaint()
		})
		ring.Children(func() {
			ui.Column().Style(s.Align(s.Center), s.MaxWidth(inner*2)).Children(func() {
				ui.Text(func() string {
					if i := sel.Get(); i >= 0 {
						return chartValue(values[i], b.Unit)
					}
					return chartValue(total, b.Unit)
				}).Style(s.FontSize(pieTotalSize), s.FontWeight(s.Weight(mediumWeight)), s.TextColor(tk.Foreground), s.FontFeatures("tnum"), s.SingleLine(true))
				blockNote(tk, func() string {
					if i := sel.Get(); i >= 0 {
						return b.Labels[i]
					}
					return locales.UiBlockTotal()
				}, tk.TextMuted).Style(s.SingleLine(true))
			})
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(pieLegendMin), s.Gap(pieLegendGap)).Children(func() {
			for i, l := range b.Labels {
				dim := func() bool { at := sel.Get(); return at >= 0 && at != i }
				ui.Row().Style(s.Gap(legendDotGap), s.Align(s.Center), s.MinWidth(0), s.When(dim, s.Opacity(dimOpacity)), fadeOpacity).
					OnHover(func(in bool) {
						if in {
							sel.Set(i)
						} else if sel.Peek() == i {
							sel.Set(-1)
						}
					}).Children(func() {
					ui.Box().Style(s.Width(legendDot), s.Height(legendDot), s.NoShrink(true), s.Radius(theme.RadiusPill), s.Background(seriesColor(tk, i)))
					ui.Text(l).Style(s.FontSize(bodySize), s.TextColor(tk.Foreground), s.Grow(1), s.MinWidth(0))
					ui.Text(chartValue(values[i], b.Unit)).Style(s.FontSize(bodySize), s.TextColor(tk.Foreground), s.FontFeatures("tnum"), s.NoWrap(true))
					ui.Text(share(i)).Style(s.FontSize(blockNoteSize), s.TextColor(tk.TextMuted), s.FontFeatures("tnum"), s.NoWrap(true), s.MinWidth(32), s.TextAlign(s.End))
				})
			}
		})
	})
}
