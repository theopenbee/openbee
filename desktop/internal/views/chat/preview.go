package chat

import (
	"bytes"
	"errors"
	"log"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/unicode"
)

const (
	previewLimit    = 1 << 20
	renderLimit     = 64 << 10
	previewMaxWidth = 896
	previewPad      = 24
	previewSpinner  = 24
	previewWaitPad  = 48
	previewGlyph    = "file-exclamation-point"

	previewMarkdown = "markdown"
	previewText     = "text"
	previewCode     = "code"
	previewHTML     = "html"

	htmlMaxWidth = 1152
	htmlGap      = 12
	htmlBlank    = "about:blank"
	htmlRendered = 0
)

type previewStatus int

const (
	previewLoading previewStatus = iota
	previewReady
	previewTooLarge
	previewUnsupported
	previewFailed
)

var previewKinds = map[string]string{
	"md":       previewMarkdown,
	"markdown": previewMarkdown,
	"txt":      previewText,
	"log":      previewText,
	"csv":      previewText,
	"html":     previewHTML,
	"htm":      previewHTML,
}

var languageAliases = map[string]string{"h": "c", "htm": "html"}

var errNoWebView = errors.New("chat: web views are unavailable")

var lineEndings = strings.NewReplacer("\r\n", "\n", "\r", "\n")

func previewKind(name string) string {
	ext := extension(name)
	if kind, ok := previewKinds[ext]; ok {
		return kind
	}
	if ext != "" && fileCategory(name) == categoryCode {
		return previewCode
	}
	return ""
}

func codeLanguage(name string) string {
	ext := extension(name)
	if alias, ok := languageAliases[ext]; ok {
		return alias
	}
	return ext
}

func decodeText(data []byte) (string, bool) {
	var text string
	ok := true
	switch {
	case bytes.HasPrefix(data, []byte{0xff, 0xfe}):
		text, ok = decodeWith(unicode.UTF16(unicode.LittleEndian, unicode.ExpectBOM), data)
	case bytes.HasPrefix(data, []byte{0xfe, 0xff}):
		text, ok = decodeWith(unicode.UTF16(unicode.BigEndian, unicode.ExpectBOM), data)
	case bytes.IndexByte(data, 0) >= 0:
		return "", false
	case utf8.Valid(data):
		text = string(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf}))
	default:
		text, ok = decodeWith(simplifiedchinese.GB18030, data)
	}
	if !ok {
		return "", false
	}
	return lineEndings.Replace(text), true
}

func decodeWith(enc encoding.Encoding, data []byte) (string, bool) {
	out, err := enc.NewDecoder().Bytes(data)
	if err != nil || bytes.ContainsRune(out, utf8.RuneError) {
		return "", false
	}
	return string(out), true
}

func fenceCode(code, language string) string {
	longest, run := 2, 0
	for i := 0; i < len(code); i++ {
		if code[i] != '`' {
			run = 0
			continue
		}
		run++
		longest = max(longest, run)
	}
	fence := strings.Repeat("`", longest+1)
	return fence + language + "\n" + strings.TrimSuffix(code, "\n") + "\n" + fence
}

type previewState struct {
	open *ui.Signal[bool]
	name *ui.Signal[string]
}

func newPreviewState() previewState {
	return previewState{open: ui.NewSignal(false), name: ui.NewSignal("")}
}

type previewLoad struct {
	status   previewStatus
	text     string
	markdown string
}

func newPreviewLoad(name string, data []byte, err error) *previewLoad {
	switch {
	case errors.Is(err, api.ErrMediaTooLarge):
		return &previewLoad{status: previewTooLarge}
	case err != nil:
		log.Printf("chat: preview %s: %v", name, err)
		return &previewLoad{status: previewFailed}
	}
	text, ok := decodeText(data)
	if !ok {
		return &previewLoad{status: previewUnsupported}
	}
	p := &previewLoad{status: previewReady, text: strings.TrimSuffix(text, "\n")}
	switch kind := previewKind(name); {
	case len(text) > renderLimit:
	case kind == previewMarkdown:
		p.markdown = text
	case kind == previewCode, kind == previewHTML:
		p.markdown = fenceCode(text, codeLanguage(name))
	}
	return p
}

func (v *View) openPreview(name string) {
	v.preview.name.Set(name)
	v.preview.open.Set(true)
	if previewKind(name) == "" {
		return
	}
	if p, ok := v.previews[name]; ok && p.status != previewFailed {
		return
	}
	v.loadPreview(name)
}

