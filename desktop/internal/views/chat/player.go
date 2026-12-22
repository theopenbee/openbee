package chat

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/egoist/mygo/audio"
	_ "github.com/egoist/mygo/audio/flac"
	_ "github.com/egoist/mygo/audio/mp3"
	_ "github.com/egoist/mygo/audio/vorbis"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/video"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	playerBarPad     = 8
	playerBarGap     = 8
	playerStageGap   = 12
	playerBarMin     = 360
	playerAudioWidth = 512
	playerNoticeW    = 512
	playerIconBox    = 44
	playerIconGlyph  = 20
	playerTimeWidth  = 48
	playerTick       = 250 * time.Millisecond
	playerSeekStep   = 5 * time.Second
	playerNoPicture  = time.Second
	playerLoadLimit  = 30 * time.Second
	playerBorder     = 1
	toggleBorder     = 1
	toggleGlyph      = 18
	togglePress      = 0.96
	toggleFade       = 160 * time.Millisecond
)

type playerStatus int

const (
	playerLoading playerStatus = iota
	playerReady
	playerUnsupported
	playerFailed
)

var (
	playableAudio = map[string]bool{"mp3": true, "wav": true, "ogg": true, "flac": true}
	toggleMotion  = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: toggleFade, Ease: easeStandard}, Colors: true, Opacity: true, Shadow: true, Pose: true})
)

func playerKind(name string) string {
	switch category := fileCategory(name); category {
	case categoryAudio, categoryVideo:
		return category
	}
	return ""
}

type track interface {
	playing() bool
	toggle()
	seek(d time.Duration)
	position() time.Duration
	duration() time.Duration
	muted() bool
	setMuted(m bool)
	failed() error
	close()
}

type videoTrack struct {
	p       *ui.VideoPlayer
	audible bool
}

func newVideoTrack(p *ui.VideoPlayer) *videoTrack {
	p.SetVolume(0)
	return &videoTrack{p: p}
}

func (t *videoTrack) playing() bool           { return t.p.Playing() }
func (t *videoTrack) seek(d time.Duration)    { t.p.Seek(d) }
func (t *videoTrack) position() time.Duration { return t.p.Position() }
func (t *videoTrack) duration() time.Duration { return t.p.Duration() }
func (t *videoTrack) muted() bool             { return t.p.Muted() }
func (t *videoTrack) setMuted(m bool)         { t.p.SetMuted(m) }
func (t *videoTrack) failed() error           { return t.p.Err() }
func (t *videoTrack) close()                  { t.p.Close() }

func (t *videoTrack) toggle() {
	if t.p.Playing() {
		t.p.Pause()
		return
	}
	t.p.Play()
}

func (t *videoTrack) sync() {
	if !t.audible && t.p.Ready() {
		t.audible = true
		t.p.SetVolume(1)
	}
}

type soundTrack struct {
	p     *audio.Player
	quiet bool
}

func (t *soundTrack) playing() bool           { return t.p.Playing() }
func (t *soundTrack) seek(d time.Duration)    { t.p.Seek(d) }
func (t *soundTrack) position() time.Duration { return t.p.Position() }
func (t *soundTrack) duration() time.Duration { return t.p.Duration() }
func (t *soundTrack) muted() bool             { return t.quiet }
func (t *soundTrack) failed() error           { return nil }
func (t *soundTrack) close()                  { t.p.Close() }

func (t *soundTrack) toggle() {
	if t.p.Playing() {
		t.p.Pause()
		return
	}
	t.p.Play()
}

func (t *soundTrack) setMuted(m bool) {
	t.quiet = m
	volume := 1.0
	if m {
		volume = 0
	}
	t.p.SetVolume(volume)
}

func openSound(path string) (*soundTrack, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	audio.SetLatency(audio.LatencyPlayback)
	p, err := audio.OpenStream(f)
	if err != nil {
		f.Close()
		return nil, err
	}
	return &soundTrack{p: p}, nil
}

