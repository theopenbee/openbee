package chat_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/fakeapi"
	"github.com/theopenbee/openbee/desktop/internal/views/chat"
	"github.com/theopenbee/openbee/desktop/locales"
)

func TestPreviewKind(t *testing.T) {
	for name, want := range map[string]string{
		"abc_README.md":   "markdown",
		"notes.MARKDOWN":  "markdown",
		"a.txt":           "text",
		"server.log":      "text",
		"rows.csv":        "text",
		"main.go":         "code",
		"config.yaml":     "code",
		"data.json":       "code",
		"uploads/x.py":    "code",
		"report.html":     "html",
		"index.HTM":       "html",
		"photo.png":       "",
		"report.pdf":      "",
		"bundle.zip":      "",
		"README":          "",
		"folder.md/file":  "",
		"C:\\dir\\a.bat":  "",
		"x.md\\notes.bin": "",
	} {
		if got := chat.PreviewKind(name); got != want {
			t.Errorf("previewKind(%q) = %q, want %q", name, got, want)
		}
	}
	if got := chat.CodeLanguage("App.TSX"); got != "tsx" {
		t.Errorf("codeLanguage(App.TSX) = %q, want tsx", got)
	}
	if got := chat.CodeLanguage("lib.h"); got != "c" {
		t.Errorf("codeLanguage(lib.h) = %q, want c", got)
	}
	if got := chat.CodeLanguage("index.htm"); got != "html" {
		t.Errorf("codeLanguage(index.htm) = %q, want html", got)
	}
	if got := chat.FileCategory("index.htm"); got != "code" {
		t.Errorf("fileCategory(index.htm) = %q, want code", got)
	}
}

func TestInPage(t *testing.T) {
	for url, want := range map[string]bool{
		"about:blank#totals":        true,
		"about:blank#":              true,
		"about:blank":               false,
		"https://example.com/#a":    false,
		"about:srcdoc#a":            false,
		"file:///etc/passwd":        false,
		"javascript:alert(1)#about": false,
	} {
		if got := chat.InPage(url); got != want {
			t.Errorf("inPage(%q) = %v, want %v", url, got, want)
		}
	}
}

type pageMaker struct {
	page      *ui.TestWebView
	err       error
	html      []string
	open      func(url string)
	destroyed int
}

func (m *pageMaker) make(html string, open func(url string)) (ui.NativeWebView, func(), error) {
	m.html = append(m.html, html)
	if m.err != nil {
		return nil, nil, m.err
	}
	m.open = open
	return m.page, func() { m.destroyed++ }, nil
}

var stageCenter = ui.Point{X: wideW / 2, Y: wideH / 2}

func TestHTMLPreviewRendersPage(t *testing.T) {
	const name = "report.html"
	src := "<!doctype html>\n<h1>Quarterly report</h1>\n"
	f := previewChat(t, map[string][]byte{name: []byte(src)}, name)
	m := &pageMaker{page: &ui.TestWebView{}}
	f.view.SetPageMaker(m.make)
	f.openPreview(name)
	f.wantShown(locales.ChatHtmlPreview(), locales.ChatHtmlSource())
	f.wantHidden(locales.ArcCodeBlockRegion("html"))
	if len(m.html) != 1 || m.html[0] != strings.TrimSuffix(src, "\n") {
		t.Fatalf("pages made with %q, want one with the file's text", m.html)
	}
	if got := f.T.WebViewAt(stageCenter); got != m.page {
		t.Fatalf("web view at the stage = %v, want the page", got)
	}

	f.click(locales.ChatHtmlSource())
	f.wantShown(locales.ArcCodeBlockRegion("html"))
	if got := f.T.WebViewAt(stageCenter); got != nil {
		t.Fatalf("web view at the stage = %v with the source shown, want none", got)
	}

	f.click(locales.ChatHtmlPreview())
	f.wantHidden(locales.ArcCodeBlockRegion("html"))
	if got := f.T.WebViewAt(stageCenter); got != m.page {
		t.Fatalf("web view at the stage = %v after switching back, want the page", got)
	}
	if len(m.html) != 1 || m.destroyed != 0 {
		t.Fatalf("%d pages made and %d destroyed while switching views, want the first kept", len(m.html), m.destroyed)
	}

	f.click(locales.ChatClosePreview())
	f.wantHidden(locales.ChatClosePreview())
	if m.destroyed != 1 {
		t.Fatalf("%d pages destroyed after closing, want 1", m.destroyed)
	}
}

