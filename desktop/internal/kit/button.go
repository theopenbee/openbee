package kit

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/theme"
)

type Variant int

const (
	Primary Variant = iota
	Secondary
	Ghost
	Danger
)

type Size int

const (
	SizeSM Size = iota
	SizeMD
	SizeLG
)

type ButtonOpts struct {
	Variant  Variant
	Size     Size
	Icon     string
	Loading  func() bool
	Disabled func() bool
	Inert    bool
	Wrap     bool
	Label    string
	Shortcut string
	Reserve  string
	Key      func(ui.KeyEvent) bool
}

const (
	durationFast     = 160 * time.Millisecond
	bodyFontSize     = 14
	smallFontSize    = 12
	mediumWeight     = 500
	buttonGap        = 8
	buttonBorder     = 1
	buttonIconSize   = 16
	iconButtonGlyph  = 18
	buttonSpinPeriod = 700 * time.Millisecond
	primaryHover     = 0.91
	primaryPress     = 0.84
	pressScale       = 0.97
	iconPressScale   = 0.96
)

var (
	easeStandard = ui.CubicBezier(0.22, 1, 0.36, 1)
	fast         = ui.Animation{Duration: durationFast, Ease: easeStandard}
	fastColors   = ui.Animate(&ui.Transition{Animation: fast, Colors: true})
	fastControl  = ui.Animate(&ui.Transition{Animation: fast, Colors: true, Opacity: true, Shadow: true, Pose: true})
	fastOpacity  = ui.Animate(&ui.Transition{Animation: fast, Opacity: true})
	noShadow     = s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.Transparent})
	fillParent   = s.Of(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0))
)

func (z Size) height() float32 {
	switch z {
	case SizeSM:
		return theme.ControlSM
	case SizeLG:
		return theme.ControlLG
	}
	return theme.ControlMD
}

func (z Size) paddingX() float32 {
	switch z {
	case SizeSM:
		return 12
	case SizeLG:
		return 20
	}
	return 16
}

func (z Size) wrapPaddingY() float32 {
	return (z.height()-bodyFontSize*theme.BodyLineHeight)/2 - buttonBorder
}

func variantStyle(tk theme.Tokens, v Variant, squeeze float32) s.Attr {
	press := s.Scale(squeeze)
	switch v {
	case Secondary:
		return s.Of(
			s.Background(tk.Surface), s.TextColor(tk.Foreground), s.BorderColor(tk.Border),
			s.Hover(s.Background(tk.SurfaceMuted), theme.Resting.Constant()),
			s.Pressed(s.Background(tk.SurfaceMuted), noShadow, press),
		)
	case Ghost:
		return s.Of(
			s.Background(tk.SurfaceMuted.Alpha(0)), s.TextColor(tk.TextSecondary), s.BorderColor(s.Transparent),
			s.Hover(s.Background(tk.SurfaceMuted), s.TextColor(tk.Foreground)),
			s.Pressed(s.Background(tk.SurfaceMuted), s.TextColor(tk.Foreground), press),
		)
	case Danger:
		return s.Of(
			s.Background(tk.Surface), s.TextColor(tk.Danger), s.BorderColor(tk.Border),
			s.Hover(s.Background(tk.SurfaceMuted), s.BorderColor(tk.Danger)),
			s.Pressed(s.Background(tk.SurfaceMuted), s.BorderColor(tk.Danger), press),
		)
	}
	return s.Of(
		s.Background(tk.Foreground), s.TextColor(tk.Background), s.BorderColor(tk.Foreground.Alpha(0)),
		s.Hover(s.Opacity(primaryHover), theme.Resting.Constant()),
		s.Pressed(s.Opacity(primaryPress), noShadow, press),
	)
}

func Button[T ui.StringValue](tk theme.Tokens, text T, o ButtonOpts) ui.Element {
	empty := false
	if t, ok := Static(text); ok {
		empty = t == ""
	}
	var b ui.Element
	content := func() {
		if o.Icon != "" {
			ui.Icon(icons.Get(o.Icon)).Style(s.Width(buttonIconSize), s.Height(buttonIconSize), s.NoShrink(true))
		}
		if empty {
			return
		}
		switch {
		case o.Wrap:
			ui.Text(text).Style(s.MinWidth(0))
		case o.Reserve != "":
			read := Str(text)
			reserve := textWidth(o.Reserve)
			ui.Text(text).Style(s.SingleLine(true), s.MinWidth(func() float32 { return max(textWidth(read()), reserve) }))
		default:
			ui.Text(text).Style(s.SingleLine(true))
		}
	}
	if o.Label != "" {
		b = button(tk, o, o.Label, pressScale, content)
	} else {
		b = button(tk, o, text, pressScale, content)
	}
	if o.Wrap {
		b.Style(s.PaddingY(o.Size.wrapPaddingY()))
	}
	return b.Style(s.PaddingX(o.Size.paddingX()))
}

