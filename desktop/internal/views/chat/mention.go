package chat

import (
	"reflect"
	"strings"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/theme"
)

const (
	mentionLimit    = 8
	mentionWidth    = 256
	mentionEdge     = 32
	mentionGap      = 12
	mentionPad      = 8
	mentionListMax  = 288
	mentionRow      = 44
	mentionRowPadX  = 12
	mentionRowGap   = 12
	mentionNameSize = 14
	mentionAppear   = 150 * time.Millisecond
)

type mentionState struct {
	start   int
	query   string
	matches *ui.Signal[[]api.Worker]
	active  *ui.Signal[int]
	reveal  bool
	quiet   bool
	quietAt string
	seen    string
}

func newMentionState() *mentionState {
	return &mentionState{
		matches: ui.NewSignalFunc[[]api.Worker](nil, func(a, b []api.Worker) bool { return reflect.DeepEqual(a, b) }),
		active:  ui.NewSignal(0),
	}
}

func (ms *mentionState) reset() {
	ms.start, ms.query, ms.reveal, ms.quiet, ms.quietAt, ms.seen = 0, "", false, false, "", ""
	ms.matches.Set(nil)
	ms.active.Set(0)
}

func mentionQuery(text string, caret int) (int, string, bool) {
	runes := []rune(text)
	before := runes[:min(max(caret, 0), len(runes))]
	at := -1
	for i := len(before) - 1; i >= 0; i-- {
		if before[i] == '@' {
			at = i
			break
		}
	}
	if at < 0 {
		return 0, "", false
	}
	query := string(before[at+1:])
	if strings.ContainsAny(query, " \n") {
		return 0, "", false
	}
	return at, query, true
}

func mentionCandidates(workers []api.Worker, query string) []api.Worker {
	q := strings.ToLower(query)
	var out []api.Worker
	for _, w := range workers {
		if len(out) == mentionLimit {
			break
		}
		if strings.Contains(strings.ToLower(w.Name), q) {
			out = append(out, w)
		}
	}
	return out
}

func applyMention(text string, start, caret int, name string) (string, int) {
	runes := []rune(text)
	caret = min(max(caret, 0), len(runes))
	start = min(max(start, 0), caret)
	inserted := "@" + name + " "
	return string(runes[:start]) + inserted + string(runes[caret:]), start + utf8.RuneCountInString(inserted)
}

func (v *View) mentionWorkers() []api.Worker {
	if !v.s.Workers.Loaded {
		return nil
	}
	return v.s.Workers.Data
}

func (v *View) trackMention(cm *composerState) {
	ms := cm.mention
	draft := cm.draft.Peek()
	if ta := cm.input; ta != nil {
		start, end := ta.TextSelection()
		cm.caret, cm.selecting = end, start != end
	}
	typed := draft != ms.seen
	ms.seen = draft
	if ms.quiet && draft != ms.quietAt {
		ms.quiet = false
	}
	start, query, ok := mentionQuery(draft, cm.caret)
	open := len(ms.matches.Peek()) > 0
	var matches []api.Worker
	if ok && cm.focused && !cm.selecting && !ms.quiet && (typed || open && start == ms.start && query == ms.query) {
		matches = mentionCandidates(v.mentionWorkers(), query)
	}
	active := ms.active.Peek()
	if start != ms.start || query != ms.query {
		active = 0
	}
	ms.start, ms.query = start, query
	ms.matches.Set(matches)
	ms.active.Set(min(active, max(len(matches)-1, 0)))
}

func (v *View) mentionKey(c *ui.Context, cm *composerState, ta *ui.TextAreaElement, k ui.TextKey) bool {
	ms := cm.mention
	matches := ms.matches.Peek()
	if len(matches) == 0 {
		return false
	}
	if k.Key == ui.KeyEnter && k.Mods&^ui.Shift == 0 {
		return v.pickByKey(c, cm, ta, k)
	}
	if k.Mods != 0 {
		return false
	}
	switch k.Key {
	case ui.KeyUp:
		ms.active.Set(max(ms.active.Peek()-1, 0))
		ms.reveal = true
	case ui.KeyDown:
		ms.active.Set(min(ms.active.Peek()+1, len(matches)-1))
		ms.reveal = true
	case ui.KeyEscape:
		ms.quiet, ms.quietAt = true, k.Text()
		ms.matches.Set(nil)
	case ui.KeyTab:
		return v.pickByKey(c, cm, ta, k)
	default:
		return false
	}
	return true
}

