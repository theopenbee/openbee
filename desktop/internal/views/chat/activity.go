package chat

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	activityGap    = 12
	activityButton = 4
)

type activityState struct {
	chatStatus
	run string
}

func isBusy(kind model.StatusKind) bool {
	return kind == model.StatusRunning || kind == model.StatusThinking || kind == model.StatusQueued
}

func (v *View) activityBar(tk theme.Tokens, p pane) {
	state := ui.NewMemo(store.Get(v.s, func() activityState {
		act := v.activity(p.cid)
		kind, ahead := model.ChatStatus(act, p.workerRef())
		st := activityState{chatStatus: chatStatus{kind: kind, ahead: ahead}}
		if act.State == stateRunning && !v.detached {
			st.run = act.ExecutionID
		}
		return st
	}))
	busy := func() bool { return isBusy(state.Get().kind) }
	ui.Show(busy, func() {
		ui.Column().Style(style.NoShrink(true), style.Background(tk.Background)).Children(func() {
			column(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(activityGap), style.Padding(0, 0, activityGap, 0)).Children(func() {
					v.workerAvatar(tk, p, kit.AvatarSM)
					ui.DynamicOn(state.Get, func(st activityState) {
						kit.Shimmer(statusText(st.kind, st.ahead)).Role(ui.RoleStatus)
						if st.run != "" {
							ui.Box().Style(style.Grow(1))
							kit.Button(tk, locales.ExecutionShow(), kit.ButtonOpts{Variant: kit.Ghost, Size: kit.SizeSM, Icon: "list-tree"}).
								Style(style.NoShrink(true), style.Margin(-activityButton, 0, -activityButton, 0)).OnClick(func() { v.showRun(p.cid, st.run) })
						}
					})
				})
			})
		})
	})
}

func (v *View) showRun(cid, executionID string) {
	v.nav.Push(route.ChatRun(route.Param(cid), executionID))
}
