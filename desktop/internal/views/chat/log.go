package chat

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	columnPadNarrow = 16
	columnPadWide   = 24
	logPadTop       = 24
	logPadTopWide   = 40
	logPadBottom    = 32
	groupGap        = 20
	continueGap     = 4
	dividerGap      = 32
	loadMoreBelow   = 32
	loadMoreGap     = 8
	bodySize        = 14
	stateGap        = 12
	skeletonGap     = 32
	skeletonLineGap = 8
	skeletonBubble  = 44
	skeletonName    = 12
	skeletonNameW   = 48
	skeletonLine    = 16
)

var skeletonBlocks = []struct {
	bubble float32
	lines  []float32
}{
	{40, []float32{100, 80, 60}},
	{100.0 / 3, []float32{100 * 11 / 12.0, 100 * 2 / 3.0}},
}

type logState int

const (
	logMessages logState = iota
	logLoading
	logFailed
	logIntro
	logEmpty
)

type logItem struct {
	model.Message
	starts, ends bool
}

func windowWidth() func() float32 {
	size := ui.Current().Size()
	return func() float32 { return size.Get().Width }
}

func columnPad() func() float32 {
	width := windowWidth()
	return func() float32 {
		if width() >= theme.BreakComposer {
			return columnPadWide
		}
		return columnPadNarrow
	}
}

func column(body func()) ui.Element {
	pad := columnPad()
	return ui.Column().Style(style.Align(style.Center)).Children(func() {
		ui.Column().Style(style.Width(style.Percent(100)), style.MaxWidth(theme.ChatColumnMax), style.PaddingX(pad)).Children(body)
	})
}

func sameMessages(a, b []model.Message) bool {
	return len(a) == len(b) && (len(a) == 0 || &a[0] == &b[0])
}

func (v *View) log(tk theme.Tokens, p pane) {
	ch := p.ch
	workers := v.s.Workers
	msgs := ui.NewMemoFunc(store.Get(v.s, func() []model.Message { return ch.List.Msgs }), sameMessages)
	state := ui.NewMemo(store.Get(v.s, func() logState {
		switch {
		case len(ch.List.Msgs) > 0:
			return logMessages
		case !ch.Loaded && ch.Err == nil || !workers.Loaded && workers.Err == nil:
			return logLoading
		case !ch.Loaded:
			return logFailed
		case !p.bee():
			return logIntro
		}
		return logEmpty
	}))
	ui.DynamicOn(state.Get, func(st logState) {
		if st != logMessages {
			p.cs.scroll = ui.NewScrollState()
			p.cs.list = nil
		}
		switch st {
		case logMessages:
			v.messages(tk, p, msgs)
		case logLoading:
			logSkeleton(tk)
		case logFailed:
			logStatus(func() {
				ui.Text(locales.CommonLoadError()).Style(style.FontSize(bodySize), style.TextColor(tk.TextSecondary))
				kit.Button(tk, locales.CommonRetry(), kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM}).OnClick(ch.Refresh)
			})
		case logIntro:
			logStatus(func() { v.workerIntro(tk, p.worker) })
		default:
			logStatus(func() {
				kit.EmptyState(tk, "", locales.ChatNoMessagesTitle(), locales.ChatNoMessagesDescription(), nil)
			})
		}
	})
}

func logTop() func() float32 {
	width := windowWidth()
	return func() float32 {
		if width() >= theme.BreakTwoPane {
			return logPadTopWide
		}
		return logPadTop
	}
}

func logStatus(body func()) {
	ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Overflow(style.Clip), style.PaddingTop(logTop()), style.PaddingBottom(logPadBottom)).Children(func() {
		column(func() {
			ui.Column().Style(style.Align(style.Center), style.Gap(stateGap)).Children(body)
		}).Style(style.Grow(1), style.Justify(style.Center))
	})
}

func logSkeleton(tk theme.Tokens) {
	ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Overflow(style.Clip), style.PaddingTop(logTop()), style.PaddingBottom(logPadBottom)).Children(func() {
		column(func() {
			ui.Column().Style(style.Gap(skeletonGap)).Children(func() {
				for _, block := range skeletonBlocks {
					ui.Row().Style(style.Justify(style.End)).Children(func() {
						kit.SkeletonBar(tk, 0, skeletonBubble).Style(style.Width(style.Percent(block.bubble)))
					})
					ui.Column().Style(style.Gap(skeletonLineGap)).Children(func() {
						kit.SkeletonBar(tk, skeletonNameW, skeletonName)
						for _, line := range block.lines {
							kit.SkeletonBar(tk, 0, skeletonLine).Style(style.Width(style.Percent(line)))
						}
					})
				}
			})
		})
	})
}

type moreState struct {
	hasMore, shown bool
	y              float32
}