type playerState struct {
	open     *ui.Signal[bool]
	rev      *ui.Signal[uint64]
	session  uint64
	name     string
	kind     string
	status   playerStatus
	track    track
	video    *videoTrack
	started  time.Time
	after    func(d time.Duration, fn func()) func()
	stopTick func()
}

func newPlayerState() *playerState {
	return &playerState{open: ui.NewSignal(false), rev: ui.NewSignal(uint64(0))}
}

func (p *playerState) changed() {
	p.rev.Update(func(n uint64) uint64 { return n + 1 })
}

func (p *playerState) halt() {
	if p.stopTick != nil {
		p.stopTick()
		p.stopTick = nil
	}
}

func (p *playerState) kick() {
	p.halt()
	p.changed()
	if p.track != nil && p.track.playing() && p.after != nil {
		p.stopTick = p.after(playerTick, p.kick)
	}
}

func (p *playerState) controllable() track {
	p.rev.Get()
	t := p.track
	if t == nil || p.status != playerReady || t.failed() != nil || p.video != nil && !p.video.p.Ready() {
		return nil
	}
	return t
}

func (v *View) openPlayer(name string) {
	v.closePlayer()
	v.playerGen++
	p := v.player
	p.session, p.name, p.kind, p.status = v.playerGen, name, playerKind(name), playerUnsupported
	p.open.Set(true)
	p.changed()
	if p.kind == categoryVideo || playableAudio[extension(name)] {
		v.loadPlayer()
	}
}

func (v *View) loadPlayer() {
	p := v.player
	p.status, p.started = playerLoading, time.Time{}
	p.changed()
	v.playerGen++
	if p.kind == categoryVideo {
		v.streamVideo()
		return
	}
	gen, mediaGen, name := v.playerGen, v.mediaGen, p.name
	current := func() bool { return v.mediaGen == mediaGen && v.playerGen == gen && p.open.Peek() }
	v.s.MediaFile(name, func(localPath string, err error) {
		if !current() {
			return
		}
		if err != nil {
			log.Printf("chat: load %s: %v", name, err)
			p.status = playerFailed
			p.changed()
			return
		}
		v.s.Go(func(context.Context) {
			t, err := openSound(localPath)
			v.s.Post(func() {
				if !current() {
					if t != nil {
						t.close()
					}
					return
				}
				if err == nil {
					t.p.Play()
					v.playerOpened(t, nil)
					return
				}
				v.playerOpened(nil, err)
			})
		})
	})
}

func (v *View) streamVideo() {
	p := v.player
	src, err := v.s.MediaStreamURL(p.name)
	if err != nil {
		v.playbackFailed(err)
		return
	}
	vp, err := v.openVideo(src)
	switch {
	case errors.Is(err, video.ErrUnsupported):
		v.playerOpened(nil, err)
	case err != nil:
		v.playbackFailed(err)
	default:
		t := newVideoTrack(vp)
		p.video = t
		v.playerOpened(t, nil)
	}
}

func (v *View) playbackFailed(err error) {
	p := v.player
	log.Printf("chat: play %s: %v", p.name, err)
	if p.track != nil {
		p.track.close()
	}
	p.track, p.video, p.status = nil, nil, playerLoading
	p.halt()
	p.changed()
	gen, mediaGen := v.playerGen, v.mediaGen
	v.s.ProbeMedia(p.name, func(err error) {
		if v.mediaGen != mediaGen || v.playerGen != gen || !p.open.Peek() {
			return
		}
		if err != nil {
			p.status = playerFailed
		} else {
			p.status = playerUnsupported
		}
		p.changed()
	})
}

func (v *View) playerOpened(t track, err error) {
	p := v.player
	if err != nil {
		log.Printf("chat: play %s: %v", p.name, err)
		p.status = playerUnsupported
		p.changed()
		return
	}
	p.track, p.status = t, playerReady
	p.kick()
}

func (v *View) closePlayer() {
	v.playerGen++
	p := v.player
	if p.track != nil {
		p.track.close()
	}
	p.halt()
	p.session, p.name, p.kind, p.status, p.track, p.video, p.started = 0, "", "", playerLoading, nil, nil, time.Time{}
	p.open.Set(false)
	p.changed()
}

