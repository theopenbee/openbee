package shell

import (
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	avatarSize    = 36
	rowPadX       = 8
	rowPadY       = 8
	rowContentGap = 10
	lineGap       = 0
	lineInnerGap  = 8
	previewHeight = 18
	nameSize      = 14
	previewSize   = 13
	metaSize      = 12
	hoverShade    = 0.6
)

const (
	nameTracking    = -0.15
	previewTracking = -0.08
)

var (
	rowFade   = ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.22, 1, 0.36, 1)}
	rowColors = ui.Animate(&ui.Transition{Animation: rowFade, Colors: true})
)

type entry struct {
	id       string
	isWorker bool
	workerID string
	name     string
	preview  model.Preview
	hasLast  bool
	ts       int64
	unread   int
	hint     bool
}

func newEntry(conv api.ConversationSummary, workers map[string]api.Worker) entry {
	e := entry{id: conv.ID, preview: model.ConversationPreview(conv, workers), unread: conv.Unread}
	if w, ok := workers[conv.WorkerID]; ok {
		e.isWorker, e.workerID, e.name = true, w.ID, w.Name
	}
	if last := conv.LastMessage; last != nil {
		e.hasLast, e.ts = true, last.TS
	}
	return e
}

func (e entry) key() string {
	if e.hint {
		return hintKey
	}
	return e.id
}

func (e entry) label() func() string {
	if e.isWorker {
		return func() string { return e.name }
	}
	return locales.ChatBeeLabel
}

func (sh *Shell) row(tk theme.Tokens, e entry, active *ui.Selector[string], clock *ui.Signal[time.Time]) {
	name := e.label()
	b := ui.ButtonBase().Label(name).Role(ui.RoleLink).Style(
		style.Justify(style.Start), style.Align(style.Center), style.Gap(rowContentGap), style.Padding(rowPadY, rowPadX), style.Radius(theme.RadiusControl), style.MinWidth(0),
		style.Background(tk.Selected.Alpha(0)), style.Hover(style.Background(tk.Selected.Alpha(hoverShade))), style.Pressed(style.Background(tk.Selected)),
		style.When(func() bool { return active.Is(e.id) },
			style.Background(tk.Selected), style.Hover(style.Background(tk.Selected)), style.Pressed(style.Background(tk.Selected))),
		rowColors,
	)
	b.OnClick(func() { sh.nav.Push(route.Chat(route.Param(e.id))) })
	b.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress && ev.Clicks == 2 && sh.detach != nil {
			sh.detach(e.id)
		}
	})
	b.Children(func() {
		if e.isWorker {
			kit.WorkerAvatar(tk, store.Get(sh.s, func() kit.AvatarData {
				w, _ := sh.s.Worker(e.workerID)
				status := model.WorkerAvatarStatus(w.Status, sh.s.Activity(e.id))
				return kit.AvatarData{ID: e.workerID, Name: e.name, Status: status, Image: sh.s.AvatarImage(w.Avatar)}
			}), kit.AvatarMD, true)
		} else {
			kit.LiveBeeAvatar(tk, kit.AvatarMD, store.Get(sh.s, func() string {
				return model.BeeAvatarStatus(sh.s.Activity(e.id), sh.s.Chat(api.BeeConversation).BeeBusy)
			}))
		}
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(lineGap)).Children(func() {
			ui.Row().Style(style.Align(style.Baseline), style.Gap(lineInnerGap)).Children(func() {
				ui.Text(name).Style(style.FontSize(nameSize), style.FontWeight(style.Weight(mediumWeight)), style.LetterSpacing(nameTracking), style.TextColor(tk.Foreground), style.SingleLine(true), style.MinWidth(0))
				if e.hasLast {
					ui.Text(func() string { return listTime(e.ts, clock.Get(), i18n.Locale()) }).
						Style(style.FontSize(metaSize), style.TextColor(tk.TextMuted), style.FontFeatures("tnum"), style.SingleLine(true), style.NoShrink(true), style.MarginStart(style.AutoMargin))
				}
			})
			ui.Row().Style(style.Height(previewHeight), style.Gap(lineInnerGap)).Children(func() {
				color := tk.TextSecondary
				if !e.hasLast {
					color = tk.TextMuted
				}
				ui.Text(func() string { return previewText(e.preview) }).Style(style.FontSize(previewSize), style.LetterSpacing(previewTracking), style.TextColor(color), style.SingleLine(true), style.MinWidth(0))
				if e.unread > 0 {
					kit.CountBadge(tk, model.BadgeText(e.unread)).Style(style.MarginStart(style.AutoMargin))
				}
			})
		})
	})
}

func listTime(ts int64, now time.Time, lang string) string {
	text, yesterday := model.ListTime(ts, now, lang)
	if yesterday {
		return locales.ChatYesterday()
	}
	return text
}

func previewText(p model.Preview) string {
	switch p.Kind {
	case model.PreviewHandoff:
		name := p.WorkerName
		if p.WorkerDeleted {
			name = locales.ChatDeletedWorker()
		}
		return locales.ChatHandedOffTo(name)
	case model.PreviewYou:
		return locales.ChatYouPrefix() + previewContent(p)
	}
	return previewContent(p)
}

func previewContent(p model.Preview) string {
	switch p.Media {
	case model.MediaImage:
		return locales.ChatImagePreview()
	case model.MediaFile:
		return locales.ChatFilePreview()
	}
	return p.Text
}