func (v *View) messages(tk theme.Tokens, p pane, msgs *ui.Memo[[]model.Message]) {
	ch, cs := p.ch, p.cs
	scroll := cs.scroll
	items := ui.NewMemoFunc(func() []logItem {
		ms := msgs.Get()
		out := make([]logItem, len(ms))
		for i := range ms {
			out[i] = logItem{Message: ms[i], starts: model.StartsGroup(ms, i), ends: i+1 >= len(ms) || model.StartsGroup(ms, i+1)}
		}
		return out
	}, nil)
	hasMore := ui.NewMemo(store.Get(v.s, func() bool { return ch.List.HasMore }))
	failed := ui.NewMemo(store.Get(v.s, func() bool { return ch.OlderErr != nil && !ch.LoadingOlder }))
	area := func() float32 {
		if !cs.moreSpace.Get() {
			return 0
		}
		return loadMoreHeight(failed.Get())
	}
	var list *ui.ListElement[logItem, string]
	ui.Watch(func() moreState {
		st := moreState{hasMore: hasMore.Get(), shown: cs.moreSpace.Get()}
		if !st.hasMore && st.shown {
			st.y = scroll.Y()
		}
		return st
	}, func(st, _ moreState) {
		switch {
		case st.hasMore:
			cs.moreSpace.Set(true)
			return
		case !st.shown:
			return
		}
		h := loadMoreHeight(failed.Peek())
		switch {
		case list != nil && list.AtEnd():
		case st.y >= h:
			scroll.ScrollTo(scroll.X(), st.y-h)
		default:
			return
		}
		cs.moreSpace.Set(false)
	})
	rows := rowContext{pane: p, tk: tk, msgs: msgs}
	top := logTop()
	list = ui.List(items, func(it logItem) string { return it.ID }, func(it logItem, r ui.ListRow) {
		v.row(rows, it, r, func() bool { return hasMore.Get() && r.Index() == 0 }, area, failed)
	}).FollowEnd().FollowAnimation(ui.Smooth).
		Style(style.Grow(1), style.MinHeight(0), style.PaddingTop(func() float32 { return top() + area() }), style.PaddingBottom(logPadBottom))
	ui.Watch(scroll.Y, func(_, _ float32) {
		if ms := msgs.Peek(); len(ms) > 1 {
			cs.held.Set(ms[1].ID)
		}
	})
	held := ui.NewMemo(func() int {
		key := cs.held.Get()
		for i, it := range items.Get() {
			if key != "" && it.ID == key {
				return i
			}
		}
		return -1
	})
	list.HoldRow(func() (int, float32, bool) {
		i := held.Peek()
		return i, 0, i >= 0
	})
	list.TrackScroll(scroll)
	cs.list = list
}

func loadMoreHeight(failed bool) float32 {
	h := float32(theme.ControlSM + loadMoreBelow)
	if failed {
		h += bodySize*theme.BodyLineHeight + loadMoreGap
	}
	return h
}

func (v *View) loadMore(tk theme.Tokens, p pane, area func() float32, failed *ui.Memo[bool]) {
	ch := p.ch
	ui.Column().Style(style.Position(style.Absolute), style.Top(func() float32 { return -area() }), style.Left(0), style.Right(0),
		style.Height(func() float32 { return area() - loadMoreBelow }), style.Align(style.Center), style.Justify(style.End), style.Gap(loadMoreGap)).Children(func() {
		ui.Show(failed.Get, func() {
			ui.Text(locales.ChatLoadMoreFailed()).Style(style.FontSize(bodySize), style.TextColor(tk.Danger)).Role(ui.RoleStatus)
		})
		label := store.Get(v.s, func() string {
			if ch.OlderErr != nil {
				return locales.CommonRetry()
			}
			return locales.ChatLoadMore()
		})
		kit.Button(tk, label, kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM, Loading: store.Get(v.s, func() bool { return ch.LoadingOlder })}).
			OnClick(ch.LoadOlder)
	})
}

func (v *View) row(rc rowContext, it logItem, r ui.ListRow, first func() bool, area func() float32, failed *ui.Memo[bool]) {
	column(func() {
		ui.Show(first, func() { v.loadMore(rc.tk, rc.pane, area, failed) })
		if it.Kind == kindReset {
			divider(rc.tk, it.TS)
		} else {
			v.message(rc, it)
		}
		ui.Box().Style(style.NoShrink(true), style.Height(func() float32 {
			ms, i := rc.msgs.Get(), r.Index()
			if i+1 < len(ms) {
				return spaceBefore(ms, i+1)
			}
			return 0
		}))
	})
}

func spaceBefore(msgs []model.Message, i int) float32 {
	m := msgs[i]
	switch {
	case m.Kind == kindReset:
		return dividerGap
	case m.Sender.Type == senderUser && !model.StartsGroup(msgs, i):
		return continueGap
	}
	return groupGap
}
