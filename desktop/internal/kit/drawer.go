package kit

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	drawerSlideTime = 480 * time.Millisecond
	drawerCloseRest = 0.65
	drawerInset     = 12
	squareCorner    = 0
)

var easeDrawer = ui.CubicBezier(0.32, 0.72, 0, 1)

func Drawer[T ui.StringValue](tk theme.Tokens, open *ui.Signal[bool], title T, width float32, body func()) {
	c := ui.Current()
	if width <= 0 {
		width = theme.DrawerMaxWidth
	}
	radius := theme.Concentric(theme.RadiusSurface, drawerInset)
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(tk.DrawerScrim))
		floatingPanel(panel, tk, radius).Style(
			s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0),
			s.Width(func() float32 { return min(width, c.Size().Get().Width) }),
			s.Overflow(s.Clip), s.BorderWidth(1, 0, 1, 1), s.Radius(radius, squareCorner, squareCorner, radius),
			s.Enter(s.TranslatePercent(100, 0)),
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: drawerSlideTime, Ease: easeDrawer}, Pose: true, ExitDuration: -1}),
		).Label(title)
		overlayHeader(tk, title, "", func() {
			closeButton(tk, locales.ArcDrawerClose(), drawerCloseRest).
				Style(s.Margin(closeOffset, 0, 0, 0)).OnClick(func() { open.Set(false) })
		})
		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Padding(dialogPadding), s.FontSize(bodyFontSize)).Children(body)
		})
	})
}
