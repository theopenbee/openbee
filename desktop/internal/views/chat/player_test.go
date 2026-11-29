package chat_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/views/chat"
	"github.com/theopenbee/openbee/desktop/locales"
)

func TestPlayerKind(t *testing.T) {
	for name, want := range map[string]string{
		"clip.mp4":         "video",
		"uploads/demo.MOV": "video",
		"movie.mkv":        "video",
		"song.mp3":         "audio",
		"voice.m4a":        "audio",
		"photo.png":        "",
		"notes.md":         "",
		"bundle.zip":       "",
		"README":           "",
	} {
		if got := chat.PlayerKind(name); got != want {
			t.Errorf("playerKind(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestClockText(t *testing.T) {
	for d, want := range map[time.Duration]string{
		0:                              "0:00",
		-time.Second:                   "0:00",
		999 * time.Millisecond:         "0:00",
		65 * time.Second:               "1:05",
		10*time.Minute + 9*time.Second: "10:09",
		time.Hour + 2*time.Minute + 3*time.Second: "1:02:03",
	} {
		if got := chat.ClockText(d); got != want {
			t.Errorf("clockText(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestFitVideo(t *testing.T) {
	for _, tc := range []struct {
		iw, ih, rw, rh, w, h float32
	}{
		{1920, 1080, 960, 1000, 960, 540},
		{1080, 1920, 1000, 960, 540, 960},
		{320, 240, 1000, 1000, 320, 240},
		{640, 360, 0, 0, 1, 360.0 / 640},
	} {
		w, h := chat.FitVideo(tc.iw, tc.ih, tc.rw, tc.rh)
		if w != tc.w || h != tc.h {
			t.Errorf("fitVideo(%v×%v in %v×%v) = %v×%v, want %v×%v", tc.iw, tc.ih, tc.rw, tc.rh, w, h, tc.w, tc.h)
		}
	}
}

func clipGIF(t *testing.T) []byte {
	t.Helper()
	palette := color.Palette{color.Black, color.White}
	anim := &gif.GIF{}
	for i := range 4 {
		frame := image.NewPaletted(image.Rect(0, 0, 64, 36), palette)
		if i%2 == 1 {
			for p := range frame.Pix {
				frame.Pix[p] = 1
			}
		}
		anim.Image = append(anim.Image, frame)
		anim.Delay = append(anim.Delay, 50)
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, anim); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func silentWAV(seconds int) []byte {
	const rate = 8000
	samples := rate * seconds
	var buf bytes.Buffer
	write := func(v any) { _ = binary.Write(&buf, binary.LittleEndian, v) }
	buf.WriteString("RIFF")
	write(uint32(36 + samples*2))
	buf.WriteString("WAVEfmt ")
	write(uint32(16))
	write(uint16(1))
	write(uint16(1))
	write(uint32(rate))
	write(uint32(rate * 2))
	write(uint16(2))
	write(uint16(16))
	buf.WriteString("data")
	write(uint32(samples * 2))
	buf.Write(make([]byte, samples*2))
	return buf.Bytes()
}

type videoOpener struct {
	mu      sync.Mutex
	data    []byte
	err     error
	paths   []string
	players []*ui.VideoPlayer
}

func (o *videoOpener) open(path string) (*ui.VideoPlayer, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.paths = append(o.paths, path)
	if o.err != nil {
		return nil, o.err
	}
	d, err := ui.NewGIFDecoder(o.data)
	if err != nil {
		return nil, err
	}
	p, err := ui.NewVideoPlayer(d)
	if err != nil {
		return nil, err
	}
	o.players = append(o.players, p)
	return p, nil
}

func playerChat(t *testing.T, media map[string][]byte, names ...string) (*fixture, *opener) {
	t.Helper()
	f := previewChat(t, media, names...)
	o := &opener{}
	f.view.SetOpener(o.open)
	f.view.SetRevealer(o.open)
	return f, o
}

func (f *fixture) openPlayer(name string) {
	f.t.Helper()
	f.click(locales.ChatPlayMedia(name))
	f.wantShown(locales.ChatClosePreview())
	f.Fix.Await(f.t, func() bool {
		f.T.Frame()
		return !f.shows(locales.ChatMediaLoading())
	})
	f.settleMotion()
}

func TestVideoPlaysInTheApp(t *testing.T) {
	const name = "m1_clip.mp4"
	f, o := playerChat(t, map[string][]byte{name: []byte("mp4 bytes")}, "uploads/"+name)
	videos := &videoOpener{data: clipGIF(t)}
	f.view.SetVideoOpener(videos.open)
	f.openPlayer(name)

	f.wantShown(locales.ChatPause(), locales.ChatMute(), locales.ChatDownload(), locales.ChatOpenWithDefaultApp())
	f.wantHidden(locales.ChatPreviewUnsupportedTitle())
	if len(videos.paths) != 1 || !strings.HasPrefix(videos.paths[0], "http://127.0.0.1:") || !strings.HasSuffix(videos.paths[0], "/"+name) {
		t.Fatalf("video opened from %q, want a local stream of %s", videos.paths, name)
	}
	if n := f.mediaGets(name); n != 0 {
		t.Fatalf("%d downloads of %s before playing, want the video streamed", n, name)
	}
	if n := len(o.paths()); n != 0 {
		t.Fatalf("playing launched %q, want nothing opened", o.paths())
	}
	if entries, _ := os.ReadDir(f.Fix.DownloadDir); len(entries) != 0 {
		t.Fatalf("downloads entries = %v, want playing to leave Downloads alone", entries)
	}
	p := videos.players[0]
	if !p.Playing() {
		t.Fatal("the video does not play once shown")
	}
	if p.Volume() != 1 {
		t.Fatalf("volume = %v once the picture shows, want 1", p.Volume())
	}

	f.click(locales.ChatPause())
	if p.Playing() {
		t.Fatal("Pause left the video playing")
	}
	f.wantShown(locales.ChatPlay())
	f.press(ui.KeySpace)
	if !p.Playing() {
		t.Fatal("Space did not play the video again")
	}
	f.click(locales.ChatMute())
	if !p.Muted() {
		t.Fatal("Mute left the sound on")
	}
	f.wantShown(locales.ChatUnmute())

	f.press(ui.KeyEscape)
	f.wantHidden(locales.ChatClosePreview())
	if p.Playing() {
		t.Fatal("closing the player left the video playing")
	}
	f.openPlayer(name)
	if len(videos.paths) != 2 || videos.paths[1] != videos.paths[0] {
		t.Fatalf("reopened from %q, want the same stream", videos.paths)
	}
}

func TestPlayerOpensWithTheDefaultApp(t *testing.T) {
	const name = "m1_clip.mp4"
	f, o := playerChat(t, map[string][]byte{name: []byte("mp4 bytes")}, name)
	f.view.SetVideoOpener((&videoOpener{data: clipGIF(t)}).open)
	f.openPlayer(name)
	f.click(locales.ChatOpenWithDefaultApp())
	f.Fix.Await(f.t, func() bool { return len(o.paths()) == 1 })
	if got := o.paths()[0]; got != filepath.Join(f.Fix.DownloadDir, name) {
		t.Fatalf("opened %q, want the copy in Downloads", got)
	}
}

func TestStopMediaClosesThePlayer(t *testing.T) {
	const name = "m1_clip.mp4"
	f, _ := playerChat(t, map[string][]byte{name: []byte("mp4 bytes")}, name)
	videos := &videoOpener{data: clipGIF(t)}
	f.view.SetVideoOpener(videos.open)
	f.openPlayer(name)
	f.view.StopMedia()
	f.settleMotion()
	f.wantHidden(locales.ChatClosePreview())
	if videos.players[0].Playing() {
		t.Fatal("StopMedia left the video playing")
	}
}

func TestPlayerStopsWhenTheChatIsGone(t *testing.T) {
	const name = "m1_clip.mp4"
	f, _ := playerChat(t, map[string][]byte{name: []byte("mp4 bytes")}, name)
	videos := &videoOpener{data: clipGIF(t)}
	f.view.SetVideoOpener(videos.open)
	f.openPlayer(name)
	f.router.Push("/settings")
	f.settleMotion()
	if videos.players[0].Playing() {
		t.Fatal("the video plays on after the chat stopped showing")
	}
}

func TestFlacPlaysInTheApp(t *testing.T) {
	if chat.PlayerKind("take.flac") != "audio" {
		t.Fatal("flac is not audio")
	}
}

func TestVideoTheSystemCannotOpenOffersDownload(t *testing.T) {
	const name = "m1_clip.avi"
	f, _ := playerChat(t, map[string][]byte{name: []byte("avi bytes")}, name)
	f.view.SetVideoOpener((&videoOpener{err: errors.New("no decoder")}).open)
	f.openPlayer(name)
	f.wantShown(locales.ChatPreviewUnsupportedTitle(), locales.ChatMediaUnsupported())
	f.wantHidden(locales.ChatPause())
	if n := f.countText(locales.ChatDownload()); n < 2 {
		t.Fatalf("%q shown %d times, want it on the bar and the notice", locales.ChatDownload(), n)
	}
}

func TestAudioPlaysInTheApp(t *testing.T) {
	const name = "m1_voice.wav"
	f, _ := playerChat(t, map[string][]byte{name: silentWAV(2)}, name)
	f.openPlayer(name)
	f.wantShown(locales.ChatPause(), locales.ChatMute(), "0:02")
	f.click(locales.ChatMute())
	f.wantShown(locales.ChatUnmute())
	f.click(locales.ChatPause())
	f.wantShown(locales.ChatPlay())
	f.press(ui.KeyEscape)
	f.wantHidden(locales.ChatClosePreview(), locales.ChatPlay())
}

func TestAudioTheAppCannotDecodeOffersDownload(t *testing.T) {
	const name = "m1_voice.m4a"
	f, _ := playerChat(t, map[string][]byte{name: []byte("m4a bytes")}, name)
	f.openPlayer(name)
	f.wantShown(locales.ChatPreviewUnsupportedTitle(), locales.ChatMediaUnsupported())
	if n := f.mediaGets(name); n != 0 {
		t.Fatalf("%d downloads of %s, want none for a format the app cannot play", n, name)
	}
	if err := f.T.Click(locales.ChatDownload()); err != nil {
		t.Fatal(err)
	}
	f.settleMotion()
	f.Fix.Await(f.t, func() bool {
		f.T.Frame()
		return f.shows(locales.FileSavedToDownloads())
	})
	if _, err := os.Stat(filepath.Join(f.Fix.DownloadDir, name)); err != nil {
		t.Fatalf("download did not save %s: %v", name, err)
	}
}

func TestBrokenAudioOffersDownload(t *testing.T) {
	const name = "m1_voice.mp3"
	f, _ := playerChat(t, map[string][]byte{name: []byte("not an mp3")}, name)
	f.openPlayer(name)
	f.wantShown(locales.ChatPreviewUnsupportedTitle())
	f.wantHidden(locales.ChatPause())
}

func TestPlayerRetriesAFailedLoad(t *testing.T) {
	const name = "m1_clip.mp4"
	f, _ := playerChat(t, nil, name)
	videos := &videoOpener{data: clipGIF(t), err: errors.New("stream broke off")}
	f.view.SetVideoOpener(videos.open)
	f.openPlayer(name)
	f.wantShown(locales.ChatPreviewFailedTitle(), locales.CommonRetry())
	f.Fake.Update(withMedia(name, []byte("mp4 bytes")))
	videos.mu.Lock()
	videos.err = nil
	videos.mu.Unlock()
	f.click(locales.CommonRetry())
	f.Fix.Await(f.t, func() bool {
		f.T.Frame()
		return f.shows(locales.ChatPause())
	})
	if len(videos.players) != 1 {
		t.Fatalf("%d players opened, want the retry to open one", len(videos.players))
	}
}
