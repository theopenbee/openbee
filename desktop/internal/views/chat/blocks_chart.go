package chat

import (
	"math"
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

func thinTicks(ticks []chart.Tick) []chart.Tick {
	if len(ticks) <= chartLabels {
		return ticks
	}
	every := (len(ticks) + chartLabels - 1) / chartLabels
	var out []chart.Tick
	for i, t := range ticks {
		if i%every == 0 {
			out = append(out, t)
		}
	}
	return out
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
	chart.Plot(chart.Axes{Left: ticks, Bottom: thinTicks(x.Ticks()), Gap: chartAxisGap, Label: axisLabel(tk)}, func(area ui.Element) {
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
		bottom[i] = chart.Tick{At: xs[i], Label: l}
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
	chart.Plot(chart.Axes{Left: ticks, Bottom: thinTicks(bottom), Gap: chartAxisGap, Label: axisLabel(tk)}, func(area ui.Element) {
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
