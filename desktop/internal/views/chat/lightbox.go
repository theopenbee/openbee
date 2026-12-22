package chat

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	lightboxScrim     = 0.9
	lightboxFade      = 240 * time.Millisecond
	lightboxScale     = 0.98
	lightboxBarPad    = 16
	lightboxBarGap    = 12
	lightboxZoomGap   = 4
	lightboxBottom    = 32
	lightboxPadNarrow = 16
	lightboxPadWide   = 48
	lightboxSpinner   = 24
	lightboxDragSlop  = 4
	lightboxBorder    = 1
	zoomLabelWidth    = 56
	viewerBarHeight   = float32(theme.ControlMD + 2*lightboxBarPad)
)

var viewerMotion = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: lightboxFade, Ease: easeEnter}, Opacity: true, Pose: true, ExitDuration: -1})

type lightboxState struct {
	open     *ui.Signal[bool]
	name     *ui.Signal[string]
	zoom     *ui.Signal[float32]
	dragging *ui.Signal[bool]
	stage    *ui.Memo[zoomStage]
	scroll   *ui.ScrollState
	want     *[2]float32
	press    *lightboxPress
}

type lightboxPress struct {
	x, y, sx, sy float32
	image, moved bool
}

func newLightboxState() *lightboxState {
	return &lightboxState{open: ui.NewSignal(false), name: ui.NewSignal(""), zoom: ui.NewSignal(float32(0)), dragging: ui.NewSignal(false), scroll: ui.NewScrollState()}
}

func (v *View) openLightbox(name string) {
	l := v.light
	l.name.Set(name)
	l.zoom.Set(0)
	l.dragging.Set(false)
	l.press = nil
	l.open.Set(true)
}

func (l *lightboxState) geometry() zoomStage {
	if l.stage == nil {
		return zoomStage{}
	}
	return l.stage.Get()
}

func (l *lightboxState) scale() float32 {
	if z := l.zoom.Get(); z > 0 {
		return z
	}
	return l.geometry().fit()
}

func (l *lightboxState) at() (float32, float32) {
	if l.want != nil {
		return l.want[0], l.want[1]
	}
	return l.scroll.X(), l.scroll.Y()
}

func (l *lightboxState) scrollTo(x, y float32) {
	l.want = &[2]float32{x, y}
	l.scroll.ScrollTo(x, y)
}

func (l *lightboxState) zoomTo(next, px, py float32) {
	st := l.geometry()
	if !st.ready() {
		return
	}
	lo, hi := st.bounds()
	from, to := l.scale(), clampZoom(next, lo, hi)
	if sameZoom(from, to) {
		return
	}
	sx, sy := l.at()
	l.scrollTo(st.rescroll(from, to, px, py, sx, sy))
	if sameZoom(to, st.fit()) {
		to = 0
	}
	l.zoom.Set(to)
}

func (l *lightboxState) zoomCenter(next float32) {
	st := l.geometry()
	l.zoomTo(next, st.w/2, st.h/2)
}

func (l *lightboxState) fit() {
	l.zoomCenter(l.geometry().fit())
}

func (l *lightboxState) step(up bool) {
	st := l.geometry()
	if !st.ready() {
		return
	}
	lo, hi := st.bounds()
	l.zoomCenter(stepZoom(l.scale(), up, lo, hi))
}

func (l *lightboxState) pinch(p ui.Pinch) {
	l.zoomTo(l.scale()*p.Scale, p.X, p.Y)
}

func (l *lightboxState) wheel(ev ui.ScrollEvent) bool {
	if !l.geometry().ready() || ev.Mods&(ui.Ctrl|ui.Super) == 0 {
		return false
	}
	l.zoomTo(l.scale()*wheelZoomFactor(ev.DY, ev.Precise), ev.X, ev.Y)
	return true
}

func (l *lightboxState) pointer(ev ui.PointerEvent) {
	st := l.geometry()
	if !st.ready() {
		return
	}
	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button != 0 {
			return
		}
		scale := l.scale()
		sx, sy := l.at()
		onImage := st.onImage(scale, sx+ev.X, sy+ev.Y)
		if ev.Clicks == 2 && onImage {
			l.zoomTo(toggleZoom(scale, st.fit()), ev.X, ev.Y)
			sx, sy = l.at()
		}
		l.press = &lightboxPress{x: ev.X, y: ev.Y, sx: sx, sy: sy, image: onImage}
	case ui.PointerMove:
		p := l.press
		if p == nil {
			return
		}
		dx, dy := ev.X-p.x, ev.Y-p.y
		if !p.moved && math.Hypot(float64(dx), float64(dy)) < lightboxDragSlop {
			return
		}
		p.moved = true
		l.dragging.Set(true)
		l.scrollTo(st.clampScroll(l.scale(), p.sx-dx, p.sy-dy))
	case ui.PointerRelease, ui.PointerCancel:
		p := l.press
		if p == nil {
			return
		}
		l.press = nil
		l.dragging.Set(false)
		if ev.Kind == ui.PointerRelease && !p.moved && !p.image {
			l.open.Set(false)
		}
	}
}

