package shell

import (
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views/shortcuts"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	clockInterval = time.Minute
	skeletonRows  = 4
	headerGap     = 8
	listPadX      = 12
	listPadBottom = 12
	rowGap        = 2
	noteGap       = 12
	notePadX      = 12
	notePadY      = 16
	bodySize      = 14
	footerPad     = theme.SidebarPad
	footerGap     = 8
	nameBarWidth  = 96
	nameBarHeight = 14
	textBarWidth  = 160
	textBarHeight = 12
	skeletonGap   = 8
	hintKey       = ""
)

type listStatus int

const (
	listLoading listStatus = iota
	listFailed
	listReady
)

type list struct {
	query    *ui.Signal[string]
	revealed string
	el       *ui.ListElement[entry, string]
}

type revealTarget struct {
	id    string
	index int
}

func newList() *list {
	return &list{query: ui.NewSignal("")}
}

func (l *list) reset() {
	l.query.Set("")
	l.revealed = ""
	if l.el != nil && l.el.Valid() {
		l.el.ScrollTo(0, style.Start)
	}
}

func (sh *Shell) visible(query string) ([]api.ConversationSummary, map[string]api.Worker) {
	byID := sh.s.WorkerMap()
	return model.FilterConversations(model.SortConversations(model.VisibleConversations(sh.s.Conversations.Data, byID), byID), byID, query), byID
}

func (sh *Shell) rows() []api.ConversationSummary {
	if sh.status() != listReady {
		return nil
	}
	rows, _ := sh.visible(sh.list.query.Peek())
	return rows
}

func (sh *Shell) listView(tk theme.Tokens, param func() string, active *ui.Memo[string]) {
	ui.Watch(store.Get(sh.s, sh.s.Revision), func(uint64, uint64) {
		sh.s.Conversations.Ensure()
		sh.s.Workers.Ensure()
	})
	ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Background(tk.Background)).Children(func() {
		sh.listHeader(tk, param)
		sh.listBody(tk, param, active)
		ui.Row().Style(style.NoShrink(true), style.Justify(style.SpaceBetween), style.Gap(footerGap), style.Padding(footerPad), style.BorderColor(tk.BorderSubtle), style.BorderWidth(1, 0, 0, 0)).Children(func() {
			sh.account.View()
			kit.IconButton(tk, "settings", locales.NavSettings(), kit.ButtonOpts{Variant: kit.Ghost, Size: kit.SizeSM, Shortcut: shortcuts.OpenSettings.Text()}).
				Style(style.MarginStart(style.AutoMargin)).OnClick(sh.settings)
		})
	})
}

func (sh *Shell) listHeader(tk theme.Tokens, param func() string) {
	bar := ui.Current().TitleBar()
	top := func() float32 { return max(listPadX, bar.Get().Height+headerGap) }
	ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(headerGap), style.PaddingTop(top), style.PaddingX(listPadX), style.PaddingBottom(listPadX)).DragWindow().Children(func() {
		kit.SearchField(tk, sh.list.query, locales.ChatSearch(), locales.ChatSearch()).Style(style.Grow(1), style.MinWidth(0))
		kit.IconButton(tk, "plus", locales.ChatNewWorker(), kit.ButtonOpts{Variant: kit.Ghost, Shortcut: shortcuts.NewWorker.Text()}).
			OnClick(func() { sh.openNewWorker(param()) })
	})
}

func (sh *Shell) status() listStatus {
	convs, workers := sh.s.Conversations, sh.s.Workers
	switch {
	case pending(convs.Loaded, convs.Err) || pending(workers.Loaded, workers.Err):
		return listLoading
	case failed(convs.Loaded, convs.Err) || failed(workers.Loaded, workers.Err):
		return listFailed
	}
	return listReady
}

func (sh *Shell) listBody(tk theme.Tokens, param func() string, active *ui.Memo[string]) {
	ui.DynamicOn(store.Get(sh.s, sh.status), func(st listStatus) {
		switch st {
		case listLoading:
			listSkeleton(tk)
		case listFailed:
			note(tk, locales.CommonLoadError(), func() {
				kit.Button(tk, locales.CommonRetry(), kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM}).OnClick(sh.retry)
			})
		default:
			sh.conversations(tk, param, active)
		}
	})
}

func (sh *Shell) entries() []entry {
	rows, byID := sh.visible(sh.list.query.Get())
	out := make([]entry, 0, len(rows)+1)
	for _, conv := range rows {
		out = append(out, newEntry(conv, byID))
	}
	if len(byID) == 0 {
		out = append(out, entry{hint: true})
	}
	return out
}

func (sh *Shell) conversations(tk theme.Tokens, param func() string, active *ui.Memo[string]) {
	l := sh.list
	items := ui.NewMemoFunc(store.Get(sh.s, sh.entries), slices.Equal)
	selected := ui.NewSelector[string](active)
	clock := kit.Clock(func(time.Time) time.Duration { return clockInterval })
	l.el = ui.List(items, entry.key, func(e entry, _ ui.ListRow) {
		if e.hint {
			note(tk, locales.ChatNoWorkersHint(), func() {
				kit.Button(tk, locales.ChatNewWorker(), kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM, Icon: "plus"}).
					OnClick(func() { sh.openNewWorker(param()) })
			})
			return
		}
		sh.row(tk, e, selected, clock)
	}).KeepOffset(true).Style(style.Grow(1), style.MinHeight(0), style.Gap(rowGap), style.Padding(0, listPadX, listPadBottom, listPadX)).Label(locales.ChatTitle())
	ui.Watch(func() revealTarget {
		id := active.Get()
		return revealTarget{id: id, index: slices.IndexFunc(items.Get(), func(e entry) bool { return !e.hint && e.id == id })}
	}, func(v, _ revealTarget) {
		if v.id == l.revealed || v.index < 0 {
			return
		}
		l.el.ScrollTo(v.index, 0)
		l.revealed = v.id
	})
}

func (sh *Shell) retry() {
	if sh.s.Conversations.Err != nil {
		sh.s.Conversations.Invalidate()
	}
	if sh.s.Workers.Err != nil {
		sh.s.Workers.Invalidate()
	}
}

func pending(loaded bool, err error) bool {
	return !loaded && err == nil
}

func failed(loaded bool, err error) bool {
	return !loaded && err != nil
}

func note(tk theme.Tokens, text string, action func()) {
	ui.Column().Style(style.Align(style.Start), style.Gap(noteGap), style.Padding(notePadY, notePadX)).Children(func() {
		ui.Text(text).Style(style.FontSize(bodySize), style.TextColor(tk.TextSecondary))
		action()
	})
}

func listSkeleton(tk theme.Tokens) {
	ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Gap(rowGap), style.Padding(0, listPadX, listPadBottom, listPadX)).Children(func() {
		for range skeletonRows {
			ui.Row().Style(style.Gap(rowContentGap), style.Padding(rowPadY, rowPadX)).Children(func() {
				kit.SkeletonCircle(tk, avatarSize)
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(skeletonGap)).Children(func() {
					kit.SkeletonBar(tk, nameBarWidth, nameBarHeight)
					kit.SkeletonBar(tk, textBarWidth, textBarHeight).Style(style.MaxWidth(style.Percent(100)))
				})
			})
		}
	})
}