func (v *View) pickByKey(c *ui.Context, cm *composerState, ta *ui.TextAreaElement, k ui.TextKey) bool {
	ms := cm.mention
	text := k.Text()
	_, caret := ta.TextSelection()
	start, query, ok := mentionQuery(text, caret)
	if !ok {
		return false
	}
	matches, active := ms.matches.Peek(), ms.active.Peek()
	if start != ms.start || query != ms.query {
		matches, active = mentionCandidates(v.mentionWorkers(), query), 0
	}
	if len(matches) == 0 {
		return false
	}
	next, at := applyMention(text, start, caret, matches[active].Name)
	ms.seen = next
	ms.matches.Set(nil)
	k.SetText(next)
	cm.placeCaret(c, at)
	return true
}

func (v *View) pickByClick(c *ui.Context, cm *composerState, name string) {
	ms := cm.mention
	next, at := applyMention(cm.draft.Peek(), ms.start, cm.caret, name)
	ms.seen = next
	ms.matches.Set(nil)
	cm.draft.Set(next)
	cm.placeCaret(c, at)
}

func (v *View) mentionPopup(tk theme.Tokens, cm *composerState, anchor ui.Element) {
	ms := cm.mention
	c := ui.Current()
	width := windowWidth()
	ui.Show(func() bool { return len(ms.matches.Get()) > 0 }, func() {
		appear := ui.Keyframes([]ui.Keyframe{{At: 0, Value: 0}, {At: mentionAppear, Value: 1, Ease: easeEnter}})
		ui.AttachTo(anchor, ui.Placement{Side: ui.SideTop, Align: s.Start, Offset: mentionGap}, func(panel ui.Element) {
			panel.Style(theme.LayerText(), s.Width(func() float32 { return min(mentionWidth, width()-mentionEdge) }), s.Padding(mentionPad),
				s.Radius(theme.RadiusPanel), s.Background(tk.SurfaceRaised), s.BorderWidth(1), s.BorderColor(tk.Border), s.TextColor(tk.Foreground),
				theme.Floating.Attr(), ui.LiveOpacity(appear)).KeepFocus()
			ui.ScrollView().Style(s.MaxHeight(mentionListMax)).Children(func() {
				ui.For(ms.matches.Get, func(w api.Worker) string { return w.ID }, func(w api.Worker) {
					v.mentionOption(c, tk, cm, w)
				})
			})
		})
	})
}

func (v *View) mentionOption(c *ui.Context, tk theme.Tokens, cm *composerState, w api.Worker) {
	ms := cm.mention
	active := func() bool {
		matches, i := ms.matches.Get(), ms.active.Get()
		return i < len(matches) && matches[i].ID == w.ID
	}
	b := ui.ButtonBase().Label(w.Name).KeepFocus().Style(
		s.MinHeight(mentionRow), s.PaddingX(mentionRowPadX), s.Gap(mentionRowGap), s.Align(s.Center), s.Justify(s.Start),
		s.Radius(theme.Concentric(theme.RadiusPanel, mentionPad)), s.FontSize(mentionNameSize), s.Cursor(s.CursorPointer),
		s.Background(tk.SurfaceMuted.Alpha(0)), s.When(active, s.Background(tk.SurfaceMuted)),
		s.Hover(s.Background(tk.SurfaceMuted)), s.Pressed(s.Background(tk.SurfaceMuted)), fadeColors,
	)
	b.OnClick(func() { v.pickByClick(c, cm, w.Name) }).Children(func() {
		kit.WorkerAvatar(tk, v.avatarData(w.ID), kit.AvatarSM, true)
		ui.Text(w.Name).Style(s.SingleLine(true), s.MinWidth(0))
	})
	ui.Watch(active, func(on, _ bool) {
		if on && ms.reveal {
			ms.reveal = false
			b.ScrollIntoView(ui.ScrollIntoViewOptions{})
		}
	})
}
