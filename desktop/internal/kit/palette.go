package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	paletteWidth       = 576
	paletteTopShare    = 0.12
	paletteRise        = 6
	paletteSearchMinH  = 54
	paletteSearchPadX  = 14
	paletteSearchPadY  = 8
	paletteSearchGap   = 10
	paletteSearchGlyph = 18
	paletteListMax     = 342
	paletteListPadX    = 8
	paletteListPadY    = 6
	paletteGroupGap    = 6
	paletteHeadingPadX = 10
	paletteHeadingTop  = 8
	paletteHeadingEnd  = 4
	paletteRowHeight   = 38
	paletteRowPadX     = 10
	paletteRowGap      = 10
	paletteGlyph       = 16
	paletteCopyGap     = 8
	paletteChipHeight  = 24
	paletteChipPadX    = 6
	paletteEmptyPadTop = 26
	paletteEmptyPadEnd = 28
	paletteEmptyGap    = 4
	paletteEmptyGlyph  = 20
	paletteEmptyBox    = 32
	paletteEmptyIcon   = 5
)

type PaletteItem struct {
	ID          string
	Label       string
	Description string
	Group       string
	Icon        string
	Glyph       *ui.SVG
	Logo        bool
	Keywords    []string
	Keys        []string
}

type PaletteOpts struct {
	Label       string
	Placeholder string
	Keys        []string
	OnPanel     func(panel ui.Element)
}

type paletteGroup struct {
	name  string
	items []PaletteItem
}

func PaletteResults(items []PaletteItem, query string) []PaletteItem {
	search := make([]model.Searchable, len(items))
	for i, it := range items {
		search[i] = model.Searchable{Label: it.Label, Description: it.Description, Keywords: it.Keywords}
	}
	var groups []paletteGroup
	for _, i := range model.RankSearch(search, query) {
		it := items[i]
		at := -1
		for g := range groups {
			if groups[g].name == it.Group {
				at = g
				break
			}
		}
		if at < 0 {
			groups = append(groups, paletteGroup{name: it.Group})
			at = len(groups) - 1
		}
		groups[at].items = append(groups[at].items, it)
	}
	var out []PaletteItem
	for _, g := range groups {
		out = append(out, g.items...)
	}
	return out
}

func CommandPalette(tk theme.Tokens, open *ui.Signal[bool], items func() []PaletteItem, o PaletteOpts, choose func(PaletteItem)) {
	c := ui.Current()
	pick := func(it PaletteItem) {
		open.Set(false)
		choose(it)
	}
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		query := ui.NewSignal("")
		active := ui.NewSignal(0)
		ui.Watch(query.Get, func(string, string) { active.Set(0) })
		results := ui.NewMemoFunc(func() []PaletteItem { return PaletteResults(items(), query.Get()) }, nil)
		current := func() int { return min(active.Get(), max(len(results.Get())-1, 0)) }
		var rows []ui.Element
		nav := paletteNav{results: results, active: active, current: current, rows: &rows, pick: pick}
		backdrop.Style(s.Background(tk.Scrim), s.Justify(s.Start), s.PaddingTop(func() float32 {
			return c.TitleBar().Get().Height + c.Size().Get().Height*paletteTopShare
		}))
		floatingPanel(panel, tk, theme.RadiusPanel).Label(o.Label).Style(
			s.Width(func() float32 { return min(paletteWidth, c.Size().Get().Width-2*dialogInset) }),
			s.MaxHeight(func() float32 { return c.Size().Get().Height - c.TitleBar().Get().Height - 2*dialogInset }),
			s.Overflow(s.Clip), appear(durationFast, paletteRise, popoverScale),
		)
		if o.OnPanel != nil {
			o.OnPanel(panel)
		}
		paletteSearch(tk, open, query, o, nav)
		ui.Dynamic(func() {
			list := results.Get()
			if len(list) == 0 {
				rows = nil
				paletteEmpty(tk, query.Peek())
				return
			}
			rows = make([]ui.Element, len(list))
			ui.ScrollView().Style(s.MaxHeight(paletteListMax), s.Shrink(1), s.MinHeight(0), s.Padding(paletteListPadY, paletteListPadX)).Role(ui.RoleList).Children(func() {
				group := ""
				for i, it := range list {
					if i == 0 || it.Group != group {
						group = it.Group
						heading := ui.Text(group).Style(s.FontSize(smallFontSize), s.FontWeight(s.Weight(mediumWeight)), s.TextColor(tk.TextMuted), s.Padding(paletteHeadingTop, paletteHeadingPadX, paletteHeadingEnd, paletteHeadingPadX)).Role(ui.RoleHeading).Level(3)
						if i > 0 {
							heading.Style(s.Margin(paletteGroupGap, 0, 0, 0))
						}
					}
					rows[i] = paletteRow(tk, func() bool { return current() == i }, it, pick)
				}
			})
		})
	})
}

