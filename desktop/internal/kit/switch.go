package kit

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	switchTrackWidth  = 42
	switchTrackHeight = 24
	switchPadding     = 3
	switchThumb       = 18
	switchTravel      = 18
	switchStretch     = 5
	switchLabelGap    = 12
	switchRowGap      = 16
	rowCopyGap        = 2
	checkVisual       = 18
	checkInset        = (theme.ControlMD - checkVisual) / 2
	checkStroke       = 1.75
	checkPressScale   = 0.95
	checkFillFrom     = 0.6
	checkCopyStart    = 1
	checkCopyTop      = (theme.ControlMD - bodyFontSize*theme.BodyLineHeight) / 2
	switchDisabled    = 0.25
)

var (
	switchGlide = ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond}}
	checkPath   = [...]ui.Point{{X: 4.25, Y: 9.25}, {X: 7.25, Y: 12.25}, {X: 13.75, Y: 5.75}}
)

func SwitchRow(tk theme.Tokens, on *ui.Signal[bool], title, description string, disabled func() bool) ui.Element {
	sw := ui.SwitchBase(on).Label(title).Group().Style(style.FontSize(bodyFontSize), style.Align(style.Center))
	if disabled != nil {
		sw.Disabled(disabled)
	}
	if description == "" {
		sw.Style(style.MinHeight(theme.ControlMD), style.Gap(switchLabelGap))
	} else {
		sw.Description(description).Style(style.Justify(style.SpaceBetween), style.Gap(switchRowGap))
	}
	return sw.Children(func() {
		if description == "" {
			switchTrack(tk, on)
			if title != "" {
				ui.Text(title).Style(style.TextColor(tk.Foreground))
			}
			return
		}
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(rowCopyGap)).Children(func() {
			ui.Text(title).Style(style.FontWeight(style.Weight(mediumWeight)), style.TextColor(tk.Foreground))
			ui.Text(description).Style(style.TextColor(tk.TextSecondary))
		})
		switchTrack(tk, on)
	})
}

func Switch(tk theme.Tokens, on *ui.Signal[bool], label string, disabled func() bool) ui.Element {
	sw := ui.SwitchBase(on).Label(label).Group().Style(style.NoShrink(true), style.Disabled(style.Opacity(switchDisabled)))
	if disabled != nil {
		sw.Disabled(disabled)
	}
	return sw.Children(func() { switchTrack(tk, on) })
}

var (
	switchTrackMotion = ui.Animate(&ui.Transition{Animation: standard, Colors: true})
	switchThumbMotion = ui.Animate(&ui.Transition{Animation: switchGlide, Pose: true, Size: true})
)

func switchTrack(tk theme.Tokens, on *ui.Signal[bool]) {
	stretched := style.Width(switchThumb + switchStretch)
	ui.Row().Style(
		style.Width(switchTrackWidth), style.Height(switchTrackHeight), style.NoShrink(true), style.Padding(switchPadding),
		style.Radius(theme.RadiusPill), style.Background(tk.ControlTrack), style.GroupHover(style.Background(tk.ControlTrackHover)),
		style.When(on, style.Background(tk.ControlOn), style.GroupHover(style.Background(tk.ControlOn))), switchTrackMotion,
	).Children(func() {
		ui.Box().Style(
			style.Width(switchThumb), style.Height(switchThumb), style.Radius(theme.RadiusPill), style.Background(tk.ControlThumb),
			theme.Thumb.Constant(), style.GroupPressed(stretched),
			style.When(on, style.Background(tk.ControlThumbOn), style.X(switchTravel), style.GroupPressed(stretched, style.X(switchTravel-switchStretch))),
			switchThumbMotion,
		)
	})
}

var (
	checkPress = ui.Animate(&ui.Transition{Animation: instant, Pose: true, Colors: true})
	checkShow  = ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true, Opacity: true})
)

func CheckboxRow(tk theme.Tokens, on *ui.Signal[bool], title, description string) ui.Element {
	name := title
	if name == "" {
		name = locales.ArcCheckboxLabel()
	}
	b := ui.CheckboxBase(on).Label(name).Group().Style(style.Align(style.Start))
	if description != "" {
		b.Description(description)
	}
	return b.Children(func() {
		ui.Box().Style(style.Width(theme.ControlMD), style.Height(theme.ControlMD), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			radius := theme.Concentric(theme.RadiusControl, checkInset)
			box := ui.Box().Style(
				style.Width(checkVisual), style.Height(checkVisual), style.Radius(radius), style.Background(tk.Surface),
				style.BorderWidth(1), style.BorderColor(tk.BorderStrong), style.GroupHover(style.BorderColor(tk.TextMuted)),
				style.When(on, style.BorderColor(tk.ControlOn), style.GroupHover(style.BorderColor(tk.ControlOn))),
				style.GroupPressed(style.Scale(checkPressScale)), checkPress,
			)
			glyph := tk.ControlThumbOn
			box.Children(func() {
				shown := style.Of(style.Opacity(1), style.Scale(1))
				ui.Box().Style(fillParent, style.Radius(radius), style.Background(tk.ControlOn), style.Opacity(0), style.Scale(checkFillFrom), style.When(on, shown), checkShow)
				ui.Box().Style(fillParent, style.Opacity(0), style.When(on, style.Opacity(1)), checkShow).Draw(func(p *ui.Painter, r ui.Rect) {
					path := new(ui.Path).MoveTo(r.X+checkPath[0].X, r.Y+checkPath[0].Y)
					for _, pt := range checkPath[1:] {
						path.LineTo(r.X+pt.X, r.Y+pt.Y)
					}
					path.Join(ui.RoundJoin).Cap(ui.RoundCap)
					p.StrokePath(path, checkStroke, glyph)
				})
			})
		})
		if title == "" && description == "" {
			return
		}
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(rowCopyGap), style.Padding(checkCopyTop, 0, 0, checkCopyStart)).Children(func() {
			if title != "" {
				ui.Text(title).Style(style.FontSize(bodyFontSize), style.FontWeight(style.Weight(mediumWeight)), style.TextColor(tk.Foreground))
			}
			if description != "" {
				ui.Text(description).Style(style.FontSize(smallFontSize), style.TextColor(tk.TextMuted))
			}
		})
	})
}
