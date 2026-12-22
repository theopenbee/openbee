package chat

import (
	"slices"
	"strings"
	"time"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	tableBorder        = 1
	tableToolbarHeight = 40
	tableToolbarPadX   = 4
	tableToolbarGap    = 4
	tableCellPadX      = 16
	tableCellPadY      = 8
	tableHeaderSize    = 12
	tableWordCap       = 24 * bodySize
	fullscreenPadding  = 16
	fullscreenFade     = 160 * time.Millisecond
	closeGlyph         = "x"
	tableFileBase      = "table"
	tableFileCSV       = "csv"
	tableFileMarkdown  = "md"
)

var (
	inlineCodeRadius = theme.Concentric(theme.RadiusInset, 4)
	measureFont      = s.Of(s.Font(theme.FontStack), s.FontSize(bodySize))
)

type tableData struct {
	align []parser.Align
	rows  [][][]parser.Inline
}

type tableFormat struct {
	label  func() string
	ext    string
	render func(tableData) string
}

var (
	formatMarkdown  = tableFormat{label: locales.TableCopyMarkdown, ext: tableFileMarkdown, render: tableData.markdown}
	formatCSV       = tableFormat{label: locales.TableCopyCsv, ext: tableFileCSV, render: tableData.csv}
	formatTSV       = tableFormat{label: locales.TableCopyTsv, render: tableData.tsv}
	copyFormats     = []tableFormat{formatMarkdown, formatCSV, formatTSV}
	downloadFormats = []tableFormat{formatCSV, formatMarkdown}
)

type tableModal struct {
	open *ui.Signal[bool]
	data *tableData
}

func newTableModal() tableModal {
	return tableModal{open: ui.NewSignal(false), data: &tableData{}}
}

func (tm tableModal) show(data tableData) {
	*tm.data = data
	tm.open.Set(true)
}

type columnWidths struct {
	preferred, least       []float32
	sumPreferred, sumLeast float32
}

type cellPiece struct {
	dest  string
	link  bool
	spans []ui.Span
}

type inlineStyle struct {
	weight              int
	italic, strike      bool
	code, muted, header bool
}

func (v *View) block(d *parser.Document, i int, limit int) bool {
	b := d.Block(i)
	if b.Kind != parser.Table {
		return false
	}
	tk := theme.Adaptive()
	data := tableOf(d, i, true)
	cols := measureColumns(tk, data)
	box := ui.Column().Style(s.AlignSelf(s.Stretch), s.MinWidth(0), s.BorderWidth(tableBorder), s.BorderColor(tk.Border), s.Radius(theme.RadiusInset), s.Background(tk.Surface), s.Overflow(s.Clip))
	size := box.Size()
	fitted := ui.NewMemoFunc(func() []float32 { return cols.fit(size.Get().Width - 2*tableBorder) }, slices.Equal[[]float32])
	box.Children(func() {
		ui.Row().Style(s.MinHeight(tableToolbarHeight), s.Align(s.Center), s.Justify(s.End), s.Gap(tableToolbarGap), s.PaddingX(tableToolbarPadX), s.BorderColor(tk.BorderSubtle), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			v.tableTools(tk, data)
			toolButton(tk, "maximize-2", locales.TableFullscreen()).OnClick(func() {
				v.table.show(data)
			})
		})
		ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.AlignSelf(s.Stretch)).Children(func() { v.tableGrid(tk, data, fitted.Get, limit) })
	})
	return true
}

func (v *View) tableTools(tk theme.Tokens, data tableData) {
	c := ui.Current()
	toolButton(tk, "copy", locales.TableCopy()).Menu(func(m *ui.Menu) {
		for _, f := range copyFormats {
			m.Item(f.label()).OnClick(func() {
				c.Clipboard().SetText(f.render(data))
			})
		}
	})
	toolButton(tk, "download", locales.TableDownload()).Menu(func(m *ui.Menu) {
		for _, f := range downloadFormats {
			m.Item(f.label()).OnClick(func() {
				v.download(tableFileBase+"."+f.ext, []byte(f.render(data)))
			})
		}
	})
}