func (v *View) loadPreview(name string) {
	v.previews[name] = &previewLoad{status: previewLoading}
	v.mediaChanged()
	gen := v.mediaGen
	v.s.ReadMedia(name, previewLimit, func(data []byte, err error) {
		if v.mediaGen != gen {
			return
		}
		v.previews[name] = newPreviewLoad(name, data, err)
		v.mediaChanged()
	})
}

func (v *View) textPreview(tk theme.Tokens) {
	p := v.preview
	ui.DialogBase(p.open, func(backdrop, panel ui.Element) {
		size := ui.Current().Size()
		name := p.name.Peek()
		shown := displayName(name)
		viewerFrame(tk, backdrop, panel, locales.ChatPreviewFile(shown))
		panel.OnClick(func() { p.open.Set(false) })
		labels := func() bool { return size.Get().Width >= theme.BreakComposer }
		viewerBar(tk, shown, locales.ChatClosePreview(), func() { p.open.Set(false) }, func() {
			if previewKind(name) != "" {
				viewerButton(tk, labels, v.downloadAction(name))
			}
		})
		v.previewStage(tk, name)
	})
}

func (v *View) previewStage(tk theme.Tokens, name string) {
	kind := previewKind(name)
	if kind == "" {
		v.unreadableStage(tk, name)
		return
	}
	if kind != previewHTML {
		v.previewSheet(tk, name, func() { v.previewBody(tk, name) })
		return
	}
	ui.DynamicOn(func() *previewLoad { return v.previewLoad(name) }, func(p *previewLoad) {
		if page, ok := v.htmlPage(p); ok {
			v.htmlStage(tk, name, p, page)
			return
		}
		v.previewSheet(tk, name, func() { v.previewStatus(tk, name, p) })
	})
}

func (v *View) unreadableStage(tk theme.Tokens, name string) {
	pad := viewerPadding()
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Center), s.Justify(s.Center), s.PaddingX(pad), s.PaddingBottom(lightboxBottom)).Children(func() {
		v.viewerNotice(tk, locales.ChatPreviewUnsupportedTitle(), locales.ChatPreviewUnsupportedType(), func() {
			v.downloadButton(tk, name)
			kit.Button(tk, locales.ChatOpenWithDefaultApp(), kit.ButtonOpts{Variant: kit.Secondary, Icon: "external-link"}).OnClick(func() {
				v.openMedia(name)
			})
		})
	})
}

func (v *View) downloadButton(tk theme.Tokens, name string) {
	kit.Button(tk, locales.ChatDownload(), kit.ButtonOpts{Variant: kit.Secondary, Icon: "download", Loading: v.downloadAction(name).busy}).OnClick(func() {
		v.downloadMedia(name)
	})
}

func (v *View) previewSheet(tk theme.Tokens, name string, body func()) {
	size := ui.Current().Size()
	pad := viewerPadding()
	ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Align(s.Center), s.PaddingX(pad), s.PaddingBottom(lightboxBottom)).Children(func() {
			box := ui.Column().Style(s.Width(func() float32 { return min(previewMaxWidth, size.Get().Width-2*pad()) }), s.MinWidth(0), s.Padding(previewPad), s.Radius(theme.RadiusSurface), s.BorderWidth(1), s.BorderColor(tk.Border), s.Background(tk.Surface)).Label(displayName(name))
			theme.WithShadow(keepOpen(box), theme.Floating).Children(body)
		})
	})
}

func (v *View) htmlPage(p *previewLoad) (ui.NativeWebView, bool) {
	if p == nil || p.status != previewReady || strings.TrimSpace(p.text) == "" {
		return nil, false
	}
	c := ui.Current()
	page, destroy, err := v.newPage(p.text, func(url string) { c.Post(func() { v.showLink(url) }) })
	if err != nil {
		if !errors.Is(err, errNoWebView) {
			log.Printf("chat: html preview: %v", err)
		}
		return nil, false
	}
	ui.OnCleanup(destroy)
	return page, true
}