func TestHTMLPreviewOpensLinksThroughTheLinkDialog(t *testing.T) {
	const name = "links.html"
	url := "https://example.com/docs"
	f := previewChat(t, map[string][]byte{name: []byte(`<a href="` + url + `">Docs</a>`)}, name)
	m := &pageMaker{page: &ui.TestWebView{}}
	f.view.SetPageMaker(m.make)
	f.openPreview(name)
	if m.open == nil {
		t.Fatal("no page made")
	}
	m.open(url)
	f.settleMotion()
	f.wantShown(locales.ChatLinkTitle(), url)
	f.click(locales.ChatLinkOpen())
	if opened := f.T.OpenedURLs(); len(opened) != 1 || opened[0] != url {
		t.Fatalf("opened %q, want %q", opened, url)
	}
	f.wantHidden(locales.ChatLinkTitle())
	f.wantShown(locales.ChatClosePreview())
}

func TestLargeHTMLPreviewRendersWholeFile(t *testing.T) {
	line := "<p>row</p>\n"
	src := strings.Repeat(line, chat.RenderLimit/len(line)+1)
	f := previewChat(t, map[string][]byte{"big.html": []byte(src)}, "big.html")
	m := &pageMaker{page: &ui.TestWebView{}}
	f.view.SetPageMaker(m.make)
	f.openPreview("big.html")
	if len(m.html) != 1 || m.html[0] != strings.TrimSuffix(src, "\n") {
		t.Fatalf("page made with %d bytes, want all %d", len(strings.Join(m.html, "")), len(src)-1)
	}
	f.click(locales.ChatHtmlSource())
	f.wantHidden(locales.ArcCodeBlockRegion("html"))
	if !f.showsPrefix(line) {
		t.Fatalf("plain text of big.html is not shown; texts %q", f.T.Texts())
	}
}

func TestHTMLPreviewFallsBackToSource(t *testing.T) {
	for _, tc := range []struct {
		name  string
		maker *pageMaker
	}{
		{"no web views", nil},
		{"web view fails", &pageMaker{err: errors.New("no runtime")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const name = "page.htm"
			f := previewChat(t, map[string][]byte{name: []byte("<p>Hello</p>\n")}, name)
			if tc.maker != nil {
				f.view.SetPageMaker(tc.maker.make)
			}
			f.openPreview(name)
			f.wantShown(locales.ArcCodeBlockRegion("html"))
			f.wantHidden(locales.ChatHtmlPreview(), locales.ChatHtmlSource())
			if got := f.T.WebViewAt(stageCenter); got != nil {
				t.Fatalf("web view at the stage = %v, want none", got)
			}
		})
	}
}

func TestEmptyHTMLPreviewMakesNoPage(t *testing.T) {
	f := previewChat(t, map[string][]byte{"blank.html": []byte(" \n")}, "blank.html")
	m := &pageMaker{page: &ui.TestWebView{}}
	f.view.SetPageMaker(m.make)
	f.openPreview("blank.html")
	f.wantShown(locales.ChatPreviewEmpty())
	if len(m.html) != 0 {
		t.Fatalf("pages made for an empty file: %q", m.html)
	}
}

func TestDecodeText(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []byte
		want string
		ok   bool
	}{
		{"utf-8 with a byte order mark", []byte("\xef\xbb\xbf你好 world"), "你好 world", true},
		{"gb18030", []byte{0xc4, 0xe3, 0xba, 0xc3}, "你好", true},
		{"utf-16le", []byte{0xff, 0xfe, 0x60, 0x4f, 0x7d, 0x59}, "你好", true},
		{"utf-16be", []byte{0xfe, 0xff, 0x4f, 0x60, 0x59, 0x7d}, "你好", true},
		{"line endings", []byte("a\r\nb\rc\n"), "a\nb\nc\n", true},
		{"binary", []byte{0x89, 'P', 'N', 'G', 0x00, 0x01}, "", false},
		{"no encoding fits", []byte{'a', 0xff}, "", false},
		{"empty", nil, "", true},
	} {
		got, ok := chat.DecodeText(tc.data)
		if got != tc.want || ok != tc.ok {
			t.Errorf("%s: decodeText = %q, %v; want %q, %v", tc.name, got, ok, tc.want, tc.ok)
		}
	}
}

func TestFenceCode(t *testing.T) {
	if got := chat.FenceCode("let a = 1\n", "ts"); got != "```ts\nlet a = 1\n```" {
		t.Errorf("fenceCode = %q", got)
	}
	if got := chat.FenceCode("a ```` b", "md"); got != "`````md\na ```` b\n`````" {
		t.Errorf("fenceCode with backticks = %q", got)
	}
}