func (v *View) tableGrid(tk theme.Tokens, t tableData, widths func() []float32, limit int) ui.Element {
	rows := t.rows
	if limit > 0 && len(rows) > limit+1 {
		rows = rows[:limit+1]
	}
	grid := ui.Column().Style(s.NoShrink(true)).Role(ui.RoleTable)
	return grid.Children(func() {
		for r, row := range rows {
			header := r == 0
			look := s.Of(s.BorderWidth(1, 0, 0, 0), s.BorderColor(tk.BorderSubtle))
			if header {
				look = s.Background(tk.SurfaceMuted)
			}
			ui.Row().Style(s.NoShrink(true), s.Align(s.Stretch), look).Role(ui.RoleRow).Children(func() {
				for k := range t.align {
					var in []parser.Inline
					if k < len(row) {
						in = row[k]
					}
					v.tableCell(tk, in, header, t.align[k], func() float32 { return widths()[k] })
				}
			})
		}
	})
}

func (v *View) tableCell(tk theme.Tokens, in []parser.Inline, header bool, align parser.Align, width func() float32) {
	cell := ui.Column().Style(s.Width(width), s.NoShrink(true), s.Padding(tableCellPadY, tableCellPadX))
	if header {
		cell.Role(ui.RoleColumnHeader).Style(s.FontSize(tableHeaderSize), s.FontWeight(s.Weight(mediumWeight)), s.TextColor(tk.TextSecondary))
	} else {
		cell.Role(ui.RoleCell).Style(s.FontFeatures("tnum"))
	}
	cell.Children(func() {
		text := v.richPieces(cellPieces(tk, in, header)).Style(s.AlignSelf(s.Stretch), s.TextAlign(textAlign(align)))
		if header {
			text.Style(s.NoWrap(true))
		}
	})
}

func textAlign(a parser.Align) s.Alignment {
	switch a {
	case parser.AlignCenter:
		return s.Center
	case parser.AlignRight:
		return s.End
	}
	return s.Start
}

func (v *View) richPieces(pieces []cellPiece) ui.Element {
	if len(pieces) == 0 {
		return ui.Text("")
	}
	return ui.RichText(func() {
		for _, p := range pieces {
			run := ui.Spans(p.spans)
			if !p.link {
				continue
			}
			dest := p.dest
			run.Style(s.TextColor(linkColor()), s.Cursor(s.CursorPointer)).Tooltip(dest).OnClick(func() {
				v.showLink(dest)
			})
		}
	})
}

func cellPieces(tk theme.Tokens, in []parser.Inline, header bool) []cellPiece {
	b := pieceBuilder{tk: tk, size: bodySize}
	if header {
		b.size = tableHeaderSize
	}
	b.inlines(in, 0, len(in), inlineStyle{header: header}, "", false)
	return b.pieces
}

type pieceBuilder struct {
	tk     theme.Tokens
	size   float32
	pieces []cellPiece
}

func (b *pieceBuilder) inlines(in []parser.Inline, from, to int, st inlineStyle, dest string, link bool) {
	for k := from; k < to; k = in[k].Next {
		n := &in[k]
		cs := st
		switch n.Kind {
		case parser.Text, parser.HTML:
			b.add(n.Text, st, dest, link)
		case parser.SoftBreak:
			b.add(" ", st, dest, link)
		case parser.LineBreak:
			b.add("\n", st, dest, link)
		case parser.Code, parser.Math:
			cs.code = true
			b.add(n.Text, cs, dest, link)
		case parser.Emphasis:
			cs.italic = true
			b.inlines(in, k+1, n.Next, cs, dest, link)
		case parser.Strong:
			cs.weight = mediumWeight
			b.inlines(in, k+1, n.Next, cs, dest, link)
		case parser.Strikethrough:
			cs.strike = true
			b.inlines(in, k+1, n.Next, cs, dest, link)
		case parser.Link:
			to, inLink := dest, link
			if !inLink {
				to, inLink = n.Dest, true
			}
			b.inlines(in, k+1, n.Next, cs, to, inLink)
		case parser.Image:
			cs.muted = true
			b.add("["+parser.PlainText(in[k+1:n.Next])+"]", cs, dest, link)
		case parser.FootnoteRef:
			b.add("["+n.Text+"]", st, dest, link)
		}
	}
}