type paletteNav struct {
	results *ui.Memo[[]PaletteItem]
	active  *ui.Signal[int]
	current func() int
	rows    *[]ui.Element
	pick    func(PaletteItem)
}

func (n paletteNav) move(to int) {
	list := n.results.Peek()
	at := min(max(to, 0), max(len(list)-1, 0))
	n.active.Set(at)
	if rows := *n.rows; at < len(rows) {
		rows[at].ScrollIntoView(ui.ScrollIntoViewOptions{})
	}
}

func paletteSearch(tk theme.Tokens, open *ui.Signal[bool], query *ui.Signal[string], o PaletteOpts, nav paletteNav) {
	row := ui.Row().Style(
		s.NoShrink(true), s.MinHeight(paletteSearchMinH), s.Align(s.Center), s.Gap(paletteSearchGap),
		s.Padding(paletteSearchPadY, paletteSearchPadX), s.BorderColor(tk.BorderSubtle), s.BorderWidth(0, 0, 1, 0),
		s.Background(tk.SurfaceMuted.Alpha(0)), s.FocusWithin(s.Background(tk.SurfaceMuted)), fastColors,
	)
	row.Children(func() {
		ui.Icon(icons.Get("search")).Style(s.Width(paletteSearchGlyph), s.Height(paletteSearchGlyph), s.NoShrink(true), s.TextColor(tk.TextMuted))
		ui.TextInputBase(query).Placeholder(o.Placeholder).
			OnTextKey(func(k ui.TextKey) bool { return paletteKey(nav, k) }).Label(o.Label).
			Style(s.FontSize(bodyFontSize), s.Grow(1), s.MinWidth(0), s.AlignSelf(s.Stretch)).FocusRing(false).AutoFocus()
		ui.Show(func() bool { return query.Get() != "" }, func() {
			clearSearch(tk).OnClick(func() { query.Set("") })
		})
		paletteChip(tk, locales.ArcCommandPaletteClose(), "Esc").OnClick(func() { open.Set(false) })
		if len(o.Keys) > 0 {
			Keys(tk, o.Keys)
		}
	})
}

func paletteKey(nav paletteNav, k ui.TextKey) bool {
	if k.Mods != 0 {
		return false
	}
	switch k.Key {
	case ui.KeyDown:
		nav.move(nav.active.Peek() + 1)
	case ui.KeyUp:
		nav.move(nav.active.Peek() - 1)
	case ui.KeyEnter:
		if list := nav.results.Peek(); len(list) > 0 {
			nav.pick(list[ui.Untrack(nav.current)])
		}
	case ui.KeyEscape:
		if k.Text() == "" {
			return false
		}
		k.SetText("")
	default:
		return false
	}
	return true
}

