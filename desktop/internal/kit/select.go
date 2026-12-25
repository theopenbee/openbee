package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

type SelectOption struct {
	Value, Text string
	Disabled    bool
}

const (
	selectGap           = 12
	selectPaddingX      = 12
	selectChevron       = 16
	selectOffset        = 4
	selectPopupPadding  = 6
	selectViewportPadY  = 2
	selectPopupMaxH     = 320
	selectPopupMaxW     = 384
	selectWindowEdge    = 20
	selectPopupRise     = -6
	selectItemHeight    = 36
	selectItemPadStart  = 11
	selectItemPadEnd    = 34
	selectIndicatorEnd  = 10
	selectItemRadiusCut = 4
)

func Select[O ui.ListValue[SelectOption]](tk theme.Tokens, value *ui.Signal[string], label string, options O, placeholder string) ui.Element {
	c := ui.Current()
	if placeholder == "" {
		placeholder = locales.ArcSelectPlaceholder()
	}
	list := List[SelectOption](options)
	sel := ui.SelectBase(value)
	t := sel.Trigger.Label(label).Style(
		s.MinHeight(theme.ControlMD), s.PaddingX(selectPaddingX), s.Gap(selectGap), s.Justify(s.SpaceBetween),
		s.Align(s.Center), s.Radius(theme.RadiusControl), s.FontSize(bodyFontSize), s.TextColor(tk.Foreground),
		s.Background(tk.Surface), s.BorderWidth(1), s.BorderColor(tk.Border),
		s.Hover(selectActive(tk)), s.Pressed(selectActive(tk)), s.FocusVisible(selectActive(tk)),
		s.When(sel.Open, selectActive(tk)), fastColors,
	)
	chosen := func() (string, bool) {
		v := value.Get()
		for _, o := range list() {
			if o.Value == v {
				return o.Text, true
			}
		}
		if v == "" {
			return placeholder, false
		}
		return "", true
	}
	t.Children(func() {
		ui.Text(func() string {
			text, _ := chosen()
			return text
		}).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0), s.When(func() bool {
			_, picked := chosen()
			return !picked
		}, s.TextColor(tk.TextMuted)))
		ui.Icon(icons.Get("chevron-down")).Style(
			s.Width(selectChevron), s.Height(selectChevron), s.NoShrink(true), s.TextColor(tk.TextMuted),
			s.When(sel.Open, s.Rotate(180)), ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true}),
		)
	})
	popupRadius := theme.Concentric(theme.RadiusPanel, selectPopupPadding)
	itemRadius := theme.Concentric(theme.RadiusControl, selectItemRadiusCut)
	sel.Popup(func(panel ui.Element) {
		floatingPanel(panel, tk, popupRadius).Style(
			s.Padding(selectPopupPadding), s.MaxWidth(func() float32 { return min(selectPopupMaxW, c.Size().Get().Width-selectWindowEdge) }),
			s.MaxHeight(selectPopupMaxH), s.Overflow(s.Clip), appear(durationStandard, selectPopupRise, popoverScale),
		)
		ui.ScrollView().Style(s.Shrink(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Padding(selectViewportPadY, 0, selectViewportPadY, 0)).Children(func() {
				ui.For(list, func(o SelectOption) SelectOption { return o }, func(o SelectOption) {
					if o.Disabled {
						ui.Row().Style(s.MinHeight(selectItemHeight), s.Padding(0, selectItemPadEnd, 0, selectItemPadStart), s.Align(s.Center), s.FontSize(bodyFontSize), s.TextColor(tk.TextMuted)).Children(func() {
							ui.Text(o.Text).Style(s.SingleLine(true), s.MinWidth(0))
						})
						return
					}
					sel.Item(o.Value).Label(o.Text).Style(
						s.MinHeight(selectItemHeight), s.Padding(0, selectItemPadEnd, 0, selectItemPadStart),
						s.Radius(itemRadius), s.FontSize(bodyFontSize), s.TextColor(tk.Foreground),
						s.Background(highlight(tk, false)), s.Focused(s.Background(highlight(tk, true))), instantColors,
					).Children(func() {
						ui.Text(o.Text).Style(s.SingleLine(true), s.MinWidth(0))
						ui.Show(func() bool { return value.Get() == o.Value }, func() {
							ui.Icon(icons.Get("check")).Style(s.Width(selectChevron), s.Height(selectChevron), s.Attach(
								s.AnchorRight, s.AnchorRight), s.Right(selectIndicatorEnd))
						})
					})
				})
			})
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: selectOffset})
	return t
}

func selectActive(tk theme.Tokens) s.Attr {
	return s.Of(s.Background(tk.SurfaceMuted), s.BorderColor(tk.BorderStrong))
}

func highlight(tk theme.Tokens, on bool) s.Color {
	if on {
		return tk.SurfaceMuted
	}
	return tk.SurfaceMuted.Alpha(0)
}