func previewChat(t *testing.T, media map[string][]byte, names ...string) *fixture {
	t.Helper()
	m := withAttachments(message("m1", "worker", "w1", "Files.", time.Now().Add(-time.Hour)), names...)
	return newFixture(t, wideW, wideH, "w1", attached(media, m))
}

func (f *fixture) openPreview(name string) {
	f.t.Helper()
	f.click(locales.ChatPreviewFile(name))
	f.wantShown(locales.ChatClosePreview())
	f.Fix.Await(f.t, func() bool {
		f.T.Frame()
		return !f.shows(locales.ChatPreviewLoading())
	})
	f.settleMotion()
}

func (f *fixture) showsPrefix(prefix string) bool {
	for _, s := range f.T.Texts() {
		if strings.HasPrefix(s, prefix) {
			return true
		}
	}
	return false
}

func TestMarkdownPreviewRenders(t *testing.T) {
	const name = "m1_notes.md"
	f := previewChat(t, map[string][]byte{name: []byte("# Release notes\r\n\r\n- Preview **text** files\r\n")}, "uploads/"+name)
	o := &opener{}
	f.view.SetOpener(o.open)
	f.view.SetRevealer(o.open)
	f.openPreview(name)
	f.wantShown("Release notes", locales.ChatDownload())
	if f.showsPrefix("# Release") {
		t.Fatal("the markdown source is shown, want it rendered")
	}
	if n := len(o.paths()); n != 0 {
		t.Fatalf("previewing launched %q, want nothing opened", o.paths())
	}
	if entries, _ := os.ReadDir(f.Fix.DownloadDir); len(entries) != 0 {
		t.Fatalf("downloads entries = %v, want a preview to leave Downloads alone", entries)
	}

	f.press(ui.KeyEscape)
	f.wantHidden(locales.ChatClosePreview())
	f.openPreview(name)
	f.wantShown("Release notes")
	if n := f.mediaGets(name); n != 1 {
		t.Fatalf("%d downloads of %s, want reopening to reuse the first read", n, name)
	}
}

func TestPreviewHidesTheStoredID(t *testing.T) {
	const shown = "notes.md"
	stored := "26d63ea6-656b-433d-9553-6ffa5da48555_" + shown
	f := previewChat(t, map[string][]byte{stored: []byte("# Release notes\n")}, "uploads/"+stored)
	f.wantShown(shown)
	f.openPreview(shown)
	f.wantShown("Release notes")
	if n := f.countText(shown); n < 2 {
		t.Fatalf("%q shown %d times, want it on the chip and the preview bar", shown, n)
	}
	f.wantHidden(stored)
}

func TestTextPreviewDecodesAndKeepsLines(t *testing.T) {
	gbk := []byte{0xc4, 0xe3, 0xba, 0xc3, '\r', '\n', 'o', 'k'}
	f := previewChat(t, map[string][]byte{"gbk.txt": gbk}, "gbk.txt")
	f.openPreview("gbk.txt")
	f.wantShown("你好\nok")
}

func TestCodePreviewHighlights(t *testing.T) {
	src := "package main\n\nfunc main() {}\n"
	f := previewChat(t, map[string][]byte{"main.go": []byte(src)}, "main.go")
	f.openPreview("main.go")
	f.wantShown(locales.ArcCodeBlockRegion("go"))
}

func TestLargeCodePreviewIsPlainText(t *testing.T) {
	line := "export const value = 1\n"
	src := strings.Repeat(line, chat.RenderLimit/len(line)+1)
	f := previewChat(t, map[string][]byte{"big.ts": []byte(src)}, "big.ts")
	f.openPreview("big.ts")
	f.wantHidden(locales.ArcCodeBlockRegion("ts"))
	if !f.showsPrefix(line) {
		t.Fatalf("plain text of big.ts is not shown; texts %q", f.T.Texts())
	}
}

func TestLargeMarkdownPreviewIsPlainText(t *testing.T) {
	line := "# Heading\n"
	src := strings.Repeat(line, chat.RenderLimit/len(line)+1)
	f := previewChat(t, map[string][]byte{"big.md": []byte(src)}, "big.md")
	f.openPreview("big.md")
	if !f.showsPrefix(line) {
		t.Fatalf("the source of big.md is not shown as plain text; texts %q", f.T.Texts())
	}
}

