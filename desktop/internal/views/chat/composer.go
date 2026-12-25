package chat

import (
	"context"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/l10n"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views/shortcuts"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	composerBottom     = 12
	composerBottomWide = 24
	composerBoxPad     = 6
	composerGap        = 4
	composerGapWide    = 4
	composerAlertGap   = 12
	composerLine       = 24
	composerLineWide   = 20
	composerFont       = 16
	composerFontWide   = 14
	composerPadY       = 8
	composerPadYWide   = 6
	composerPadX       = 6
	composerPadXWide   = 6
	composerMin        = theme.ControlMD
	composerMinWide    = theme.ControlSM
	composerPillMax    = composerMin + 2*composerBoxPad + 2
	composerMax        = 160
	composerMaxLines   = 6
	hintSize           = 12
	hintAbove          = 8
	pastedName         = "pasted-%d.png"
)

type composerState struct {
	draft     *ui.Signal[string]
	files     *ui.Signal[[]string]
	failed    *ui.Signal[int]
	sending   *ui.Signal[int]
	caret     int
	selecting bool
	focused   bool
	focus     bool
	input     *ui.TextAreaElement
	mention   *mentionState
}

func newComposerState() *composerState {
	return &composerState{
		draft:   ui.NewSignal(""),
		files:   ui.NewSignalFunc[[]string](nil, slices.Equal[[]string]),
		failed:  ui.NewSignal(0),
		sending: ui.NewSignal(0),
		mention: newMentionState(),
	}
}

func (cm *composerState) clear() {
	cm.draft.Set("")
	cm.files.Set(nil)
	cm.failed.Set(0)
	cm.sending.Set(0)
	cm.mention.reset()
}

func (cm *composerState) focusNow() {
	if cm.input != nil {
		cm.input.Focus()
		return
	}
	cm.focus = true
}

func (cm *composerState) canSend() bool {
	return strings.TrimSpace(cm.draft.Get()) != "" || len(cm.files.Get()) > 0
}

func (cm *composerState) addFiles(paths ...string) {
	files := slices.Clone(cm.files.Peek())
	for _, p := range paths {
		if !slices.Contains(files, p) {
			files = append(files, p)
		}
	}
	cm.files.Set(files)
}

func (cm *composerState) removeFile(path string) {
	cm.files.Set(slices.DeleteFunc(slices.Clone(cm.files.Peek()), func(p string) bool { return p == path }))
}

func (cm *composerState) restore(text string, files []string) {
	if d := cm.draft.Peek(); d != "" {
		text += "\n" + d
	}
	cm.draft.Set(text)
	later := cm.files.Peek()
	cm.files.Set(files)
	cm.addFiles(later...)
}

func (cm *composerState) placeCaret(c *ui.Context, at int) {
	ta := cm.input
	if ta == nil {
		return
	}
	ta.SetTextSelection(at, at)
	c.Post(func() {
		if cm.input == ta {
			ta.SetTextSelection(at, at)
		}
	})
}

func composerWide() func() bool {
	width := windowWidth()
	return func() bool { return width() >= theme.BreakComposer }
}

func (v *View) composer(tk theme.Tokens, p pane) {
	cm := p.cs.composer
	wide := composerWide()
	ui.Column().Style(s.NoShrink(true), s.Background(tk.Background), s.PaddingBottom(func() float32 {
		if wide() {
			return composerBottomWide
		}
		return composerBottom
	})).Children(func() {
		column(func() {
			ui.Show(func() bool { return cm.failed.Get() > 0 }, func() {
				ui.DynamicOn(cm.failed.Get, func(n int) {
					kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: locales.ChatUploadError(n), OnDismiss: func() { cm.failed.Set(0) }}).
						Style(s.Margin(0, 0, composerAlertGap, 0))
				})
			})
			v.composerBox(tk, p, wide)
		})
	})
}

