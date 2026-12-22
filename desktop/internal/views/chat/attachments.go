package chat

import (
	"log"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	categoryImage    = "image"
	categoryAudio    = "audio"
	categoryVideo    = "video"
	categoryDocument = "document"
	categoryCode     = "code"
	categoryArchive  = "archive"
	categoryOther    = "other"

	attachGap         = 8
	attachBelow       = 8
	attachUserShare   = 85
	attachUserMax     = 512
	attachWorkerMax   = 448
	thumbMaxHeight    = 240
	thumbHoverOpacity = 0.9
	thumbPlaceW       = 160
	thumbPlaceH       = 120
	chipMinHeight     = 44
	chipPadX          = 12
	chipGap           = 8
	chipGlyph         = 16
)

var categoryExtensions = []struct{ category, extensions string }{
	{categoryImage, model.ImageExtensions},
	{categoryAudio, "mp3 wav ogg aac flac m4a wma"},
	{categoryVideo, "mp4 mov avi mkv webm flv wmv"},
	{categoryDocument, "pdf doc docx txt md markdown log csv xls xlsx ppt pptx rtf"},
	{categoryCode, "js ts jsx tsx py go java c cpp h cs rb php html css json xml yaml yml sh sql"},
	{categoryArchive, "zip tar gz rar 7z bz2"},
}

var categoryIcons = map[string]string{
	categoryImage:    "file-image",
	categoryAudio:    "file-audio",
	categoryVideo:    "file-video",
	categoryDocument: "file-text",
	categoryCode:     "file-code",
	categoryArchive:  "file-archive",
	categoryOther:    "file",
}

var openableCategories = map[string]bool{
	categoryImage:    true,
	categoryAudio:    true,
	categoryVideo:    true,
	categoryDocument: true,
	categoryArchive:  true,
}

var revealOnly = map[string]bool{"svg": true}

