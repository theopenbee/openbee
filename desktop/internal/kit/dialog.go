package kit

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

type DialogOpts struct {
	Title, Description string
	Width              float32
	Height             float32
	Flush              bool
	Locked             func() bool
	Footer             func()
}

const (
	dialogInset       = 16
	dialogPadding     = 24
	dialogHeaderGap   = 20
	dialogTitleSize   = 18
	dialogDescGap     = 8
	dialogFooterGap   = 16
	dialogButtonGap   = 8
	dialogRise        = 8
	dialogScale       = 0.96
	dialogRiseTime    = 400 * time.Millisecond
	closeBox          = 32
	closeGlyph        = 16
	closeOffset       = (dialogTitleSize*theme.BodyLineHeight - closeBox) / 2
	dialogCloseRest   = 0.5
	closePressedScale = 0.96
)

func DialogWidth(width float32) float32 {
	c := ui.Current()
	if width <= 0 {
		width = theme.DialogWidth
	}
	return min(width, c.Size().Get().Width-2*dialogInset)
}

func Dialog(tk theme.Tokens, open *ui.Signal[bool], o DialogOpts, body func()) {
	c := ui.Current()
	maxHeight := func() float32 { return c.Size().Get().Height - c.TitleBar().Get().Height - 2*dialogInset }
	if o.Locked != nil {
		ui.Watch(open.Get, func(shown, _ bool) {
			if !shown && o.Locked() {
				open.Set(true)
			}
		})
	}
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(tk.Scrim), s.PaddingTop(func() float32 { return c.TitleBar().Get().Height }))
		frame := floatingPanel(panel, tk, theme.RadiusSurface).Label(o.Title).Description(o.Description).Style(
			s.Width(func() float32 { return DialogWidth(o.Width) }), s.MaxHeight(maxHeight), s.Overflow(s.Clip),
			s.Enter(s.Opacity(0), s.Y(dialogRise), s.Scale(dialogScale)),
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: dialogRiseTime, Ease: easeEnter}, Opacity: true, Pose: true, ExitDuration: -1}),
		)
		if o.Height > 0 {
			frame.Style(s.Height(func() float32 { return min(o.Height, maxHeight()) }))
		}
		header := func() {
			overlayHeader(tk, o.Title, o.Description, func() {
				close := closeButton(tk, locales.ArcDialogClose(), dialogCloseRest)
				if o.Locked != nil {
					close.Disabled(o.Locked)
				}
				close.Style(s.Margin(closeOffset, 0, closeOffset, 0)).OnClick(func() { open.Set(false) })
			})
		}
		if o.Flush {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				header()
				ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.MinHeight(0), s.FontSize(bodyFontSize)).Children(body)
			})
			return
		}
		ui.ScrollView().Style(s.Shrink(1), s.MinHeight(0)).Children(func() {
			header()
			ui.Column().Style(s.Padding(dialogPadding), s.FontSize(bodyFontSize)).Children(func() {
				if body != nil {
					body()
				}
				if o.Footer != nil {
					footer := ui.Row().Style(s.Justify(s.End), s.Gap(dialogButtonGap))
					if body != nil {
						footer.Style(s.Margin(dialogFooterGap, 0, 0, 0))
					}
					footer.Children(o.Footer)
				}
			})
		})
	})
}

func overlayHeader[T ui.StringValue](tk theme.Tokens, title T, description string, close func()) ui.Element {
	return ui.Row().Style(s.NoShrink(true), s.Align(s.Start), s.Justify(s.SpaceBetween), s.Gap(dialogHeaderGap), s.Padding(dialogPadding), s.BorderColor(tk.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(title).Style(s.FontSize(dialogTitleSize), s.FontWeight(s.Weight(mediumWeight))).Role(ui.RoleHeading).Level(2)
			if description != "" {
				ui.Text(description).Style(s.FontSize(bodyFontSize), s.TextColor(tk.TextSecondary), s.Margin(dialogDescGap, 0, 0, 0))
			}
		})
		close()
	})
}

func closeButton(tk theme.Tokens, label string, rest float32) ui.Element {
	return ui.ButtonBase().Label(label).Style(
		s.Width(closeBox), s.Height(closeBox), s.NoShrink(true), s.Radius(theme.RadiusControl),
		s.Background(tk.SurfaceMuted.Alpha(rest)), s.BorderWidth(1), s.BorderColor(tk.Border), s.TextColor(tk.TextSecondary),
		s.Hover(s.Background(tk.SurfaceMuted), s.TextColor(tk.Foreground)),
		s.Pressed(s.Background(tk.SurfaceMuted), s.TextColor(tk.Foreground), s.Scale(closePressedScale)),
		fastControl,
	).Children(func() {
		ui.Icon(icons.Get("x")).Style(s.Width(closeGlyph), s.Height(closeGlyph))
	})
}