func TestPreviewLinkAndTableOpenAbove(t *testing.T) {
	url := "https://example.com/guide"
	doc := "Read [the guide](" + url + ").\n\n| h1 | h2 |\n| --- | --- |\n| a | b |\n"
	f := previewChat(t, map[string][]byte{"doc.md": []byte(doc)}, "doc.md")
	f.openPreview("doc.md")
	f.clickLink("the guide")
	f.wantShown(locales.ChatLinkTitle())
	f.click(locales.ChatLinkOpen())
	if opened := f.T.OpenedURLs(); len(opened) != 1 || opened[0] != url {
		t.Fatalf("opened %q, want %q", opened, url)
	}
	f.wantHidden(locales.ChatLinkTitle())
	f.wantShown(locales.ChatClosePreview())

	f.click(locales.TableFullscreen())
	if n := f.count("h1"); n != 2 {
		t.Fatalf("%d header cells with the table in full screen, want 2; texts %q", n, f.T.Texts())
	}
	f.click(locales.ArcDialogClose())
	if n := f.count("h1"); n != 1 {
		t.Fatalf("%d header cells after closing the full-screen table, want 1", n)
	}
	f.wantShown(locales.ChatClosePreview())
}

func TestPreviewTooLargeOffersDownload(t *testing.T) {
	data := []byte(strings.Repeat("a", chat.PreviewLimit+1))
	f := previewChat(t, map[string][]byte{"big.log": data, "a.txt": []byte("hello")}, "big.log", "a.txt")
	o := &opener{}
	f.view.SetOpener(o.open)
	f.view.SetRevealer(o.open)
	f.openPreview("a.txt")
	bar := f.countText(locales.ChatDownload())
	f.press(ui.KeyEscape)
	f.openPreview("big.log")
	f.wantShown(locales.ChatPreviewTooLargeTitle(), locales.ChatPreviewTooLarge())
	if n := f.countText(locales.ChatDownload()); bar == 0 || n != 2*bar {
		t.Fatalf("download shown %d times, want the bar's %d twice over with the notice's button", n, bar)
	}
	f.click(locales.ChatDownload())
	want := filepath.Join(f.Fix.DownloadDir, "big.log")
	f.Fix.Await(t, func() bool {
		info, err := os.Stat(want)
		return err == nil && info.Size() == int64(len(data))
	})
	f.settleMotion()
	f.wantShown(locales.FileSavedToDownloads(), locales.ChatClosePreview())
	if n := len(o.paths()); n != 0 {
		t.Fatalf("downloading launched %q, want the file only saved", o.paths())
	}
}

func TestPreviewUnsupportedAndEmpty(t *testing.T) {
	f := previewChat(t, map[string][]byte{
		"binary.txt": {0x89, 'P', 'N', 'G', 0x00, 0x01},
		"empty.txt":  {},
	}, "binary.txt", "empty.txt")
	f.openPreview("binary.txt")
	f.wantShown(locales.ChatPreviewUnsupportedTitle())
	f.press(ui.KeyEscape)
	f.openPreview("empty.txt")
	f.wantShown(locales.ChatPreviewEmpty())
}

func TestPreviewFailureRetries(t *testing.T) {
	f := previewChat(t, nil, "late.md")
	f.openPreview("late.md")
	f.wantShown(locales.ChatPreviewFailedTitle())
	f.Fake.Update(func(st *fakeapi.State) { st.Media["late.md"] = []byte("# Arrived") })
	f.click(locales.CommonRetry())
	f.Fix.Await(t, func() bool {
		f.T.Frame()
		return f.shows("Arrived")
	})
	f.wantHidden(locales.ChatPreviewFailedTitle())
}

func TestPreviewDownloadFailureToasts(t *testing.T) {
	f := previewChat(t, nil, "gone.md")
	f.openPreview("gone.md")
	f.click(locales.ChatDownload())
	f.Fix.Await(t, func() bool { return f.mediaGets("gone.md") == 2 })
	f.settleMotion()
	f.wantShown(locales.FileSaveFailed())
	f.wantHidden(locales.FileSavedToDownloads(), locales.FileOpenFailed())
}

func TestPreviewClosesFromButtonAndBackdrop(t *testing.T) {
	f := previewChat(t, map[string][]byte{"a.txt": []byte("hello")}, "a.txt")
	f.openPreview("a.txt")
	f.click(locales.ChatClosePreview())
	f.wantHidden(locales.ChatClosePreview())

	f.openPreview("a.txt")
	r, ok := f.T.Find("hello")
	if !ok {
		t.Fatalf("preview text not shown; texts %q", f.T.Texts())
	}
	f.T.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	f.settleMotion()
	f.wantShown(locales.ChatClosePreview())

	f.T.ClickAt(ui.Point{X: lightboxEdge, Y: wideH / 2})
	f.settleMotion()
	f.wantHidden(locales.ChatClosePreview())
}