func (v *View) composerBox(tk theme.Tokens, p pane, wide func() bool) {
	cm := p.cs.composer
	over := ui.NewSignal(false)
	gap := func() float32 {
		if wide() {
			return composerGapWide
		}
		return composerGap
	}
	lift := func() float32 {
		if wide() {
			return (composerMinWide - theme.ControlSM) / 2
		}
		return (composerMin - theme.ControlSM) / 2
	}
	box := ui.Column()
	size := box.Size()
	tall := ui.NewMemo(func() bool { return len(cm.files.Get()) > 0 || size.Get().Height > composerPillMax })
	box.Style(s.Radius(theme.RadiusPill), s.When(tall.Get, s.Radius(theme.RadiusSurface)), s.Background(tk.Surface), s.Padding(composerBoxPad), s.BorderWidth(1), s.BorderColor(func() s.Color {
		switch {
		case over.Get():
			return tk.Accent
		case box.FocusWithin():
			return tk.BorderStrong
		}
		return tk.Border
	}), fadeColors).OnFileDragOver(over.Set).OnFileDrop(func(files []string) {
		v.upload(p.cs, files)
	}).Children(func() {
		ui.Show(func() bool { return len(cm.files.Get()) > 0 }, func() {
			chips(tk, cm, wide)
		})
		ui.Row().Style(s.Align(s.End), s.Gap(gap)).Children(func() {
			v.attachButton(tk, p).Style(s.MarginBottom(lift))
			v.input(tk, p, wide)
			v.sendButton(tk, p).Style(s.MarginBottom(lift))
		})
	})
	ui.Show(wide, func() {
		ui.Text(composerHint(p.cid)).Style(s.FontSize(hintSize), s.TextColor(tk.TextMuted), s.SingleLine(true), s.AlignSelf(s.Center), s.MinWidth(0), s.Margin(hintAbove, 0, 0, 0))
	})
}

func (v *View) input(tk theme.Tokens, p pane, wide func() bool) {
	c := ui.Current()
	cm, cs := p.cs.composer, p.cs
	pick := func(narrow, wideValue float32) func() float32 {
		return func() float32 {
			if wide() {
				return wideValue
			}
			return narrow
		}
	}
	font := pick(composerFont, composerFontWide)
	var ta *ui.TextAreaElement
	track := func() {
		if isBee(p.cid) && cm.input == ta {
			v.trackMention(cm)
		}
	}
	ta = ui.TextAreaBase(cm.draft).Placeholder(func() string { return v.placeholder(p) }).Lines(1, composerMaxLines).
		OnTextKey(func(k ui.TextKey) bool {
			took := v.composerKey(c, p, ta, k)
			c.Post(track)
			return took
		}).
		OnPaste(func(text string) bool { return v.paste(c, cs, text) })
	ta.Label(locales.ChatMessageLabel()).FocusRing(false).Style(
		s.FontSize(font), s.LineHeight(func() float32 { return pick(composerLine, composerLineWide)() / font() }), s.TextColor(tk.Foreground),
		s.PaddingY(pick(composerPadY, composerPadYWide)), s.PaddingX(pick(composerPadX, composerPadXWide)),
		s.MinHeight(pick(composerMin, composerMinWide)), s.MaxHeight(composerMax), s.Grow(1), s.MinWidth(0),
	).OnFocus(func(on bool) {
		cm.focused = on
		track()
	}).OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind != ui.PointerMove {
			c.Post(track)
		}
	})
	cm.input = ta
	ui.OnCleanup(func() {
		if cm.input == ta {
			cm.input = nil
			cm.focused = false
		}
	})
	if cm.focus {
		cm.focus = false
		ta.AutoFocus()
	}
	if isBee(p.cid) {
		ui.Watch(cm.draft.Get, func(_, _ string) { track() })
		v.mentionPopup(tk, cm, ta.Element)
	}
}

func (v *View) attachButton(tk theme.Tokens, p pane) ui.Element {
	return kit.IconButton(tk, "paperclip", locales.ChatUploadFile(), kit.ButtonOpts{Variant: kit.Ghost, Size: kit.SizeSM}).
		OnClick(func() { v.attach(p) })
}