func (l *lightboxState) percent() string {
	if !l.geometry().ready() {
		return "–"
	}
	return fmt.Sprintf("%d%%", int(math.Round(float64(l.scale()*100))))
}

func (v *View) lightbox(tk theme.Tokens) {
	l := v.light
	ui.DialogBase(l.open, func(backdrop, panel ui.Element) {
		c := ui.Current()
		size := c.Size()
		width := func() float32 { return size.Get().Width }
		name := l.name.Peek()
		shown := displayName(name)
		photo := v.photoState(name, fullSize)
		l.scroll, l.want, l.press = ui.NewScrollState(), nil, nil
		l.stage = ui.NewMemo(func() zoomStage {
			src := photo.Get().src
			if src == nil {
				return zoomStage{}
			}
			iw, ih := sourceSize(src)
			win := size.Get()
			return zoomStage{w: win.Width, h: win.Height - viewerBarHeight, pad: viewerPad(win.Width), bottom: lightboxBottom, border: lightboxBorder, iw: iw, ih: ih}
		})
		scroll := l.scroll
		ui.Watch(func() [2]float32 { return [2]float32{scroll.X(), scroll.Y()} }, func(_, _ [2]float32) {
			if l.scroll == scroll {
				l.want = nil
			}
		})
		ui.OnCleanup(func() {
			l.stage, l.press = nil, nil
		})
		viewerFrame(tk, backdrop, panel, locales.ChatViewImage(shown))
		panel.OnClick(func() { l.open.Set(false) })
		ui.Shortcut(0, ui.KeyEqual, func() { l.step(true) })
		ui.Shortcut(ui.Shift, ui.KeyEqual, func() { l.step(true) })
		ui.Shortcut(0, ui.KeyMinus, func() { l.step(false) })
		ui.Shortcut(0, ui.Key0, l.fit)
		copyable := !hasSVGExtension(name)
		if copyable {
			panel.ObserveInput(v.copyCommands(c, name))
			ui.Shortcut(ui.Cmd, ui.KeyC, func() { v.copyImage(c, name) })
		}
		labels := func() bool { return width() >= theme.BreakTwoPane }
		viewerBar(tk, shown, locales.ChatCloseImage(), func() { l.open.Set(false) }, func() {
			l.zoomControls(tk, func() bool { return width() >= theme.BreakComposer })
			if copyable {
				viewerButton(tk, labels, v.copyAction(c, name))
			}
			viewerButton(tk, labels, v.downloadAction(name))
			viewerButton(tk, labels, plainAction(locales.ChatOpenOriginal(), "external-link", nil, func() { v.openMedia(name) }))
		})
		v.lightboxBody(tk, l, name, photo)
	})
}

func (v *View) downloadAction(name string) viewerAction {
	busy := func() bool {
		v.media.Get()
		return v.downloading(name)
	}
	return plainAction(locales.ChatDownload(), "download", busy, func() { v.downloadMedia(name) })
}

func (l *lightboxState) zoomControls(tk theme.Tokens, wide func() bool) {
	md := kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeMD}
	ui.Show(wide, func() {
		ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(lightboxZoomGap)).Children(func() {
			out := md
			out.Disabled = func() bool {
				st := l.geometry()
				lo, _ := st.bounds()
				return !st.ready() || l.scale() <= lo+zoomEpsilon
			}
			kit.IconButton(tk, "zoom-out", locales.ChatZoomOut(), out).OnClick(func() { l.step(false) })
			ui.Text(l.percent).Style(s.FontFeatures("tnum"), s.TextColor(tk.TextSecondary), s.TextAlign(s.Center), s.Width(zoomLabelWidth), s.SingleLine(true))
			in := md
			in.Disabled = func() bool {
				st := l.geometry()
				_, hi := st.bounds()
				return !st.ready() || l.scale() >= hi-zoomEpsilon
			}
			kit.IconButton(tk, "zoom-in", locales.ChatZoomIn(), in).OnClick(func() { l.step(true) })
		})
	})
	fit := md
	fit.Disabled = func() bool { return !l.geometry().ready() || l.zoom.Get() == 0 }
	kit.IconButton(tk, "scan", locales.ChatZoomFit(), fit).OnClick(l.fit)
}

func viewerFrame(tk theme.Tokens, backdrop, panel ui.Element, label string) {
	size := ui.Current().Size()
	backdrop.Style(theme.LayerText(), s.Background(tk.Background.Alpha(lightboxScrim)))
	panel.Label(label).Style(
		s.Width(func() float32 { return size.Get().Width }),
		s.Height(func() float32 { return size.Get().Height }),
		s.TextColor(tk.Foreground), s.FontSize(bodySize),
		s.Enter(s.Opacity(0), s.Scale(lightboxScale)), viewerMotion,
	)
}

type viewerAction struct {
	text    func() string
	label   string
	reserve string
	icon    func() string
	busy    func() bool
	click   func()
}

