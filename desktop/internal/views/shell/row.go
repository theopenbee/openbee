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
	rowPadX       = 12
	rowPadY       = 10
	rowContentGap = 12
	lineGap       = 2
	lineInnerGap  = 8
	previewHeight = 20
	nameSize      = 14
	metaSize      = 12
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
	beeBusy  bool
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
	} else {
		e.beeBusy = conv.Activity.State == "running" || conv.Activity.State == "queued"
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
		style.Background(tk.SurfaceMuted.Alpha(0)), style.Hover(style.Background(tk.SurfaceMuted)), style.Pressed(style.Background(tk.SurfaceMuted)),
		style.When(func() bool { return active.Is(e.id) },
			style.Background(tk.AccentSubtle), style.Hover(style.Background(tk.AccentSubtle)), style.Pressed(style.Background(tk.AccentSubtle))),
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
				return kit.AvatarData{ID: e.workerID, Name: e.name, Status: w.Status, Image: sh.s.AvatarImage(w.Avatar)}
			}), kit.AvatarMD, true)
		} else {
			kit.LiveBeeAvatar(tk, kit.AvatarMD, store.Get(sh.s, func() bool {
				return e.beeBusy || sh.s.Chat(api.BeeConversation).BeeBusy
			}))
		}
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(lineGap)).Children(func() {
			ui.Row().Style(style.Align(style.Baseline), style.Gap(lineInnerGap)).Children(func() {
				ui.Text(name).Style(style.FontSize(nameSize), style.FontWeight(style.Weight(mediumWeight)), style.TextColor(tk.Foreground), style.SingleLine(true), style.MinWidth(0))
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
				ui.Text(func() string { return previewText(e.preview) }).Style(style.FontSize(metaSize), style.TextColor(color), style.SingleLine(true), style.MinWidth(0))
				if e.unread > 0 {
					kit.SmallBadge(tk, model.BadgeText(e.unread), kit.ToneInfo).Style(style.MarginStart(style.AutoMargin))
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