func (v *View) StopMedia() {
	v.closePlayer()
}

type playerView struct {
	status playerStatus
	track  track
}

func (v *View) mediaPlayer(tk theme.Tokens) {
	p := v.player
	ui.Watch(p.open.Get, func(open, _ bool) {
		if !open && p.name != "" {
			v.closePlayer()
		}
	})
	ui.DialogBase(p.open, func(backdrop, panel ui.Element) {
		c := ui.Current()
		size := c.Size()
		name := p.name
		shown := displayName(name)
		p.after = c.After
		if ui.Untrack(func() bool { return p.track != nil && p.track.playing() }) {
			p.stopTick = c.After(playerTick, p.kick)
		}
		ui.OnCleanup(func() {
			p.halt()
			p.after = nil
		})
		ui.Watch(func() bool {
			p.rev.Get()
			return p.status == playerReady && p.video != nil && p.video.failed() != nil
		}, func(broken, _ bool) {
			if broken {
				v.playbackFailed(p.video.failed())
			}
		})
		viewerFrame(tk, backdrop, panel, locales.ChatPlayMedia(shown))
		panel.OnClick(func() { p.open.Set(false) })
		ui.Show(func() bool { return p.controllable() != nil }, func() {
			ui.Shortcut(0, ui.KeySpace, func() {
				if t := p.controllable(); t != nil {
					t.toggle()
					p.kick()
				}
			})
			ui.Shortcut(0, ui.KeyLeft, func() {
				if t := p.controllable(); t != nil {
					t.seek(max(t.position()-playerSeekStep, 0))
					p.kick()
				}
			})
			ui.Shortcut(0, ui.KeyRight, func() {
				if t := p.controllable(); t != nil && t.duration() > 0 {
					t.seek(min(t.position()+playerSeekStep, t.duration()))
					p.kick()
				}
			})
		})
		labels := func() bool { return size.Get().Width >= theme.BreakTwoPane }
		viewerBar(tk, shown, locales.ChatClosePreview(), func() { p.open.Set(false) }, func() {
			viewerButton(tk, labels, v.downloadAction(name))
			viewerButton(tk, labels, plainAction(locales.ChatOpenWithDefaultApp(), "external-link", nil, func() { v.openMedia(name) }))
		})
		v.playerStage(tk, name)
	})
}

func (v *View) checkPicture(t *videoTrack) {
	c := ui.Current()
	p := v.player
	if p.started.IsZero() {
		p.started = c.Now()
	}
	var cancel func()
	var check func()
	check = func() {
		cancel = nil
		if p.video != t {
			return
		}
		switch {
		case t.p.Position() >= playerNoPicture:
			log.Printf("chat: play %s: no picture", p.name)
			p.track.close()
			p.track, p.video, p.status = nil, nil, playerUnsupported
			p.halt()
			p.changed()
		case c.Now().Sub(p.started) >= playerLoadLimit:
			v.playbackFailed(errors.New("no picture in time"))
		default:
			cancel = c.After(playerTick, check)
		}
	}
	cancel = c.After(playerTick, check)
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
}

func (v *View) playerStage(tk theme.Tokens, name string) {
	p := v.player
	size := ui.Current().Size()
	pad := viewerPadding()
	room := func() float32 { return size.Get().Width - 2*pad() }
	view := func() playerView {
		p.rev.Get()
		return playerView{status: p.status, track: p.track}
	}
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Center), s.Justify(s.Center), s.Gap(playerStageGap), s.PaddingX(pad), s.PaddingBottom(lightboxBottom)).Children(func() {
		ui.DynamicOn(view, func(pv playerView) {
			switch {
			case pv.status == playerLoading:
				ui.Column().Label(locales.ChatMediaLoading()).Children(func() {
					kit.Spinner(tk, lightboxSpinner)
				})
			case pv.status == playerFailed:
				v.playerNotice(tk, locales.ChatPreviewFailedTitle(), locales.ChatPreviewFailed(), func() {
					kit.Button(tk, locales.CommonRetry(), kit.ButtonOpts{Variant: kit.Secondary, Icon: "rotate-cw"}).OnClick(v.loadPlayer)
				})
			case pv.status == playerUnsupported:
				v.playerNotice(tk, locales.ChatPreviewUnsupportedTitle(), locales.ChatMediaUnsupported(), func() {
					kit.Button(tk, locales.ChatDownload(), kit.ButtonOpts{Variant: kit.Secondary, Icon: "download", Loading: v.downloadAction(name).busy}).OnClick(func() {
						v.downloadMedia(name)
					})
				})
			case p.video != nil && pv.track == track(p.video):
				v.videoStage(tk, p.video, name, room)
			case pv.track != nil:
				v.playerBar(tk, pv.track, func() float32 { return min(playerAudioWidth, room()) }, true)
			}
		})
	})
}

