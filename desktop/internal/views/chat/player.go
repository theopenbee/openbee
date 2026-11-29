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
)

type playerStatus int

const (
	playerLoading playerStatus = iota
	playerReady
	playerUnsupported
	playerFailed
)

var playableAudio = map[string]bool{"mp3": true, "wav": true, "ogg": true, "flac": true}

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
	open    bool
	session uint64
	name    string
	kind    string
	status  playerStatus
	track   track
	video   *videoTrack
	started time.Time
}

type playerKey struct{ session uint64 }

type playerLease struct {
	v       *View
	session uint64
}

func (l playerLease) Close() error {
	if l.v.player.session == l.session {
		l.v.closePlayer()
	}
	return nil
}

func (v *View) openPlayer(name string) {
	v.closePlayer()
	v.playerGen++
	v.player = playerState{open: true, session: v.playerGen, name: name, kind: playerKind(name), status: playerUnsupported}
	if v.player.kind == categoryVideo || playableAudio[extension(name)] {
		v.loadPlayer()
	}
}

func (v *View) loadPlayer() {
	p := &v.player
	p.status, p.started = playerLoading, time.Time{}
	v.playerGen++
	if p.kind == categoryVideo {
		v.streamVideo()
		return
	}
	gen, mediaGen, name := v.playerGen, v.mediaGen, p.name
	current := func() bool { return v.mediaGen == mediaGen && v.playerGen == gen && v.player.open }
	v.s.MediaFile(name, func(localPath string, err error) {
		if !current() {
			return
		}
		if err != nil {
			log.Printf("chat: load %s: %v", name, err)
			v.player.status = playerFailed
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
	p := &v.player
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
	p := &v.player
	log.Printf("chat: play %s: %v", p.name, err)
	if p.track != nil {
		p.track.close()
	}
	p.track, p.video, p.status = nil, nil, playerLoading
	gen, mediaGen := v.playerGen, v.mediaGen
	v.s.ProbeMedia(p.name, func(err error) {
		if v.mediaGen != mediaGen || v.playerGen != gen || !v.player.open {
			return
		}
		if err != nil {
			v.player.status = playerFailed
			return
		}
		v.player.status = playerUnsupported
	})
}

func (v *View) playerOpened(t track, err error) {
	if err != nil {
		log.Printf("chat: play %s: %v", v.player.name, err)
		v.player.status = playerUnsupported
		return
	}
	v.player.track, v.player.status = t, playerReady
}

func (v *View) closePlayer() {
	v.playerGen++
	if v.player.track != nil {
		v.player.track.close()
	}
	v.player = playerState{}
}

func (v *View) StopMedia() {
	v.closePlayer()
}

func (v *View) mediaPlayer(c *ui.Context, tk theme.Tokens) {
	p := &v.player
	if !p.open {
		if p.name != "" {
			v.closePlayer()
		}
		return
	}
	w, h := c.Size()
	name := p.name
	shown := displayName(name)
	session := p.session
	ui.DialogBase(c, &p.open, func(backdrop, panel ui.Element) {
		ui.Local(panel, playerKey{session}, func() playerLease { return playerLease{v: v, session: session} })
		v.viewerFrame(tk, backdrop, panel, w, h, locales.ChatPlayMedia(shown))
		if panel.Clicked() {
			p.open = false
		}
		if t := p.track; t != nil && p.status == playerReady && t.failed() == nil && (p.video == nil || p.video.p.Ready()) {
			if c.Shortcut(0, ui.KeySpace) {
				t.toggle()
			}
			if c.Shortcut(0, ui.KeyLeft) {
				t.seek(max(t.position()-playerSeekStep, 0))
			}
			if c.Shortcut(0, ui.KeyRight) && t.duration() > 0 {
				t.seek(min(t.position()+playerSeekStep, t.duration()))
			}
		}
		labels := w >= theme.BreakTwoPane
		v.viewerBar(c, tk, shown, w, locales.ChatClosePreview(), func() { p.open = false }, nil, func() {
			v.viewerButton(c, tk, labels, viewerAction{
				text:  locales.ChatDownload(),
				icon:  "download",
				busy:  v.downloading(name),
				click: func() { v.downloadMedia(name) },
			})
			v.viewerButton(c, tk, labels, viewerAction{
				text:  locales.ChatOpenWithDefaultApp(),
				icon:  "external-link",
				click: func() { v.openMedia(name) },
			})
		})
		v.playerStage(c, tk, w, h)
	})
}

func (v *View) checkPicture(c *ui.Context) {
	p := &v.player
	vp := p.video.p
	if p.started.IsZero() {
		p.started = c.Now()
	}
	switch {
	case vp.Position() >= playerNoPicture:
		log.Printf("chat: play %s: no picture", p.name)
		p.track.close()
		p.track, p.video, p.status = nil, nil, playerUnsupported
	case c.Now().Sub(p.started) >= playerLoadLimit:
		v.playbackFailed(errors.New("no picture in time"))
	default:
		c.After(playerTick)
		return
	}
	c.After(0)
}

func (v *View) playerStage(c *ui.Context, tk theme.Tokens, w, h float32) {
	p := &v.player
	pad := viewerPad(w)
	if p.status == playerReady && p.video != nil {
		if err := p.video.failed(); err != nil {
			v.playbackFailed(err)
		}
	}
	ui.Column(c).Grow(1).MinHeight(0).Center().Gap(playerStageGap).Padding(0, pad, lightboxBottom, pad).Children(func() {
		switch {
		case p.status == playerLoading:
			ui.Column(c).Label(locales.ChatMediaLoading()).Children(func() {
				kit.Spinner(c, tk, lightboxSpinner)
			})
		case p.status == playerFailed:
			v.playerNotice(c, tk, w, locales.ChatPreviewFailedTitle(), locales.ChatPreviewFailed(), func() {
				if kit.Button(c, tk, locales.CommonRetry(), kit.ButtonOpts{Variant: kit.Secondary, Icon: "rotate-cw"}).Clicked() {
					v.loadPlayer()
				}
			})
		case p.status == playerUnsupported:
			v.playerNotice(c, tk, w, locales.ChatPreviewUnsupportedTitle(), locales.ChatMediaUnsupported(), func() {
				if kit.Button(c, tk, locales.ChatDownload(), kit.ButtonOpts{Variant: kit.Secondary, Icon: "download", Loading: v.downloading(p.name)}).Clicked() {
					v.downloadMedia(p.name)
				}
			})
		case p.video != nil:
			v.videoStage(c, tk, w-2*pad, h)
		default:
			v.playerBar(c, tk, min(playerAudioWidth, w-2*pad), true)
		}
	})
}

func (v *View) playerNotice(c *ui.Context, tk theme.Tokens, w float32, title, body string, action func()) {
	box := ui.Column(c).Width(min(playerNoticeW, w-2*viewerPad(w))).MinWidth(0).Padding(previewPad).
		Radius(theme.RadiusSurface).Border(playerBorder, tk.Border).Background(tk.Surface)
	theme.WithShadow(keepOpen(box), tk.ShadowFloating).Children(func() {
		kit.EmptyState(c, tk, previewGlyph, title, body, action)
	})
}

func (v *View) videoStage(c *ui.Context, tk theme.Tokens, room, h float32) {
	t := v.player.video
	vp := t.p
	iw, ih := vp.Size()
	if !vp.Ready() || iw <= 0 || ih <= 0 {
		ui.Video(c, vp).Size(0, 0)
		ui.Column(c).Label(locales.ChatMediaLoading()).Children(func() {
			kit.Spinner(c, tk, lightboxSpinner)
		})
		v.checkPicture(c)
		return
	}
	t.sync()
	barH := float32(theme.ControlMD + 2*lightboxBarPad)
	controlsH := float32(theme.ControlMD + 2*playerBarPad + 2*playerBorder)
	roomH := h - barH - lightboxBottom - playerStageGap - controlsH
	fw, fh := fitVideo(float32(iw), float32(ih), room-2*playerBorder, roomH-2*playerBorder)
	ui.Box(c).Size(fw+2*playerBorder, fh+2*playerBorder).Shrink(0).Children(func() {
		frame := ui.Video(c, vp).Label(displayName(v.player.name)).Fit(ui.Contain).Fill().
			Radius(theme.RadiusPanel).Border(playerBorder, tk.Border).Background(tk.Surface).Clip()
		theme.WithShadow(keepOpen(frame), tk.ShadowFloating)
		if vp.Buffering() {
			veil := ui.Column(c).Absolute().Top(0).Right(0).Bottom(0).Left(0).Center().Label(locales.ChatMediaLoading())
			keepOpen(veil).Children(func() {
				kit.Spinner(c, tk, lightboxSpinner)
			})
		}
	})
	v.playerBar(c, tk, min(max(fw+2*playerBorder, playerBarMin), room), false)
}

func fitVideo(iw, ih, roomW, roomH float32) (float32, float32) {
	scale := min(1, max(roomW, 1)/iw, max(roomH, 1)/ih)
	return iw * scale, ih * scale
}

func (v *View) playerBar(c *ui.Context, tk theme.Tokens, width float32, withIcon bool) {
	t := v.player.track
	playing := t.playing()
	if playing {
		c.After(playerTick)
	}
	bar := ui.Row(c).Width(width).MinWidth(0).AlignItems(ui.Center).Gap(playerBarGap).Padding(playerBarPad).
		Radius(theme.RadiusPanel).Border(playerBorder, tk.Border).Background(tk.Surface)
	theme.WithShadow(keepOpen(bar), tk.ShadowFloating).Children(func() {
		if withIcon {
			ui.Box(c).Size(playerIconBox, playerIconBox).Shrink(0).Center().Radius(theme.RadiusPill).
				Background(tk.SurfaceMuted).TextColor(tk.TextSecondary).Children(func() {
				ui.Icon(c, icons.Get(categoryIcons[categoryAudio])).Size(playerIconGlyph, playerIconGlyph)
			})
		}
		icon, label := "play", locales.ChatPlay()
		if playing {
			icon, label = "pause", locales.ChatPause()
		}
		md := kit.ButtonOpts{Variant: kit.Ghost, Size: kit.SizeMD}
		if kit.IconButton(c, tk, icon, label, md).Shrink(0).Clicked() {
			t.toggle()
		}
		pos, dur := t.position(), t.duration()
		playerClock(c, tk, pos)
		at := pos.Seconds()
		seek := ui.Slider(c, &at, 0, max(dur.Seconds(), 0)).Label(locales.ChatSeek()).Grow(1).MinWidth(0)
		if dur <= 0 {
			seek.Disabled(true)
		}
		if seek.Changed() && dur > 0 {
			t.seek(time.Duration(at * float64(time.Second)))
		}
		playerClock(c, tk, dur)
		mute, muteLabel := "volume-2", locales.ChatMute()
		if t.muted() {
			mute, muteLabel = "volume-x", locales.ChatUnmute()
		}
		if kit.IconButton(c, tk, mute, muteLabel, md).Shrink(0).Clicked() {
			t.setMuted(!t.muted())
		}
	})
}

func playerClock(c *ui.Context, tk theme.Tokens, d time.Duration) {
	ui.Text(c, clockText(d)).FontFeatures("tnum").TextColor(tk.TextSecondary).TextAlign(ui.Center).
		Width(playerTimeWidth).Shrink(0).SingleLine()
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
