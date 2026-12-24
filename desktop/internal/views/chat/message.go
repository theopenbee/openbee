package chat

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	metaSize           = 12
	metaGapX           = 8
	metaGapY           = 4
	userMetaBelow      = 8
	senderMetaBelow    = 6
	metaTracking       = -0.08
	avatarColumn       = 20
	systemGlyph        = 12
	bubblePadX         = 12
	bubblePadY         = 8
	bodyLineHeight     = 1.45
	userBubbleShare    = 85
	userBubbleMax      = 576
	userCopyGap        = 4
	senderCopyGap      = 2
	copyTop            = 4
	collapseHeight     = 640
	collapseFade       = 64
	collapsedLines     = 64
	collapsedBytes     = 16 << 10
	collapsedTableRows = 24
	toggleTop          = 4
	togglePadY         = 4
	senderUser         = "user"
	senderBee          = "bee"
	senderWorker       = "worker"
	senderSystem       = "system"
	kindReset          = "reset"
	kindHandoff        = "handoff"
	processLinkGap     = 4
	processLinkPadX    = 6
	processLinkPadY    = 2
	processLinkGlyph   = 12
)

type rowContext struct {
	pane
	tk   theme.Tokens
	msgs *ui.Memo[[]model.Message]
}

type sender struct {
	kind, name, workerID string
	viaBee               bool
}

var (
	revealed = s.Of(s.Opacity(0), s.GroupHover(s.Opacity(1)), s.GroupFocusWithin(s.Opacity(1)))
	metaText = s.Of(s.FontFeatures("tnum"), s.SingleLine(true))
)

func senderDisplay(m api.ChatMessage, cid string, workers map[string]api.Worker) sender {
	chatWorker, inWorkerChat := api.ConversationWorkerID(cid)
	switch m.Sender.Type {
	case senderUser:
		return sender{kind: senderUser, name: locales.ChatYou()}
	case senderBee:
		return sender{kind: senderBee, name: locales.ChatBeeLabel(), viaBee: inWorkerChat}
	case senderWorker:
		id := m.Sender.ID
		if id == "" {
			id = chatWorker
		}
		name := locales.ChatDeletedWorker()
		if w, ok := workers[id]; ok {
			name = w.Name
		}
		return sender{kind: senderWorker, name: name, workerID: id}
	}
	return sender{kind: senderSystem, name: locales.ChatSystem()}
}

func stampText(ts int64) func() string {
	c := ui.Current()
	return func() string { return model.MessageTime(ts, c.Now(), i18n.Locale()) }
}

func (v *View) message(rc rowContext, it logItem) {
	if it.Sender.Type == senderUser {
		v.userMessage(rc, it)
		return
	}
	v.senderMessage(rc, it)
}

func bubbleCorners(it logItem) [4]float32 {
	join := func(alone bool) float32 {
		if alone {
			return theme.RadiusBubble
		}
		return theme.RadiusBubbleJoin
	}
	round := theme.RadiusBubble
	if it.Sender.Type == senderUser {
		return [4]float32{round, join(it.starts), join(it.ends), round}
	}
	return [4]float32{join(it.starts), round, round, join(it.ends)}
}

func (v *View) userMessage(rc rowContext, it logItem) {
	tk, m := rc.tk, it.Message
	ui.Column().Style(s.Align(s.End), s.MinWidth(0)).Group().Children(func() {
		if it.starts && m.TS != 0 {
			ui.Row().Label(locales.ChatYou()).Style(s.Margin(0, 0, userMetaBelow, 0)).Children(func() {
				ui.Text(stampText(m.TS)).Style(s.FontSize(metaSize), s.TextColor(tk.TextMuted), metaText)
			})
		}
		v.attachments(rc.tk, m, true)
		if hasText(m.Content) {
			ui.Column().Style(s.MaxWidth(s.Percent(userBubbleShare)), s.MinWidth(0)).Children(func() {
				ui.Column().Style(s.MaxWidth(userBubbleMax), s.MinWidth(0)).Children(func() {
					v.bubble(rc, it, bodyParts(m.Content, false))
				})
			})
		}
	})
}

func (v *View) senderName(m api.ChatMessage, cid string) func() string {
	return store.Get(v.s, func() string {
		who := senderDisplay(m, cid, nil)
		if who.kind != senderWorker {
			return who.name
		}
		if w, ok := v.s.Worker(who.workerID); ok {
			return w.Name
		}
		return who.name
	})
}

