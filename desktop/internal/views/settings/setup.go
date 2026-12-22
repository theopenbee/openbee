package settings

import (
	"image"
	"image/color"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
	"rsc.io/qr"
)

const (
	setupQRSize        = 240
	setupQuietZone     = 2
	setupVisibleLines  = 6
	setupGap           = 16
	setupCodePadX      = 16
	setupCodePadY      = 20
	setupCodeGap       = 12
	setupStateGap      = 8
	setupStoppedGlyph  = 24
	setupWaitGlyph     = 16
	setupOutputPadX    = 16
	setupOutputPadY    = 12
	setupOutputGap     = 4
	setupReplyGap      = 8
	setupReconnectIcon = 14
)

var qrPalette = color.Palette{color.White, color.Black}

type setupState struct {
	open    *ui.Signal[bool]
	plugin  string
	session *store.SetupSession
	reply   *ui.Signal[string]
	sending *ui.Signal[bool]
	qrURL   string
	qr      *ui.Bitmap
}

func newSetupState() *setupState {
	return &setupState{open: ui.NewSignal(false), reply: ui.NewSignal(""), sending: ui.NewSignal(false)}
}

func (st *setupState) reset(plugin string, open bool) {
	st.plugin = plugin
	st.session = nil
	st.qrURL, st.qr = "", nil
	st.reply.Set("")
	st.sending.Set(false)
	st.open.Set(open)
}

func (st *setupState) code(url string) *ui.Bitmap {
	if st.qrURL != url {
		st.qrURL, st.qr = url, qrBitmap(url)
	}
	return st.qr
}

func qrBitmap(url string) *ui.Bitmap {
	img, err := qrImage(url)
	if err != nil {
		return nil
	}
	return ui.NewBitmap(img).Pixelated()
}

func qrImage(url string) (*image.Paletted, error) {
	code, err := qr.Encode(url, qr.L)
	if err != nil {
		return nil, err
	}
	side := code.Size + 2*setupQuietZone
	img := image.NewPaletted(image.Rect(0, 0, side, side), qrPalette)
	for y := range code.Size {
		for x := range code.Size {
			if code.Black(x, y) {
				img.SetColorIndex(x+setupQuietZone, y+setupQuietZone, 1)
			}
		}
	}
	return img, nil
}

func (d *Page) startSetup(id string) {
	d.setup.reset(id, true)
	d.restartSetup()
}

func (d *Page) restartSetup() {
	st := d.setup
	st.sending.Set(false)
	st.session = d.s.Plugins().StartSetup(st.plugin, func(s *store.SetupSession) {
		if s != st.session || !s.Done || !s.OK {
			return
		}
		d.s.Toast(kit.Toast{Tone: kit.ToneSuccess, Title: locales.PluginsSetupSuccess()})
		st.open.Set(false)
	})
}

func (d *Page) syncSetup() {
	st := d.setup
	if st.session == nil {
		return
	}
	if st.open.Peek() && d.shown && d.section == SectionPlugins && d.pluginID == st.plugin {
		return
	}
	d.s.Plugins().CancelSetup(st.session)
	st.reset("", false)
}

type setupView struct {
	link         string
	output       []string
	starting     bool
	active       bool
	reconnecting bool
	stopped      bool
	stoppedBody  string
}

func (d *Page) setupView() setupView {
	d.s.Track()
	sess := d.setup.session
	if sess == nil {
		sess = &store.SetupSession{}
	}
	failed := sess.Done && !sess.OK
	startFailed := sess.ID == "" && !sess.Starting && sess.Err != ""
	v := setupView{
		link:         model.LatestLink(sess.Lines),
		output:       model.LastOutputLines(sess.Lines, setupVisibleLines),
		starting:     sess.Starting,
		active:       sess.Active,
		reconnecting: sess.Reconnecting,
		stopped:      startFailed || failed || sess.Lost,
	}
	switch {
	case startFailed:
		v.stoppedBody = sess.Err
	case failed:
		v.stoppedBody = locales.PluginsSetupFailed(sess.Err)
	case sess.Lost:
		v.stoppedBody = locales.PluginsSetupLost()
	}
	return v
}

type codeView struct {
	stopped bool
	link    string
}

type outputLine struct {
	index int
	text  string
	last  bool
}