func paletteChip(tk theme.Tokens, label, text string) ui.Element {
	return ui.ButtonBase().Label(label).Style(
		s.Height(paletteChipHeight), s.Padding(0, paletteChipPadX, 0, paletteChipPadX), s.NoShrink(true),
		s.Radius(theme.Concentric(theme.RadiusInset, keyCapInset)),
		s.Background(tk.Surface.Alpha(0)), s.BorderWidth(1), s.BorderColor(tk.BorderSubtle), s.TextColor(tk.TextMuted),
		s.Hover(s.Background(tk.Surface), s.TextColor(tk.Foreground)), s.Pressed(s.Background(tk.Surface), s.TextColor(tk.Foreground)),
		fastColors,
	).KeepFocus().Children(func() {
		ui.Text(text).Style(s.FontSize(smallFontSize), s.FontWeight(s.Weight(mediumWeight)), s.LineHeight(1), s.SingleLine(true))
	})
}

func paletteRow(tk theme.Tokens, active func() bool, it PaletteItem, pick func(PaletteItem)) ui.Element {
	b := ui.ButtonBase().Label(it.Label).Selected(active).KeepFocus().Style(
		s.Height(paletteRowHeight), s.NoShrink(true), s.Padding(0, paletteRowPadX), s.Gap(paletteRowGap), s.Align(s.Center),
		s.Justify(s.Start), s.Radius(theme.Concentric(theme.RadiusPanel, paletteListPadX+paletteRowPadX)), s.Cursor(s.CursorPointer),
		s.Background(tk.SurfaceMuted.Alpha(0)), s.Hover(s.Background(tk.SurfaceMuted)), s.Pressed(s.Background(tk.SurfaceMuted)),
		s.When(active, s.Background(tk.SurfaceMuted)), fastColors,
	)
	if it.Description != "" {
		b.Description(it.Description)
	}
	icon := it.Glyph
	if icon == nil && it.Icon != "" {
		icon = icons.Get(it.Icon)
	}
	return b.OnClick(func() { pick(it) }).Children(func() {
		switch {
		case it.Logo:
			ui.Image(func() ui.ImageSource { return icons.LogoMarkSmall(theme.Now()) }).Style(s.Width(paletteGlyph), s.Height(paletteGlyph), s.NoShrink(true))
		case icon != nil:
			ui.Icon(icon).Style(s.Width(paletteGlyph), s.Height(paletteGlyph), s.NoShrink(true), s.TextColor(tk.TextMuted), s.When(active, s.TextColor(tk.Foreground)), fastColors)
		}
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(paletteCopyGap), s.Align(s.Baseline)).Children(func() {
			ui.Text(it.Label).Style(s.FontSize(bodyFontSize), s.TextColor(tk.Foreground), s.SingleLine(true), s.NoShrink(true), s.MaxWidth(s.Percent(100)))
			if it.Description != "" {
				ui.Text(it.Description).Style(s.FontSize(smallFontSize), s.TextColor(tk.TextSecondary), s.SingleLine(true), s.MinWidth(0), s.Shrink(1))
			}
		})
		if len(it.Keys) > 0 {
			Keys(tk, it.Keys)
		}
	})
}

func paletteEmpty(tk theme.Tokens, query string) {
	ui.Column().Style(s.Align(s.Center), s.Gap(paletteEmptyGap), s.Padding(paletteEmptyPadTop, paletteRowPadX, paletteEmptyPadEnd, paletteRowPadX)).
		Role(ui.RoleStatus).Children(func() {
		ui.Box().Style(s.Width(paletteEmptyBox), s.Height(paletteEmptyBox), s.Align(s.Center), s.Justify(s.Center), s.Margin(0, 0, paletteEmptyIcon, 0)).Children(func() {
			ui.Icon(icons.Get("search")).Style(s.Width(paletteEmptyGlyph), s.Height(paletteEmptyGlyph), s.TextColor(tk.TextMuted))
		})
		ui.Text(locales.ArcCommandPaletteEmpty(query)).Style(s.FontSize(bodyFontSize), s.FontWeight(s.Weight(mediumWeight)), s.SingleLine(true), s.MaxWidth(s.Percent(100)))
		ui.Text(locales.ArcCommandPaletteEmptyHint()).Style(s.FontSize(smallFontSize), s.TextColor(tk.TextSecondary))
	})
}