func plainAction(text, icon string, busy func() bool, click func()) viewerAction {
	return viewerAction{
		text:  func() string { return text },
		label: text,
		icon:  func() string { return icon },
		busy:  busy,
		click: click,
	}
}

type buttonLook struct {
	labelled bool
	icon     string
}

func viewerButton(tk theme.Tokens, labelled func() bool, a viewerAction) {
	look := func() buttonLook { return buttonLook{labelled: labelled(), icon: a.icon()} }
	ui.DynamicOn(look, func(k buttonLook) {
		opts := kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeMD, Icon: k.icon, Label: a.label, Loading: a.busy, Reserve: a.reserve}
		var b ui.Element
		if k.labelled {
			b = kit.Button(tk, a.text, opts)
		} else {
			b = kit.Button(tk, "", opts)
		}
		b.OnClick(a.click)
	})
}

func viewerBar(tk theme.Tokens, title, closeLabel string, close func(), actions func()) {
	inset := ui.Current().TitleBar()
	bar := ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(lightboxBarGap), s.PaddingY(lightboxBarPad),
		s.PaddingStart(func() float32 { return max(lightboxBarPad, inset.Get().Left) }),
		s.PaddingEnd(func() float32 { return max(lightboxBarPad, inset.Get().Right) }))
	keepOpen(bar).Children(func() {
		ui.Text(title).Style(s.FontWeight(s.Weight(mediumWeight)), s.TextColor(tk.Foreground), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
		actions()
		kit.IconButton(tk, "x", closeLabel, kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeMD}).OnClick(close)
	})
}

func viewerPad(w float32) float32 {
	if w >= theme.BreakComposer {
		return lightboxPadWide
	}
	return lightboxPadNarrow
}

func viewerPadding() func() float32 {
	size := ui.Current().Size()
	return func() float32 { return viewerPad(size.Get().Width) }
}

type stageKind int

const (
	stageLoading stageKind = iota
	stageFailed
	stageShown
	stageEmpty
)

func (v *View) lightboxBody(tk theme.Tokens, l *lightboxState, name string, photo *ui.Memo[photoView]) {
	kind := func() stageKind {
		switch pv := photo.Get(); {
		case pv.failed:
			return stageFailed
		case pv.src == nil:
			return stageLoading
		case !l.stage.Get().ready():
			return stageEmpty
		}
		return stageShown
	}
	pad := viewerPadding()
	ui.DynamicOn(kind, func(k stageKind) {
		switch k {
		case stageShown:
			v.lightboxStage(tk, l, name, photo)
		case stageEmpty:
		default:
			ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Center), s.Justify(s.Center), s.PaddingX(pad), s.PaddingBottom(lightboxBottom)).Children(func() {
				if k == stageFailed {
					ui.Text(locales.FileOpenFailed()).Style(s.TextColor(tk.TextSecondary))
					return
				}
				kit.Spinner(tk, lightboxSpinner)
			})
		}
	})
}

func (v *View) lightboxStage(tk theme.Tokens, l *lightboxState, name string, photo *ui.Memo[photoView]) {
	st := l.stage
	cursor := func() s.CursorShape {
		switch {
		case l.dragging.Get():
			return s.CursorGrabbing
		case st.Get().overflows(l.scale()):
			return s.CursorGrab
		}
		return 0
	}
	content := func() (float32, float32) { return st.Get().content(l.scale()) }
	origin := func() (float32, float32) { return st.Get().origin(l.scale()) }
	outer := func() (float32, float32) { return st.Get().outer(l.scale()) }
	stage := ui.ScrollView().Style(s.Overflow(s.ScrollBoth), s.Grow(1), s.MinHeight(0), s.Cursor(cursor)).
		TrackScroll(l.scroll).OnPinch(l.pinch).OnScroll(l.wheel).OnPointer(l.pointer)
	stage.Children(func() {
		ui.Column().Style(
			s.Width(func() float32 { w, _ := content(); return w }),
			s.Height(func() float32 { _, h := content(); return h }),
			s.PaddingTop(func() float32 { _, y := origin(); return y }),
			s.PaddingLeft(func() float32 { x, _ := origin(); return x }),
			s.Align(s.Start),
		).Children(func() {
			frame := ui.Box().Style(
				s.Width(func() float32 { w, _ := outer(); return w }),
				s.Height(func() float32 { _, h := outer(); return h }),
				s.Radius(theme.RadiusPanel), s.BorderWidth(lightboxBorder), s.BorderColor(tk.Border), s.Background(tk.Surface), s.Overflow(s.Clip), s.NoShrink(true))
			frame.Children(func() {
				ui.Image(func() ui.ImageSource { return photo.Get().src }).Fit(ui.Contain).Label(displayName(name)).Style(
					s.Width(func() float32 { w, _ := outer(); return w - 2*lightboxBorder }),
					s.Height(func() float32 { _, h := outer(); return h - 2*lightboxBorder }),
					s.NoShrink(true))
			})
			theme.WithShadow(frame, theme.Floating)
		})
	})
}

func keepOpen(e ui.Element) ui.Element {
	return e.OnClick(func() {})
}