func (v *View) senderMessage(rc rowContext, it logItem) {
	tk, m := rc.tk, it.Message
	who := senderDisplay(m.ChatMessage, rc.cid, nil)
	ui.Column().Style(s.Align(s.Start), s.MinWidth(0)).Group().Children(func() {
		if it.starts || m.ExecutionID != "" {
			ui.Row().Style(s.Align(s.Center), s.MinHeight(avatarColumn), s.MinWidth(0), s.GapX(metaGapX), s.GapY(metaGapY), s.Wrap(true), s.Margin(0, 0, senderMetaBelow, 0), s.FontSize(metaSize), s.LetterSpacing(metaTracking)).Children(func() {
				v.senderAvatar(tk, who)
				ui.Text(v.senderName(m.ChatMessage, rc.cid)).Style(s.FontWeight(s.Weight(mediumWeight)), s.TextColor(tk.Foreground), s.SingleLine(true), s.MinWidth(0))
				if who.viaBee {
					kit.SmallBadge(tk, locales.ChatFromBee(), kit.ToneNeutral)
				}
				if m.TS != 0 {
					ui.Text(stampText(m.TS)).Style(s.TextColor(tk.TextMuted), metaText)
				}
				if m.ExecutionID != "" {
					v.processLink(tk, rc.cid, m.ExecutionID)
				}
			})
		}
		switch {
		case m.Kind == kindHandoff && m.Handoff != nil:
			v.handoffCard(tk, rc.cid, m)
		default:
			v.attachments(tk, m, false)
			if hasText(m.Content) {
				parts := bodyParts(m.Content, true)
				ui.Column().Style(s.MaxWidth(s.Percent(100)), s.MinWidth(0), s.When(hasBlocks(parts), s.AlignSelf(s.Stretch))).Children(func() {
					v.bubble(rc, it, parts)
				})
			}
		}
		v.choices(tk, rc.pane, m)
	})
}

func (v *View) processLink(tk theme.Tokens, cid, executionID string) {
	label := locales.ExecutionShow()
	ui.ButtonBase().Label(label).Style(s.Gap(processLinkGap), s.Align(s.Center), s.Padding(processLinkPadY, processLinkPadX), s.Radius(theme.RadiusControl),
		s.Background(tk.SurfaceMuted.Alpha(0)), s.TextColor(tk.TextSecondary),
		s.Hover(s.Background(tk.SurfaceMuted), s.TextColor(tk.Foreground)),
		s.Pressed(s.Background(tk.SurfaceMuted), s.TextColor(tk.Foreground)),
		revealed, fadeLook,
	).OnClick(func() { v.showRun(cid, executionID) }).Children(func() {
		ui.Icon(icons.Get("list-tree")).Style(s.Width(processLinkGlyph), s.Height(processLinkGlyph))
		ui.Text(label).Style(s.SingleLine(true))
	})
}

func (v *View) senderAvatar(tk theme.Tokens, who sender) {
	switch who.kind {
	case senderBee:
		kit.BeeAvatar(tk, kit.AvatarXS)
	case senderWorker:
		known := ui.NewMemo(store.Get(v.s, func() bool {
			_, ok := v.s.Worker(who.workerID)
			return ok
		}))
		ui.DynamicOn(known.Get, func(known bool) {
			if known {
				kit.WorkerAvatar(tk, v.avatarData(who.workerID), kit.AvatarXS, false)
			} else {
				kit.UnknownAvatar(tk, kit.AvatarXS)
			}
		})
	default:
		ui.Box().Style(s.Width(avatarColumn), s.Height(avatarColumn), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.RadiusPill), s.Background(tk.SurfaceMuted), s.TextColor(tk.TextSecondary)).Children(func() {
			ui.Icon(icons.Get("info")).Style(s.Width(systemGlyph), s.Height(systemGlyph))
		})
	}
}

func (v *View) avatarData(id string) func() kit.AvatarData {
	return store.Get(v.s, func() kit.AvatarData {
		w, _ := v.s.Worker(id)
		return kit.AvatarData{ID: w.ID, Name: w.Name, Status: w.Status, Image: v.s.AvatarImage(w.Avatar)}
	})
}

