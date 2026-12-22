package chat

import (
	"context"
	"errors"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/l10n"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	resetBodyGap  = 16
	taskListMax   = 256
	taskListGap   = 8
	taskCardPadX  = 12
	taskCardPadY  = 10
	taskCardGap   = 6
	taskCardLines = 2
)

type resetView struct {
	conflict bool
	tasks    []api.ActiveTask
	err      error
}

type resetKey struct {
	conflict bool
	tasks    int
	err      string
}

type resetState struct {
	open *ui.Signal[bool]
	view *ui.Signal[resetView]
}

func newResetState() resetState {
	return resetState{open: ui.NewSignal(false), view: ui.NewSignalFunc(resetView{}, nil)}
}

func (r resetState) show() {
	r.view.Set(resetView{})
	r.open.Set(true)
}

func (r resetState) close() {
	r.open.Set(false)
	r.view.Set(resetView{})
}

func (r resetState) key() resetKey {
	st := r.view.Get()
	k := resetKey{conflict: st.conflict, tasks: len(st.tasks)}
	if st.err != nil {
		k.err = st.err.Error()
	}
	return k
}

func (v *View) resetDialog(tk theme.Tokens, p pane) {
	r, ch := p.cs.reset, p.ch
	clearing := store.Get(v.s, func() bool { return ch.Clearing })
	ui.DynamicOn(r.key, func(resetKey) {
		st := r.view.Peek()
		description := locales.ChatNewConversationConfirm()
		switch {
		case st.conflict:
			description = locales.ChatNewConversationActive()
		case isBee(p.cid):
			description = locales.ChatNewConversationConfirmBee()
		}
		var body func()
		if len(st.tasks) > 0 || st.err != nil {
			body = func() {
				ui.Column().Style(s.Gap(resetBodyGap)).Children(func() {
					if len(st.tasks) > 0 {
						activeTaskList(tk, st.tasks)
					}
					if st.err != nil {
						kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: locales.ChatNewConversationFailed(), Body: l10n.ErrorText(st.err)})
					}
				})
			}
		}
		kit.Dialog(tk, r.open, kit.DialogOpts{
			Title:       locales.ChatNewConversation(),
			Description: description,
			Locked:      clearing,
			Footer: func() {
				kit.Button(tk, locales.CommonCancel(), kit.ButtonOpts{Variant: kit.Secondary, Disabled: clearing}).
					OnClick(func() { r.open.Set(false) })
				if st.conflict {
					kit.Button(tk, locales.ChatStopAndRestart(), kit.ButtonOpts{Variant: kit.Danger, Loading: clearing}).
						OnClick(func() { v.clear(p, true) })
					return
				}
				kit.Button(tk, locales.ChatNewConversation(), kit.ButtonOpts{Variant: kit.Primary, Loading: clearing}).
					OnClick(func() { v.clear(p, false) })
			},
		}, body)
	})
}

func (v *View) clear(p pane, force bool) {
	r, cs := p.cs.reset, p.cs
	p.ch.Clear(force, func(tasks []api.ActiveTask, err error) {
		switch {
		case err == nil:
			r.open.Set(false)
			cs.scrollToEnd()
		case errors.Is(err, context.Canceled):
			r.open.Set(false)
		case tasks != nil:
			r.view.Set(resetView{conflict: true, tasks: tasks})
		default:
			st := r.view.Peek()
			st.err = err
			r.view.Set(st)
		}
	})
}

func activeTaskList(tk theme.Tokens, tasks []api.ActiveTask) {
	ui.ScrollView().Style(s.MaxHeight(taskListMax)).Children(func() {
		ui.Column().Style(s.Gap(taskListGap)).Children(func() {
			for _, task := range tasks {
				ui.Column().Style(s.Align(s.Start), s.Gap(taskCardGap), s.Padding(taskCardPadY, taskCardPadX), s.Radius(theme.RadiusInset), s.BorderWidth(1), s.BorderColor(tk.Border), s.Background(tk.SurfaceMuted)).Children(func() {
					ui.Text(task.Instruction).Style(s.FontSize(bodySize), s.TextColor(tk.Foreground), s.MaxLines(taskCardLines))
					if label := taskTypeLabel(task.Type); label != "" {
						kit.SmallBadge(tk, label, kit.ToneNeutral)
					}
				})
			}
		})
	})
}