func IconButton(tk theme.Tokens, icon, label string, o ButtonOpts) ui.Element {
	h := o.Size.height()
	b := button(tk, o, label, iconPressScale, func() {
		ui.Icon(icons.Get(icon)).Style(s.Width(iconButtonGlyph), s.Height(iconButtonGlyph))
	})
	tip := label
	if o.Shortcut != "" {
		tip += " " + o.Shortcut
	}
	return Tooltip(tk, b.Style(s.Width(h), s.Height(h)), tip)
}

func button[L ui.StringValue](tk theme.Tokens, o ButtonOpts, label L, squeeze float32, content func()) ui.Element {
	b := ui.ButtonBase().Label(label).Style(
		s.MinHeight(o.Size.height()), s.Gap(buttonGap), s.Radius(theme.RadiusControl), s.FontSize(bodyFontSize),
		s.FontWeight(s.Weight(mediumWeight)), s.BorderWidth(buttonBorder),
		variantStyle(tk, o.Variant, squeeze), fastControl,
	)
	if o.Disabled != nil {
		b.Disabled(o.Disabled)
	}
	blocked := func() bool { return o.Inert || isOn(o.Loading) }
	if o.Inert || o.Loading != nil {
		b.Style(s.When(blocked, s.Hover(), s.Pressed()))
	}
	if o.Inert || o.Loading != nil || o.Key != nil {
		swallow := func(ev ui.KeyEvent) bool {
			if o.Key != nil && o.Key(ev) {
				return true
			}
			return blocked() && activation(ev)
		}
		b.OnKey(swallow).OnKeyUp(func(ev ui.KeyEvent) bool { return blocked() && activation(ev) })
	}
	return b.Children(func() {
		row := ui.Row().Style(s.Gap(buttonGap), s.Align(s.Center), s.Justify(s.Center))
		if o.Loading != nil {
			row.Style(s.Opacity(func() float32 {
				if o.Loading() {
					return 0
				}
				return 1
			}), fastOpacity)
		}
		if o.Wrap {
			row.Style(s.MinWidth(0))
		}
		row.Children(content)
		if o.Loading != nil {
			ui.Show(o.Loading, func() {
				spin(buttonIconSize, buttonSpinPeriod).Style(s.Attach(s.AnchorCenter, s.AnchorCenter))
			})
		}
		if o.Inert {
			shield(b)
		} else if o.Loading != nil {
			ui.Show(o.Loading, func() { shield(b) })
		}
	})
}

func shield(b ui.Element) {
	ui.Box().Role(ui.RoleNone).Style(fillParent).OnPress(func(down bool) {
		if down {
			b.Focus()
		}
	})
}

func activation(ev ui.KeyEvent) bool {
	return ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace)
}

func quietButton(tk theme.Tokens, icon, label string, box, glyph, radius float32) ui.Element {
	return quiet(tk, ui.ButtonBase(), icon, label, box, glyph, radius)
}

func quietStyle(tk theme.Tokens, box, radius float32) s.Attr {
	return s.Of(
		s.Width(box), s.Height(box), s.Radius(radius),
		s.Background(tk.SurfaceMuted.Alpha(0)), s.TextColor(tk.TextMuted),
		s.Hover(s.Background(tk.SurfaceMuted), s.TextColor(tk.Foreground)),
		s.Pressed(s.Background(tk.SurfaceMuted), s.TextColor(tk.Foreground), s.Scale(iconPressScale)),
		fastControl,
	)
}

func quiet[L ui.StringValue](tk theme.Tokens, b ui.Element, icon string, label L, box, glyph, radius float32) ui.Element {
	return b.Label(label).Style(quietStyle(tk, box, radius)).Children(func() {
		ui.Icon(icons.Get(icon)).Style(s.Width(glyph), s.Height(glyph))
	})
}