func (v *View) bubble(rc rowContext, it logItem, parts []bodyPart) {
	tk, m := rc.tk, it.Message
	fill, mine := tk.SurfaceMuted, m.Sender.Type == senderUser
	if mine {
		fill = tk.Ink
	}
	r := bubbleCorners(it)
	ui.Row().Style(s.MinWidth(0), s.Align(s.Start), s.Gap(senderCopyGap)).Children(func() {
		ui.Column().Style(s.MinWidth(0), s.Grow(1), s.Radius(r[0], r[1], r[2], r[3]), s.Background(fill), s.Padding(bubblePadY, bubblePadX)).
			Children(func() { v.expandable(rc, m, parts, fill) })
		button := kit.CopyIconButton(tk, copyText(m, parts), locales.ChatCopyMessage()).Style(revealed)
		if m.Sender.Type == senderUser {
			button.Style(s.Position(s.Absolute), s.Top(copyTop), s.Right(s.Percent(100)), s.X(-userCopyGap))
		} else {
			button.Style(s.Margin(copyTop, 0, 0, 0))
		}
	})
}

func (v *View) expandable(rc rowContext, m model.Message, parts []bodyPart, fill s.Color) {
	tk, cs := rc.tk, rc.cs
	expanded := func() bool { return cs.expanded.Has(m.ID) }
	short, cut := collapseParts(parts)
	clip := !hasBlocks(parts)
	var overflows *ui.Memo[bool]
	ui.Column().Style(s.MinWidth(0), s.Overflow(s.Clip), s.When(func() bool { return clip && !expanded() }, s.MaxHeight(collapseHeight))).Children(func() {
		inner := ui.Column().Style(s.NoShrink(true), s.MinWidth(0)).Children(func() {
			ui.DynamicOn(expanded, func(open bool) {
				if open {
					v.renderParts(rc, m, parts, false)
					return
				}
				v.renderParts(rc, m, short, true)
			})
		})
		size := inner.Size()
		overflows = ui.NewMemo(func() bool {
			if !clip {
				return cut
			}
			return size.Get().Height > collapseHeight || cut && !expanded()
		})
		ui.Show(func() bool { return overflows.Get() && !expanded() }, func() {
			ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0), s.Height(collapseFade),
				ui.GradientFill(ui.LinearGradient{From: fill.Alpha(0), To: fill, Angle: 180}))
		})
	})
	ui.Show(overflows.Get, func() {
		label := func() string {
			if expanded() {
				return locales.CommonShowLess()
			}
			return locales.CommonShowMore()
		}
		ui.ButtonBase().Label(label).Expanded(expanded).Style(s.AlignSelf(s.Start), s.Margin(toggleTop, 0, 0, 0), s.Padding(togglePadY, 0, togglePadY, 0), s.Radius(theme.RadiusControl), s.FontSize(metaSize), s.FontWeight(s.Weight(mediumWeight)),
			s.TextColor(tk.TextSecondary), s.Hover(s.TextColor(tk.Foreground)), s.Pressed(s.TextColor(tk.Foreground)), fadeColors,
		).OnClick(func() {
			if cs.list != nil {
				cs.list.HoldPlace()
			}
			cs.expanded.Toggle(m.ID)
		}).Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
	})
}

func hasText(s string) bool {
	return strings.TrimSpace(s) != ""
}

func collapsedPrefix(src string) (string, bool) {
	return prefixWithin(src, collapsedLines, collapsedBytes)
}

func prefixWithin(src string, maxLines, maxBytes int) (string, bool) {
	if len(src) <= maxBytes && strings.Count(src, "\n") < maxLines {
		return src, false
	}
	d := parser.New(parser.GFM | parser.ExtFootnotes)
	d.Set(src)
	lines, end := 0, 0
	for j := 1; j < d.Block(0).Next; j = d.Block(j).Next {
		b := d.Block(j)
		if lines >= maxLines || b.Start >= maxBytes {
			break
		}
		span := strings.Count(src[b.Start:b.End], "\n") + 1
		if lines+span <= maxLines && b.End <= maxBytes {
			lines, end = lines+span, b.End
			continue
		}
		end = b.End
		if b.Kind != parser.Table && b.Kind != parser.CodeBlock {
			end = cutAt(src, b.Start, b.End, maxLines-lines, maxBytes)
		}
		break
	}
	return src[:end], end < len(src)
}

func cutAt(src string, start, end, lines, maxBytes int) int {
	limit := min(end, maxBytes)
	at := start
	for range lines {
		i := strings.IndexByte(src[at:limit], '\n')
		if i < 0 {
			break
		}
		at += i + 1
	}
	if at > start {
		return at
	}
	at = limit
	for at > start && at < len(src) && !utf8.RuneStart(src[at]) {
		at--
	}
	return at
}