func (b *pieceBuilder) add(text string, st inlineStyle, dest string, link bool) {
	if text == "" {
		return
	}
	weight := st.weight
	if st.header {
		weight = max(weight, mediumWeight)
	}
	size := b.size
	var attrs []s.Attr
	if weight > 0 {
		attrs = append(attrs, s.FontWeight(s.Weight(weight)))
	}
	if st.italic {
		attrs = append(attrs, s.Italic(true))
	}
	if st.strike {
		attrs = append(attrs, s.Strikethrough(true))
	}
	if st.code {
		size = b.size * codeSizeEm
		attrs = append(attrs, s.Font(theme.FontMono), s.Background(b.tk.SurfaceMuted), s.Radius(inlineCodeRadius))
	}
	if st.muted {
		attrs = append(attrs, s.TextColor(b.tk.TextMuted))
	}
	attrs = append(attrs, s.FontSize(size))
	sp := ui.Span{Text: text, Style: s.Of(attrs...)}
	if n := len(b.pieces); n == 0 || b.pieces[n-1].link != link || b.pieces[n-1].dest != dest {
		b.pieces = append(b.pieces, cellPiece{dest: dest, link: link})
	}
	last := &b.pieces[len(b.pieces)-1]
	last.spans = append(last.spans, sp)
}

func measureColumns(tk theme.Tokens, t tableData) columnWidths {
	cols := len(t.align)
	w := columnWidths{preferred: make([]float32, cols), least: make([]float32, cols)}
	for r, row := range t.rows {
		for k := 0; k < cols && k < len(row); k++ {
			var spans []ui.Span
			for _, p := range cellPieces(tk, row[k], r == 0) {
				spans = append(spans, p.spans...)
			}
			full := spanWidth(spans)
			least := full
			if r > 0 {
				least = min(longestWord(spans), tableWordCap)
			}
			w.preferred[k] = max(w.preferred[k], full+2*tableCellPadX)
			w.least[k] = max(w.least[k], least+2*tableCellPadX)
		}
	}
	for k := range cols {
		w.least[k] = max(w.least[k], 2*tableCellPadX)
		w.preferred[k] = max(w.preferred[k], w.least[k])
		w.sumPreferred += w.preferred[k]
		w.sumLeast += w.least[k]
	}
	return w
}

func spanWidth(spans []ui.Span) float32 {
	if len(spans) == 0 {
		return 0
	}
	return ui.ShapeRichText(spans, measureFont, 0).Width
}

func (w columnWidths) fit(width float32) []float32 {
	out := make([]float32, len(w.preferred))
	switch {
	case width <= 0:
		copy(out, w.preferred)
	case w.sumLeast >= width:
		copy(out, w.least)
	case w.sumPreferred <= width:
		for k := range out {
			out[k] = w.preferred[k] * width / w.sumPreferred
		}
	default:
		share := (width - w.sumLeast) / (w.sumPreferred - w.sumLeast)
		for k := range out {
			out[k] = w.least[k] + (w.preferred[k]-w.least[k])*share
		}
	}
	return out
}

func longestWord(spans []ui.Span) float32 {
	var widest float32
	for _, sp := range spans {
		for _, word := range words(sp.Text) {
			piece := sp
			piece.Text = word
			widest = max(widest, spanWidth([]ui.Span{piece}))
		}
	}
	return widest
}

func words(s string) []string {
	var out []string
	start := -1
	for i, r := range s {
		switch {
		case unicode.IsSpace(r):
			if start >= 0 {
				out = append(out, s[start:i])
				start = -1
			}
		case unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul):
			if start >= 0 {
				out = append(out, s[start:i])
			}
			out = append(out, string(r))
			start = -1
		case start < 0:
			start = i
		}
	}
	if start >= 0 {
		out = append(out, s[start:])
	}
	return out
}

func tableOf(d *parser.Document, i int, keep bool) tableData {
	t := tableData{align: d.Block(i).Align}
	if keep {
		t.align = slices.Clone(t.align)
	}
	for r := range d.Children(i) {
		var cells [][]parser.Inline
		for cell := range d.Children(r) {
			in := d.Inlines(cell)
			if keep {
				in = slices.Clone(in)
			}
			cells = append(cells, in)
		}
		t.rows = append(t.rows, cells)
	}
	return t
}