func (v *View) htmlStage(tk theme.Tokens, name string, p *previewLoad, page ui.NativeWebView) {
	size := ui.Current().Size()
	pad := viewerPadding()
	width := func() float32 { return min(htmlMaxWidth, size.Get().Width-2*pad()) }
	mode := ui.NewSignal(htmlRendered)
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Gap(htmlGap)).Children(func() {
		ui.Row().Style(s.Justify(s.Center), s.PaddingX(pad)).Children(func() {
			keepOpen(kit.Segmented(tk, mode, locales.ChatHtmlView(), []kit.SegmentItem{
				{Text: locales.ChatHtmlPreview()},
				{Text: locales.ChatHtmlSource()},
			}))
		})
		ui.Show(func() bool { return mode.Get() == htmlRendered }, func() {
			ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Center), s.PaddingX(pad), s.PaddingBottom(lightboxBottom)).Children(func() {
				frame := ui.WebView(page).Label(displayName(name)).Style(s.AlignSelf(s.Center), s.Width(width), s.Grow(1), s.MinHeight(0),
					s.Radius(theme.RadiusSurface), s.BorderWidth(1), s.BorderColor(tk.Border), s.Background(tk.Surface))
				theme.WithShadow(keepOpen(frame), theme.Floating)
			})
		}, func() {
			v.previewSheet(tk, name, func() { v.previewContent(tk, p) })
		})
	})
}

func newHTMLPage(html string, open func(url string)) (ui.NativeWebView, func(), error) {
	w := mygo.CurrentWindow()
	if w == nil || !mygo.WebViewAvailable() {
		return nil, nil, errNoWebView
	}
	view, err := w.NewWebView(mygo.WebViewOptions{Page: mygo.PageOptions{Untrusted: true}})
	if err != nil {
		return nil, nil, err
	}
	page := view.Page()
	page.OnWillNavigate(func(e *mygo.NavigateEvent) {
		if inPage(e.URL) {
			return
		}
		e.PreventDefault()
		if e.UserInitiated && ui.SafeToOpen(e.URL) {
			open(e.URL)
		}
	})
	page.SetWindowOpenHandler(func(req mygo.WindowOpenRequest) *mygo.WindowOptions {
		if req.UserInitiated && ui.SafeToOpen(req.URL) {
			open(req.URL)
		}
		return nil
	})
	page.LoadHTML(html, "")
	return view, view.Destroy, nil
}

func inPage(url string) bool {
	base, _, fragment := strings.Cut(url, "#")
	return fragment && base == htmlBlank
}

func (v *View) previewLoad(name string) *previewLoad {
	v.media.Get()
	return v.previews[name]
}

func (v *View) previewBody(tk theme.Tokens, name string) {
	ui.DynamicOn(func() *previewLoad { return v.previewLoad(name) }, func(p *previewLoad) {
		v.previewStatus(tk, name, p)
	})
}

func (v *View) previewStatus(tk theme.Tokens, name string, p *previewLoad) {
	if p == nil {
		return
	}
	download := func() { v.downloadButton(tk, name) }
	switch p.status {
	case previewLoading:
		ui.Column().Style(s.Align(s.Center), s.Padding(previewWaitPad)).Label(locales.ChatPreviewLoading()).Children(func() {
			kit.Spinner(tk, previewSpinner)
		})
	case previewFailed:
		kit.EmptyState(tk, previewGlyph, locales.ChatPreviewFailedTitle(), locales.ChatPreviewFailed(), func() {
			kit.Button(tk, locales.CommonRetry(), kit.ButtonOpts{Variant: kit.Secondary, Icon: "rotate-cw"}).OnClick(func() {
				v.loadPreview(name)
			})
		})
	case previewTooLarge:
		kit.EmptyState(tk, previewGlyph, locales.ChatPreviewTooLargeTitle(), locales.ChatPreviewTooLarge(), download)
	case previewUnsupported:
		kit.EmptyState(tk, previewGlyph, locales.ChatPreviewUnsupportedTitle(), locales.ChatPreviewUnsupported(), download)
	default:
		v.previewContent(tk, p)
	}
}

func (v *View) previewContent(tk theme.Tokens, p *previewLoad) {
	switch {
	case strings.TrimSpace(p.text) == "":
		ui.Text(locales.ChatPreviewEmpty()).Style(s.TextColor(tk.TextSecondary))
	case p.markdown != "":
		ui.Column().Style(s.MinWidth(0), s.TextColor(tk.Foreground), s.FontSize(bodySize), s.LineHeight(bodyLineHeight)).Children(func() {
			ui.DynamicOn(v.md.Get, func(md *markdownSet) {
				markdown.View(p.markdown, md.full)
			})
		})
	default:
		ui.Column().Style(s.MinWidth(0)).Selectable().Children(func() {
			ui.Text(p.text).Style(s.Font(theme.FontMono), s.FontSize(bodySize*codeSizeEm), s.LineHeight(codeLineHeight), s.TextColor(tk.Foreground), s.FontFeatures(noLigatures))
		})
	}
}
