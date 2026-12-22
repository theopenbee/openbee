package settings

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	sidebarBorder   = 1
	sidebarPad      = 12
	sidebarTopGap   = 8
	navGap          = 2
	navStripPadX    = 16
	navStripPadY    = 12
	navStripGap     = 4
	navItemHeight   = 36
	navItemPadX     = 12
	navItemGap      = 12
	navItemSize     = 14
	navIconSize     = 16
	headerPadNarrow = 12
	headerPadWide   = 20
	headerGap       = 12
	headerBackBox   = 40
	headerBackGlyph = 20
	headerTitleSize = 16
	navFadeTime     = 150 * time.Millisecond
)

var (
	navFade   = ui.Animation{Duration: navFadeTime, Ease: ui.CubicBezier(0.22, 1, 0.36, 1)}
	navColors = ui.Animate(&ui.Transition{Animation: navFade, Colors: true})
)

func navLook(tk theme.Tokens) s.Attr {
	hover := s.Of(s.Background(tk.SurfaceMuted), s.TextColor(tk.Foreground))
	return s.Of(s.Background(tk.SurfaceMuted.Alpha(0)), s.TextColor(tk.TextSecondary), s.Hover(hover), s.Pressed(hover), navColors)
}

func navActive(tk theme.Tokens) s.Attr {
	on := s.Of(s.Background(tk.AccentSubtle), s.TextColor(tk.Foreground))
	return s.Of(on, s.Hover(on), s.Pressed(on))
}

func (d *Page) sidebar(tk theme.Tokens, active func() string) {
	c := ui.Current()
	bar := c.TitleBar()
	ui.Column().Style(s.Width(theme.SidebarWidth), s.NoShrink(true), s.BorderColor(tk.Border), s.BorderWidth(0, sidebarBorder, 0, 0)).Children(func() {
		top := func() s.Edges {
			return s.Pad(max(sidebarPad, bar.Get().Height+sidebarTopGap), sidebarPad, sidebarPad, sidebarPad)
		}
		ui.Column().Style(s.NoShrink(true), s.Padding(top)).DragWindow().Children(func() {
			d.sidebarItem(tk, "arrow-left", locales.NavBackToChat, nil, true).OnClick(d.leave)
		})
		ui.Column().Style(s.Padding(0, sidebarPad, sidebarPad, sidebarPad), s.Gap(navGap)).Children(func() {
			for _, sec := range sections {
				d.navItem(tk, sec, active, true)
			}
		})
	})
}

func (d *Page) nav(tk theme.Tokens, active func() string) {
	ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Padding(navStripPadY, navStripPadX), s.Gap(navStripGap), s.NoShrink(true), s.BorderColor(tk.BorderSubtle), s.BorderWidth(0, 0, 1, 0)).Children(func() {
		for _, sec := range sections {
			d.navItem(tk, sec, active, false)
		}
	})
}

func (d *Page) navItem(tk theme.Tokens, sec section, active func() string, wide bool) {
	on := func() bool { return active() == sec.id }
	b := d.sidebarItem(tk, sec.icon, sec.nav, on, wide).OnClick(func() { d.choose(sec.id) })
	if wide {
		return
	}
	ui.Watch(on, func(shown, _ bool) {
		if shown && d.revealed != sec.id {
			d.revealed = sec.id
			b.ScrollIntoView(ui.ScrollIntoViewOptions{})
		}
	})
}

func (d *Page) sidebarItem(tk theme.Tokens, icon string, label func() string, active func() bool, wide bool) ui.Element {
	b := ui.ButtonBase().Label(label).Role(ui.RoleLink).Style(
		s.Height(navItemHeight), s.PaddingX(navItemPadX), s.Gap(navItemGap), s.Justify(s.Start), s.Align(s.Center),
		s.Radius(theme.RadiusControl), s.FontSize(navItemSize), navLook(tk),
	)
	if active != nil {
		b.Style(s.When(active, navActive(tk)))
	}
	if wide {
		b.Style(s.MinWidth(0))
	} else {
		b.Style(s.NoShrink(true))
	}
	return b.Children(func() {
		glyph := ui.Icon(icons.Get(icon)).Style(s.Width(navIconSize), s.Height(navIconSize), s.NoShrink(true))
		if active != nil {
			glyph.Style(s.When(active, s.TextColor(tk.AccentStrong)))
		}
		ui.Text(label).Style(s.SingleLine(true), s.MinWidth(0))
	})
}

func (d *Page) header(tk theme.Tokens, active func() string) {
	c := ui.Current()
	bar := c.TitleBar()
	start := func() float32 {
		if d.wide() {
			return headerPadWide
		}
		return max(headerPadNarrow, bar.Get().Left)
	}
	end := func() float32 {
		if d.wide() {
			return headerPadWide
		}
		return headerPadNarrow
	}
	ui.Row().Style(s.Height(theme.HeaderHeight), s.NoShrink(true), s.Align(s.Center), s.Gap(headerGap), s.PaddingStart(start), s.PaddingEnd(end), s.BorderColor(tk.Border), s.BorderWidth(0, 0, 1, 0)).DragWindow().Children(func() {
		ui.Show(func() bool { return !d.wide() }, func() { d.headerBack(tk) })
		ui.Text(func() string { return current(active()).title() }).Style(s.FontSize(headerTitleSize), s.FontWeight(s.Weight(mediumWeight)), s.SingleLine(true), s.MinWidth(0)).
			Role(ui.RoleHeading).Level(1)
	})
}

func (d *Page) headerBack(tk theme.Tokens) {
	ui.ButtonBase().Label(locales.NavBackToChat).Style(
		s.Width(headerBackBox), s.Height(headerBackBox), s.NoShrink(true), s.Radius(theme.RadiusControl), navLook(tk),
	).OnClick(d.leave).Children(func() {
		ui.Icon(icons.Get("chevron-left")).Style(s.Width(headerBackGlyph), s.Height(headerBackGlyph))
	})
}