func (v *View) playerNotice(tk theme.Tokens, title, body string, action func()) {
	size := ui.Current().Size()
	box := ui.Column().Style(s.Width(func() float32 {
		w := size.Get().Width
		return min(playerNoticeW, w-2*viewerPad(w))
	}), s.MinWidth(0), s.Padding(previewPad), s.Radius(theme.RadiusSurface), s.BorderWidth(playerBorder), s.BorderColor(tk.Border), s.Background(tk.Surface))
	theme.WithShadow(keepOpen(box), theme.Floating).Children(func() {
		kit.EmptyState(tk, previewGlyph, title, body, action)
	})
}

func (v *View) videoStage(tk theme.Tokens, t *videoTrack, name string, room func() float32) {
	vp := t.p
	ui.Watch(vp.Ready, func(ready, _ bool) {
		if ready {
			t.sync()
		}
	})
	shown := func() bool {
		iw, ih := vp.Size()
		return vp.Ready() && iw > 0 && ih > 0
	}
	ui.Show(shown, func() {
		v.videoFrame(tk, t, name, room)
	}, func() {
		ui.Video(vp).Style(s.Width(0), s.Height(0))
		ui.Column().Label(locales.ChatMediaLoading()).Children(func() {
			kit.Spinner(tk, lightboxSpinner)
		})
		v.checkPicture(t)
	})
}

func (v *View) videoFrame(tk theme.Tokens, t *videoTrack, name string, room func() float32) {
	vp := t.p
	size := ui.Current().Size()
	controlsH := float32(theme.ControlMD + 2*playerBarPad + 2*playerBorder)
	fit := ui.NewMemo(func() [2]float32 {
		iw, ih := vp.Size()
		roomH := size.Get().Height - viewerBarHeight - lightboxBottom - playerStageGap - controlsH
		fw, fh := fitVideo(float32(iw), float32(ih), room()-2*playerBorder, roomH-2*playerBorder)
		return [2]float32{fw + 2*playerBorder, fh + 2*playerBorder}
	})
	ui.Box().Style(s.Width(func() float32 { return fit.Get()[0] }), s.Height(func() float32 { return fit.Get()[1] }), s.NoShrink(true)).Children(func() {
		frame := ui.Video(vp).Fit(ui.Contain).Label(displayName(name)).Style(s.Width(s.Fill), s.Height(s.Fill),
			s.Radius(theme.RadiusPanel), s.BorderWidth(playerBorder), s.BorderColor(tk.Border), s.Background(tk.Surface), s.Overflow(s.Clip))
		theme.WithShadow(keepOpen(frame), theme.Floating)
		ui.Show(vp.Buffering, func() {
			veil := ui.Column().Style(fillParent, s.Align(s.Center), s.Justify(s.Center)).Label(locales.ChatMediaLoading())
			keepOpen(veil).Children(func() {
				kit.Spinner(tk, lightboxSpinner)
			})
		})
	})
	v.playerBar(tk, t, func() float32 { return min(max(fit.Get()[0], playerBarMin), room()) }, false)
}

func fitVideo(iw, ih, roomW, roomH float32) (float32, float32) {
	scale := min(1, max(roomW, 1)/iw, max(roomH, 1)/ih)
	return iw * scale, ih * scale
}

type trackLook struct {
	playing, muted bool
}