func (v *View) sendButton(tk theme.Tokens, p pane) ui.Element {
	cm := p.cs.composer
	disabled := func() bool { return !cm.canSend() || cm.sending.Get() > 0 }
	return kit.IconButton(tk, "arrow-up", locales.ChatSend(), kit.ButtonOpts{Size: kit.SizeSM, Disabled: disabled}).
		OnClick(func() { v.send(p, cm.draft.Peek()) })
}

func (v *View) composerKey(c *ui.Context, p pane, ta *ui.TextAreaElement, k ui.TextKey) bool {
	cm := p.cs.composer
	if ta.Composing() {
		return k.Key == ui.KeyEnter
	}
	if v.mentionKey(c, cm, ta, k) {
		return true
	}
	if dir := stepOf(k); dir != 0 && v.step != nil {
		v.step(dir)
		return true
	}
	if k.Key != ui.KeyEnter || k.Mods != 0 {
		return false
	}
	if v.send(p, k.Text()) {
		k.SetText("")
	}
	return true
}

func (v *View) send(p pane, text string) bool {
	cm := p.cs.composer
	content := strings.TrimSpace(text)
	files := cm.files.Peek()
	if content == "" && len(files) == 0 {
		return false
	}
	cm.draft.Set("")
	cm.files.Set(nil)
	cm.failed.Set(0)
	cm.mention.matches.Set(nil)
	cm.sending.Update(func(n int) int { return n + 1 })
	p.ch.Send(content, files, func(err error) {
		cm.sending.Update(func(n int) int { return n - 1 })
		if err == nil {
			return
		}
		cm.restore(text, files)
		if !errors.Is(err, context.Canceled) {
			v.s.Toast(kit.Toast{Tone: kit.ToneDanger, Title: locales.ChatSendFailed(), Description: l10n.ErrorText(err)})
		}
	})
	v.s.Post(p.cs.scrollToEnd)
	return true
}

func (v *View) upload(cs *convState, paths []string) {
	cm := cs.composer
	cm.failed.Set(0)
	v.s.Upload(paths, func(ok []string, failed int) {
		cm.addFiles(ok...)
		if failed > 0 {
			cm.failed.Set(failed)
		}
	})
}

func (v *View) paste(c *ui.Context, cs *convState, text string) bool {
	if text != "" {
		return false
	}
	data, err := c.Clipboard().Data(transfer.PNG).Read(transfer.PNG)
	if err != nil || len(data) == 0 {
		return false
	}
	cm := cs.composer
	cm.failed.Set(0)
	v.s.UploadBytes(fmt.Sprintf(pastedName, time.Now().Unix()), data, func(path string, err error) {
		if errors.Is(err, context.Canceled) {
			return
		}
		if err != nil {
			log.Printf("chat: upload pasted image: %v", err)
			cm.failed.Set(1)
			return
		}
		cm.addFiles(path)
	})
	return true
}

func (v *View) attach(p pane) {
	pick, cs := v.pick, p.cs
	v.s.Go(func(context.Context) {
		paths, err := pick()
		v.s.Post(func() {
			switch {
			case err != nil:
				log.Printf("chat: pick files: %v", err)
			case len(paths) > 0 && v.convs[p.cid] == cs:
				v.upload(cs, paths)
			}
		})
	})
}

func pickWithDialog() ([]string, error) {
	return mygo.Dialog.Open(mygo.OpenDialogOptions{Multiple: true})
}

func (v *View) placeholder(p pane) string {
	if p.bee() {
		return locales.ChatMessagePlaceholder(locales.ChatBeeLabel())
	}
	return locales.ChatMessagePlaceholder(p.worker.Get().Name)
}

func composerHint(cid string) string {
	if isBee(cid) {
		return locales.ChatComposerHint()
	}
	return locales.ChatComposerHintPlain()
}

func stepOf(k ui.TextKey) int {
	switch {
	case shortcuts.PreviousConversation.Is(k.Mods, k.Key):
		return -1
	case shortcuts.NextConversation.Is(k.Mods, k.Key):
		return 1
	}
	return 0
}