func parseTable(src string) tableData {
	d := parser.New(parser.GFM)
	d.Set(src)
	for i := 1; i < d.Len(); i++ {
		if d.Block(i).Kind == parser.Table {
			return tableOf(d, i, true)
		}
	}
	return tableData{}
}

func (t tableData) texts() [][]string {
	out := make([][]string, len(t.rows))
	for r, row := range t.rows {
		out[r] = make([]string, len(t.align))
		for k := range t.align {
			if k < len(row) {
				out[r][k] = strings.TrimSpace(parser.PlainText(row[k]))
			}
		}
	}
	return out
}

func (t tableData) csv() string {
	return joinRows(t.texts(), ",", csvCell)
}

func (t tableData) tsv() string {
	return joinRows(t.texts(), "\t", tsvCell)
}

func (t tableData) markdown() string {
	rows := t.texts()
	if len(rows) == 0 {
		return ""
	}
	rule := make([]string, len(t.align))
	for k := range rule {
		rule[k] = "---"
	}
	lines := []string{markdownRow(rows[0], markdownCell), markdownRow(rule, nil)}
	for _, row := range rows[1:] {
		lines = append(lines, markdownRow(row, markdownCell))
	}
	return strings.Join(lines, "\n")
}

func markdownRow(cells []string, escape func(string) string) string {
	if escape != nil {
		cells = mapCells(cells, escape)
	}
	return "| " + strings.Join(cells, " | ") + " |"
}

func joinRows(rows [][]string, sep string, escape func(string) string) string {
	lines := make([]string, len(rows))
	for r, row := range rows {
		lines[r] = strings.Join(mapCells(row, escape), sep)
	}
	return strings.Join(lines, "\n")
}

func mapCells(cells []string, fn func(string) string) []string {
	out := make([]string, len(cells))
	for k, cell := range cells {
		out[k] = fn(cell)
	}
	return out
}

func csvCell(s string) string {
	switch {
	case strings.Contains(s, `"`):
		return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
	case strings.ContainsAny(s, ",\n"):
		return `"` + s + `"`
	}
	return s
}

var tsvEscapes = strings.NewReplacer("\t", `\t`, "\n", `\n`, "\r", `\r`)

func tsvCell(s string) string {
	return tsvEscapes.Replace(s)
}

var markdownEscapes = strings.NewReplacer(`\`, `\\`, "|", `\|`)

func markdownCell(s string) string {
	return markdownEscapes.Replace(s)
}

func (v *View) tableDialog(tk theme.Tokens) {
	tm := v.table
	ui.DialogBase(tm.open, func(backdrop, panel ui.Element) {
		size := ui.Current().Size()
		data := *tm.data
		backdrop.Style(theme.LayerText(), s.Background(tk.Background))
		fade := ui.Keyframes([]ui.Keyframe{{At: 0, Value: 0}, {At: fullscreenFade, Value: 1, Ease: easeEnter}})
		panel.Label(locales.TableFullscreen()).Style(
			s.Width(func() float32 { return size.Get().Width }),
			s.Height(func() float32 { return size.Get().Height }),
			s.Background(tk.Background), s.TextColor(tk.Foreground), s.FontSize(bodySize), s.LineHeight(bodyLineHeight),
			ui.LiveOpacity(fade),
		)
		ui.Row().Style(s.NoShrink(true), s.Justify(s.End), s.Align(s.Center), s.Gap(tableToolbarGap), s.Padding(fullscreenPadding)).Children(func() {
			v.tableTools(tk, data)
			toolButton(tk, closeGlyph, locales.ArcDialogClose()).OnClick(func() {
				tm.open.Set(false)
			})
		})
		cols := measureColumns(tk, data)
		widths := ui.NewMemoFunc(func() []float32 {
			return cols.fit(size.Get().Width - 2*fullscreenPadding - 2*tableBorder)
		}, slices.Equal[[]float32])
		ui.ScrollView().Style(s.Overflow(s.ScrollBoth), s.Grow(1), s.MinHeight(0), s.Padding(0, fullscreenPadding, fullscreenPadding, fullscreenPadding)).Children(func() {
			v.tableGrid(tk, data, widths.Get, 0).Style(s.BorderWidth(tableBorder), s.BorderColor(tk.Border)).Selectable()
		})
	})
}