func (v *View) playerBar(tk theme.Tokens, t track, width func() float32, withIcon bool) {
	p := v.player
	look := ui.NewMemo(func() trackLook {
		p.rev.Get()
		return trackLook{playing: t.playing(), muted: t.muted()}
	})
	pos := func() time.Duration {
		p.rev.Get()
		return t.position()
	}
	dur := ui.NewMemo(func() time.Duration {
		p.rev.Get()
		return t.duration()
	})
	bar := ui.Row().Style(s.Width(width), s.MinWidth(0), s.Align(s.Center), s.Gap(playerBarGap), s.Padding(playerBarPad),
		s.Radius(theme.RadiusPanel), s.BorderWidth(playerBorder), s.BorderColor(tk.Border), s.Background(tk.Surface))
	theme.WithShadow(keepOpen(bar), theme.Floating).Children(func() {
		if withIcon {
			ui.Box().Style(s.Width(playerIconBox), s.Height(playerIconBox), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
				s.Radius(theme.RadiusPill), s.Background(tk.SurfaceMuted), s.TextColor(tk.TextSecondary)).Children(func() {
				ui.Icon(icons.Get(categoryIcons[categoryAudio])).Style(s.Width(playerIconGlyph), s.Height(playerIconGlyph))
			})
		}
		playing := func() bool { return look.Get().playing }
		toggleButton(tk, pick(playing, "pause", "play"), pick(playing, locales.ChatPause(), locales.ChatPlay()), func() {
			t.toggle()
			p.kick()
		})
		playerClock(tk, func() string { return clockText(pos()) })
		ui.DynamicOn(dur.Get, func(d time.Duration) {
			at := ui.NewSignal(0.0)
			ui.Watch(func() float64 { return pos().Seconds() }, func(sec, _ float64) { at.Set(sec) })
			seek := ui.Slider(at, 0, max(d.Seconds(), 0)).Label(locales.ChatSeek()).Style(s.Grow(1), s.MinWidth(0))
			if d <= 0 {
				seek.Disabled(true)
				return
			}
			seek.OnChange(func() {
				t.seek(time.Duration(at.Peek() * float64(time.Second)))
				p.kick()
			})
		})
		playerClock(tk, func() string { return clockText(dur.Get()) })
		muted := func() bool { return look.Get().muted }
		toggleButton(tk, pick(muted, "volume-x", "volume-2"), pick(muted, locales.ChatUnmute(), locales.ChatMute()), func() {
			t.setMuted(!t.muted())
			p.kick()
		})
	})
}

func pick(on func() bool, yes, no string) func() string {
	return func() string {
		if on() {
			return yes
		}
		return no
	}
}

func toggleButton(tk theme.Tokens, icon, label func() string, click func()) ui.Element {
	b := ui.ButtonBase().Label(label).Style(
		s.Width(theme.ControlMD), s.Height(theme.ControlMD), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		s.Radius(theme.RadiusControl), s.BorderWidth(toggleBorder),
		s.Background(tk.SurfaceMuted.Alpha(0)), s.TextColor(tk.TextSecondary), s.BorderColor(s.Transparent),
		s.Hover(s.Background(tk.SurfaceMuted), s.TextColor(tk.Foreground)),
		s.Pressed(s.Background(tk.SurfaceMuted), s.TextColor(tk.Foreground), s.Scale(togglePress)),
		toggleMotion,
	).OnClick(click)
	b.Children(func() {
		ui.Icon(func() *ui.SVG { return icons.Get(icon()) }).Style(s.Width(toggleGlyph), s.Height(toggleGlyph))
	})
	return kit.Tooltip(tk, b, label)
}

func playerClock(tk theme.Tokens, text func() string) {
	ui.Text(text).Style(s.FontFeatures("tnum"), s.TextColor(tk.TextSecondary), s.TextAlign(s.Center), s.Width(playerTimeWidth), s.NoShrink(true), s.SingleLine(true))
}

func clockText(d time.Duration) string {
	if d <= 0 {
		return "0:00"
	}
	s := int(d / time.Second)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
