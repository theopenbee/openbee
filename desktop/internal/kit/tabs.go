package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/theme"
)

const (
	tabsPadding        = 4
	tabsGap            = 4
	tabMinWidth        = 88
	tabPaddingX        = 12
	compactTabPaddingX = 8
	tabRadiusTrim      = 3
	tabCountGap        = 6
)

type TabItem struct{ Text, Count string }

func Tabs(tk theme.Tokens, selected *ui.Signal[int], label string, items []string) ui.Element {
	return tabs(tk, selected, label, plainTabs(items), tabMinWidth, tabPaddingX)
}

func CompactTabs(tk theme.Tokens, selected *ui.Signal[int], label string, items []string) ui.Element {
	return tabs(tk, selected, label, plainTabs(items), 0, compactTabPaddingX)
}

func CountedTabs(tk theme.Tokens, selected *ui.Signal[int], label string, items []TabItem) ui.Element {
	return tabs(tk, selected, label, items, tabMinWidth, tabPaddingX)
}

func plainTabs(items []string) []TabItem {
	out := make([]TabItem, len(items))
	for i, text := range items {
		out[i] = TabItem{Text: text}
	}
	return out
}

func tabs(tk theme.Tokens, selected *ui.Signal[int], label string, items []TabItem, minWidth, padX float32) ui.Element {
	parts := ui.TabsBase(selected)
	radius := theme.Concentric(theme.RadiusControl, tabRadiusTrim)
	list := parts.List.Label(label).Style(
		s.AlignSelf(s.Start), s.Align(s.Stretch), s.Padding(tabsPadding), s.Gap(tabsGap),
		s.Radius(theme.RadiusControl), s.Background(tk.SurfaceMuted), s.BorderWidth(1), s.BorderColor(tk.Border),
	)
	list.Children(func() {
		thumb := ui.Box().Style(
			s.Position(s.Absolute), s.Radius(radius), s.Background(tk.Surface), s.BorderWidth(1), s.BorderColor(tk.Border),
			theme.Resting.Constant(), thumbSlide,
		)
		tabs := make([]ui.Element, len(items))
		for i, item := range items {
			tab := parts.Tab().Style(
				s.MinWidth(minWidth), s.MinHeight(theme.ControlSM), s.PaddingX(padX), s.Justify(s.Center), s.Radius(radius),
				s.FontSize(bodyFontSize), s.FontWeight(s.Weight(mediumWeight)), s.TextColor(tk.TextMuted),
				s.Hover(s.TextColor(tk.Foreground)), s.Pressed(s.TextColor(tk.Foreground)), s.Checked(s.TextColor(tk.AccentStrong)),
				fastColors,
			)
			tabs[i] = tab
			tab.Children(func() {
				ui.Row().Style(s.Gap(tabCountGap), s.Align(s.Center)).Children(func() {
					ui.Text(item.Text).Style(s.SingleLine(true))
					if item.Count != "" {
						ui.Text(item.Count).Style(s.FontSize(smallFontSize), s.FontFeatures("tnum"), s.TextColor(tk.TextSecondary), s.SingleLine(true))
					}
				})
			})
		}
		placeThumb(thumb, tabs, selected, tabsPadding, tabsGap)
	})
	return list
}