var storedNamePrefix = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}_`)

var extensionCategories = func() map[string]string {
	m := map[string]string{}
	for _, c := range categoryExtensions {
		for _, ext := range strings.Fields(c.extensions) {
			m[ext] = c.category
		}
	}
	return m
}()

func fileCategory(name string) string {
	if category, ok := extensionCategories[extension(name)]; ok {
		return category
	}
	return categoryOther
}

func extension(name string) string {
	return strings.ToLower(strings.TrimPrefix(path.Ext(mediaBase(name)), "."))
}

func safeToOpen(name string) bool {
	base := strings.TrimRight(mediaBase(name), ". ")
	return openableCategories[fileCategory(base)] && !revealOnly[extension(base)]
}

func isImage(name string) bool {
	return fileCategory(name) == categoryImage
}

func mediaBase(mediaPath string) string {
	if i := strings.LastIndexAny(mediaPath, `/\`); i >= 0 {
		return mediaPath[i+1:]
	}
	return mediaPath
}

func displayName(mediaPath string) string {
	base := mediaBase(mediaPath)
	if loc := storedNamePrefix.FindStringIndex(base); loc != nil && loc[1] < len(base) {
		return base[loc[1]:]
	}
	return base
}

type photoLoads struct {
	mu      sync.Mutex
	loading map[string]bool
	failed  map[string]bool
}

func newPhotoLoads() *photoLoads {
	return &photoLoads{loading: map[string]bool{}, failed: map[string]bool{}}
}

func (l *photoLoads) begin(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.loading[key] || l.failed[key] {
		return false
	}
	l.loading[key] = true
	return true
}

func (l *photoLoads) finish(key string, err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.loading, key)
	if err != nil {
		l.failed[key] = true
		log.Printf("chat: load attachment %s: %v", key, err)
	}
}

func (l *photoLoads) hasFailed(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.failed[key]
}

func (l *photoLoads) retryFailed() {
	l.mu.Lock()
	defer l.mu.Unlock()
	clear(l.failed)
}

type photoView struct {
	src    ui.ImageSource
	failed bool
}

func (p photoView) pending() bool {
	return p.src == nil && !p.failed
}

func (v *View) photoState(name string, size photoSize) *ui.Memo[photoView] {
	c := ui.Current()
	key := size.key(name)
	images := v.images
	ui.OnCleanup(images.hold(key))
	state := ui.NewMemo(func() photoView {
		v.media.Get()
		if src, _, ok := images.get(key); ok {
			return photoView{src: src}
		}
		return photoView{failed: v.photos.hasFailed(key)}
	})
	ui.Watch(state.Get, func(st, _ photoView) {
		if !st.pending() || images != v.images || !v.photos.begin(key) {
			return
		}
		loads := v.photos
		go func() {
			_, err := images.loadPhoto(name, size)
			loads.finish(key, err)
			c.Post(v.mediaChanged)
		}()
	})
	return state
}

func sourceSize(src ui.ImageSource) (w, h float32) {
	switch s := src.(type) {
	case *ui.Bitmap:
		iw, ih := s.Size()
		return float32(iw), float32(ih)
	case *ui.SVG:
		return s.Size()
	}
	return 0, 0
}

func (v *View) attachments(tk theme.Tokens, m model.Message, mine bool) {
	names := attachmentNames(m.MediaPaths)
	if len(names) == 0 {
		return
	}
	align, share, limit := style.Start, float32(100), float32(attachWorkerMax)
	if mine {
		align, share, limit = style.End, attachUserShare, attachUserMax
	}
	below := float32(0)
	if hasText(m.Content) {
		below = attachBelow
	}
	width := windowWidth()
	narrow := func() bool { return width() < theme.BreakComposer }
	ui.Column().Style(style.MinWidth(0), style.Margin(0, 0, below, 0), style.MaxWidth(func() style.Length {
		if narrow() {
			return style.Percent(100)
		}
		return style.Percent(share)
	})).Children(func() {
		ui.Column().Style(style.MinWidth(0), style.Align(align), style.MaxWidth(func() style.Length {
			if narrow() {
				return style.Percent(100)
			}
			return style.Px(limit)
		})).Children(func() {
			ui.Column().Style(style.Align(align), style.Gap(attachGap), style.MinWidth(0), style.MaxWidth(style.Percent(100))).Children(func() {
				for _, name := range names {
					v.attachment(tk, name)
				}
			})
		})
	})
}

func attachmentNames(mediaPaths []string) []string {
	names := make([]string, 0, len(mediaPaths))
	for _, p := range mediaPaths {
		if name := mediaBase(p); name != "" && name != "." && name != ".." {
			names = append(names, name)
		}
	}
	return names
}

type thumbState int

const (
	thumbPending thumbState = iota
	thumbReady
	thumbFailed
)

func (v *View) attachment(tk theme.Tokens, name string) {
	if !isImage(name) {
		v.fileChip(tk, name)
		return
	}
	photo := v.photoState(name, thumbSize)
	state := func() thumbState {
		switch st := photo.Get(); {
		case st.failed:
			return thumbFailed
		case st.src != nil:
			return thumbReady
		}
		return thumbPending
	}
	ui.DynamicOn(state, func(st thumbState) {
		switch st {
		case thumbFailed:
			v.fileChip(tk, name)
		case thumbReady:
			v.thumbnail(tk, name, photo.Peek().src)
		default:
			kit.SkeletonBar(tk, thumbPlaceW, thumbPlaceH).Style(style.Radius(theme.RadiusInset))
		}
	})
}

func (v *View) thumbnail(tk theme.Tokens, name string, src ui.ImageSource) {
	iw, ih := sourceSize(src)
	ui.ButtonBase().Label(locales.ChatViewImage(displayName(name))).Style(style.Radius(theme.RadiusInset), style.BorderWidth(1), style.BorderColor(tk.Border), style.Background(tk.Surface), style.Overflow(style.Clip), style.MinWidth(0), style.MaxWidth(style.Percent(
		100)), style.Cursor(style.CursorPointer), style.Hover(style.Opacity(thumbHoverOpacity)), fadeOpacity).OnClick(func() { v.openLightbox(name) }).Children(func() {
		img := ui.Image(func() ui.ImageSource { return src }).Fit(ui.Contain)
		if iw > 0 && ih > 0 {
			h := min(ih, thumbMaxHeight)
			img.Style(style.Width(iw*h/ih), style.MaxWidth(style.Percent(100)), style.AspectRatio(iw/ih), style.Height(style.Auto))
		}
	})
}

func (v *View) fileChip(tk theme.Tokens, name string) {
	preview, playable := previewKind(name) != "", playerKind(name) != ""
	busy := func() bool {
		v.media.Get()
		return v.saving(name) && !preview && !playable
	}
	shown := displayName(name)
	label, trailing, click := shown, "external-link", func() { v.openMedia(name) }
	switch {
	case preview:
		label, trailing, click = locales.ChatPreviewFile(shown), "eye", func() { v.openPreview(name) }
	case playable:
		label, trailing, click = locales.ChatPlayMedia(shown), "play", func() { v.openPlayer(name) }
	}
	ui.ButtonBase().Label(label).Style(style.MinHeight(chipMinHeight), style.Padding(0, chipPadX), style.Gap(chipGap), style.Align(style.Center), style.Radius(theme.RadiusControl), style.BorderWidth(1), style.BorderColor(tk.Border), style.MinWidth(0), style.MaxWidth(style.Percent(
		100)), style.Cursor(style.CursorPointer), style.Background(tk.Surface), style.TextColor(tk.Foreground), style.FontSize(bodySize),
		style.Hover(style.Background(tk.SurfaceMuted)), style.Pressed(style.Background(tk.SurfaceMuted)), fadeColors,
	).OnClick(click).Children(func() {
		ui.Icon(icons.Get(categoryIcons[fileCategory(name)])).Style(style.Width(chipGlyph), style.Height(chipGlyph), style.NoShrink(true), style.TextColor(tk.TextSecondary))
		ui.Text(shown).Style(style.SingleLine(true), style.MinWidth(0))
		ui.Show(busy, func() {
			kit.Spinner(tk, chipGlyph)
		}, func() {
			ui.Icon(icons.Get(trailing)).Style(style.Width(chipGlyph), style.Height(chipGlyph), style.NoShrink(true), style.TextColor(tk.TextMuted))
		})
	})
}

func (v *View) openMedia(name string) {
	v.saveToDownloads(name, true)
}

func (v *View) downloadMedia(name string) {
	v.saveToDownloads(name, false)
}

func (v *View) saveToDownloads(name string, open bool) {
	if v.saving(name) {
		return
	}
	v.opening[name] = open
	v.mediaChanged()
	gen := v.mediaGen
	v.s.SaveMedia(name, func(localPath string, err error) {
		if v.mediaGen != gen {
			return
		}
		delete(v.opening, name)
		v.mediaChanged()
		if err == nil && open {
			err = v.launch(localPath)
		}
		if err != nil {
			log.Printf("chat: save attachment %s: %v", name, err)
			title := locales.FileSaveFailed()
			if open {
				title = locales.FileOpenFailed()
			}
			v.s.Toast(kit.Toast{Tone: kit.ToneDanger, Title: title})
			return
		}
		v.s.Toast(kit.Toast{Tone: kit.ToneSuccess, Title: locales.FileSavedToDownloads(), Description: filepath.Base(localPath)})
	})
}

func (v *View) saving(name string) bool {
	_, ok := v.opening[name]
	return ok
}

func (v *View) downloading(name string) bool {
	open, ok := v.opening[name]
	return ok && !open
}

func (v *View) launch(localPath string) error {
	if safeToOpen(localPath) {
		return v.openPath(localPath)
	}
	return v.reveal(localPath)
}