func (d *Page) setupDialog(tk theme.Tokens, title string) {
	st := d.setup
	view := ui.NewMemoFunc(d.setupView, sameDeep)
	active := func() bool { return view.Get().active }
	send := func() {
		text := strings.TrimSpace(st.reply.Peek())
		session := st.session
		if text == "" || session == nil || !session.Active || st.sending.Peek() {
			return
		}
		st.sending.Set(true)
		d.s.Plugins().SendSetupInput(session, text, func(err error) {
			if st.session != session {
				return
			}
			st.sending.Set(false)
			if err != nil {
				d.toastError(err)
				return
			}
			st.reply.Set("")
		})
	}
	kit.Dialog(tk, st.open, kit.DialogOpts{
		Title:       title,
		Description: locales.PluginsSetupScanHint(),
		Footer: func() {
			kit.Button(tk, locales.CommonCancel, kit.ButtonOpts{Variant: kit.Ghost, Size: kit.SizeMD}).OnClick(func() { st.open.Set(false) })
			kit.Button(tk, locales.PluginsSetupAgain, kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeMD, Icon: "refresh-cw",
				Loading: func() bool { return view.Get().starting }}).OnClick(d.restartSetup)
		},
	}, func() {
		ui.Column().Style(s.MinWidth(0), s.Gap(setupGap)).Children(func() {
			setupCode(tk, st, func() codeView { v := view.Get(); return codeView{stopped: v.stopped, link: v.link} })
			lines := ui.NewMemoFunc(func() []outputLine {
				output := view.Get().output
				out := make([]outputLine, len(output))
				for i, line := range output {
					out[i] = outputLine{index: i, text: line, last: i == len(output)-1}
				}
				return out
			}, slices.Equal)
			ui.Show(func() bool { return len(lines.Get()) > 0 }, func() { setupOutput(tk, lines) })
			ui.Show(func() bool { return view.Get().reconnecting }, func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(setupStateGap)).Role(ui.RoleStatus).Children(func() {
					kit.Spinner(tk, setupReconnectIcon).Style(s.TextColor(tk.TextSecondary))
					kit.Shimmer(locales.PluginsSetupReconnecting())
				})
			})
			stopped := func() notice {
				v := view.Get()
				return notice{shown: v.stopped, text: v.stoppedBody}
			}
			ui.DynamicOn(stopped, func(n notice) {
				if n.shown {
					kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: locales.PluginsSetupStoppedTitle(), Body: n.text})
				}
			})
			ui.Row().Style(s.MinWidth(0), s.Align(s.Center), s.Gap(setupReplyGap)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					kit.TextInput(tk, st.reply, locales.PluginsSetupInputLabel(), locales.PluginsSetupInputPlaceholder()).
						OnSubmit(send).Disabled(kit.Not(active))
				})
				blank := func() bool { return strings.TrimSpace(st.reply.Get()) == "" }
				kit.Button(tk, locales.PluginsSetupSend, kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeMD,
					Loading: st.sending.Get, Disabled: kit.Either(kit.Not(active), blank)}).OnClick(send)
			})
		})
	})
}

func setupCode(tk theme.Tokens, st *setupState, view func() codeView) {
	ui.Column().Style(
		s.MinWidth(0), s.Align(s.Center), s.Gap(setupCodeGap), s.Padding(setupCodePadY, setupCodePadX),
		s.Radius(theme.RadiusInset), s.BorderWidth(cardBorder), s.BorderColor(tk.BorderSubtle), s.Background(tk.SurfaceMuted),
	).Children(func() {
		ui.Box().Style(s.Size(setupQRSize), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.DynamicOn(view, func(v codeView) {
				switch {
				case v.stopped:
					ui.Column().Style(s.Align(s.Center), s.Gap(setupStateGap), s.TextColor(tk.TextSecondary)).Children(func() {
						ui.Icon(icons.Get("circle-slash")).Style(s.Size(setupStoppedGlyph))
						ui.Text(locales.PluginsSetupStopped)
					})
				case v.link != "":
					if bmp := st.code(v.link); bmp != nil {
						kit.Tooltip(tk, ui.Image(bmp).Style(s.Size(setupQRSize)).Label(v.link), v.link)
					} else {
						ui.Text(v.link).Style(s.Font(theme.FontMono), s.FontSize(metaSize), s.TextAlign(s.Center)).Selectable()
					}
				default:
					ui.Row().Style(s.Align(s.Center), s.Gap(setupStateGap)).Role(ui.RoleStatus).Children(func() {
						kit.Spinner(tk, setupWaitGlyph).Style(s.TextColor(tk.TextSecondary))
						kit.Shimmer(locales.PluginsSetupWaiting())
					})
				}
			})
		})
		ui.Text(locales.PluginsSetupRefreshHint).Style(s.FontSize(metaSize), s.TextColor(tk.TextSecondary), s.TextAlign(s.Center))
	})
}

func setupOutput(tk theme.Tokens, lines *ui.Memo[[]outputLine]) {
	ui.Column().Style(
		s.MinWidth(0), s.Gap(setupOutputGap), s.Padding(setupOutputPadY, setupOutputPadX), s.Radius(theme.RadiusInset),
		s.BorderWidth(cardBorder), s.BorderColor(tk.BorderSubtle), s.Background(tk.SurfaceMuted),
		s.Font(theme.FontMono), s.FontSize(metaSize), s.TextColor(tk.TextSecondary),
	).Role(ui.RoleStatus).Label(locales.PluginsSetupOutput()).Children(func() {
		ui.For(lines, func(l outputLine) int { return l.index }, func(l outputLine) {
			text := ui.Text(l.text).Style(s.MinWidth(0))
			if l.last {
				text.Style(s.TextColor(tk.Foreground))
			}
		})
	})
}
