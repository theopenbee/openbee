package chat

import (
	"context"
	"errors"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/l10n"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
	"github.com/theopenbee/openbee/desktop/internal/views/shortcuts"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	headerPadNarrow = 12
	headerPadWide   = 16
	headerGap       = 10
	backBox         = 32
	backGlyph       = 18
	titleSize       = 14
	titleTracking   = -0.15
	subtitleSize    = 12
	titlePadX       = 8
	actionsGap      = 4
	subtitleJoin    = " · "
)

type chatStatus struct {
	kind  model.StatusKind
	ahead int
}

func (v *View) headerBar(tk theme.Tokens, content func()) {
	c := ui.Current()
	width := windowWidth()
	bar := c.TitleBar()
	narrow := func() bool { return width() < theme.BreakTwoPane }
	pad := func() float32 {
		if narrow() {
			return headerPadNarrow
		}
		return headerPadWide
	}
	start := func() float32 {
		p, left := pad(), bar.Get().Left
		switch {
		case v.detached && left > 0:
			return max(p, left+headerGap)
		case narrow():
			return max(p, left)
		}
		return p
	}
	ui.Row().Style(style.Height(theme.HeaderHeight), style.NoShrink(true), style.Gap(headerGap), style.PaddingStart(start), style.PaddingEnd(pad)).DragWindow().Children(func() {
		if !v.detached {
			ui.Show(narrow, func() { v.backButton(tk) })
		}
		if content != nil {
			content()
		}
	})
}

func (v *View) backButton(tk theme.Tokens) {
	ui.ButtonBase().Label(locales.ChatBack()).Role(ui.RoleLink).Style(style.Width(backBox), style.Height(backBox), style.NoShrink(true), style.Radius(theme.RadiusControl),
		style.Background(tk.SurfaceMuted.Alpha(0)), style.TextColor(tk.TextSecondary),
		style.Hover(style.Background(tk.SurfaceMuted), style.TextColor(tk.Foreground)),
		style.Pressed(style.Background(tk.SurfaceMuted), style.TextColor(tk.Foreground)), fadeColors,
	).OnClick(func() { v.nav.Push(route.ChatPath) }).Children(func() {
		ui.Icon(icons.Get("chevron-left")).Style(style.Width(backGlyph), style.Height(backGlyph))
	})
}

func (p pane) workerRef() *api.Worker {
	if p.bee() {
		return nil
	}
	w := p.worker.Get()
	return &w
}

func (v *View) status(p pane) *ui.Memo[chatStatus] {
	return ui.NewMemo(store.Get(v.s, func() chatStatus {
		kind, ahead := model.ChatStatus(v.activity(p.cid), p.workerRef())
		return chatStatus{kind: kind, ahead: ahead}
	}))
}

func (v *View) workerAvatar(tk theme.Tokens, p pane, size kit.AvatarSize) {
	if p.bee() {
		kit.LiveBeeAvatar(tk, size, store.Get(v.s, func() string {
			return model.BeeAvatarStatus(v.serverActivity(p.cid), v.s.Chat(p.cid).BeeBusy)
		}))
		return
	}
	kit.WorkerAvatar(tk, func() kit.AvatarData {
		w := p.worker.Get()
		v.s.Track()
		status := model.WorkerAvatarStatus(w.Status, v.activity(p.cid))
		return kit.AvatarData{ID: w.ID, Name: w.Name, Status: status, Image: v.s.AvatarImage(w.Avatar)}
	}, size, true)
}

func (v *View) header(tk theme.Tokens, p pane, panelOpen func() bool) {
	status := v.status(p)
	busy := func() bool { return isBusy(status.Get().kind) }
	subtitle := ui.NewMemo(store.Get(v.s, func() string {
		st := status.Get()
		return v.subtitle(p, st.kind, st.ahead)
	}))
	v.headerBar(tk, func() {
		v.workerAvatar(tk, p, kit.AvatarSM)
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Start)).Children(func() {
			if v.detached {
				heading(p.title())
			} else {
				v.panelToggle(tk, p, panelOpen)
			}
			ui.Show(func() bool { return subtitle.Get() != "" }, func() {
				ui.Text(subtitle).Style(style.FontSize(subtitleSize), style.TextColor(tk.TextSecondary), style.SingleLine(true), style.MaxWidth(style.Percent(100)))
			})
		})
		ui.Row().Style(style.NoShrink(true), style.Gap(actionsGap)).Children(func() {
			if !p.bee() {
				ui.Show(busy, func() {
					kit.Button(tk, locales.ChatStop(), kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM, Icon: "square", Loading: store.Get(v.s, func() bool { return p.ch.Stopping })}).
						OnClick(func() { v.stop(p) })
				})
			}
			kit.IconButton(tk, "square-pen", locales.ChatNewConversation(), kit.ButtonOpts{Variant: kit.Ghost, Size: kit.SizeSM, Shortcut: shortcuts.NewConversation.Text()}).
				OnClick(p.cs.reset.show)
		})
	})
}

func heading[T ui.StringValue](text T) {
	ui.Text(text).Style(style.FontSize(titleSize), style.LetterSpacing(titleTracking), style.FontWeight(style.Weight(mediumWeight)), style.SingleLine(true), style.MaxWidth(style.Percent(100))).
		Role(ui.RoleHeading).Level(1)
}

func (v *View) panelToggle(tk theme.Tokens, p pane, open func() bool) {
	tip := func() string {
		switch {
		case p.bee() && open():
			return locales.BeePanelClose()
		case p.bee():
			return locales.BeePanelOpen()
		case open():
			return locales.ChatClosePanel()
		}
		return locales.ChatOpenPanel()
	}
	name := p.title()
	b := ui.ButtonBase().Label(name).Expanded(open).Style(style.MinWidth(0), style.MaxWidth(style.Percent(100)), style.Padding(0, titlePadX, 0, titlePadX), style.Margin(0, -titlePadX, 0, -titlePadX), style.Radius(theme.RadiusControl),
		style.Background(tk.SurfaceMuted.Alpha(0)), style.Hover(style.Background(tk.SurfaceMuted)), style.Pressed(style.Background(tk.SurfaceMuted)), fadeColors,
	).OnClick(func() { v.togglePanel(p.cid) }).Children(func() {
		ui.Text(name).Style(style.FontSize(titleSize), style.LetterSpacing(titleTracking), style.FontWeight(style.Weight(mediumWeight)), style.TextColor(tk.Foreground), style.SingleLine(true), style.MinWidth(0))
	})
	kit.Tooltip(tk, b, tip)
}

func (p pane) title() func() string {
	if p.bee() {
		return locales.ChatBeeLabel
	}
	return func() string { return p.worker.Get().Name }
}

func (v *View) stop(p pane) {
	p.ch.Stop(func(err error) {
		if err == nil || errors.Is(err, context.Canceled) {
			return
		}
		v.s.Toast(kit.Toast{Tone: kit.ToneDanger, Title: locales.ChatStopFailed(), Description: l10n.ErrorText(err)})
	})
}

func (v *View) subtitle(p pane, kind model.StatusKind, ahead int) string {
	if p.bee() {
		return statusText(kind, ahead)
	}
	w := p.worker.Get()
	parts := make([]string, 0, 3)
	if engine, modelName := v.s.ProfileEngine(w); engine != "" {
		parts = append(parts, l10n.EngineName(model.FindEngine(v.s.EnabledEngines(), engine)))
		if modelName != "" {
			parts = append(parts, modelName)
		}
	}
	if description := strings.Join(strings.Fields(w.Description), " "); description != "" {
		parts = append(parts, description)
	}
	return strings.Join(parts, subtitleJoin)
}

func statusText(kind model.StatusKind, ahead int) string {
	switch kind {
	case model.StatusQueued:
		return locales.ChatStatusQueued(ahead)
	case model.StatusRunning:
		return locales.ChatStatusRunning()
	case model.StatusThinking:
		return locales.AvatarStateThinking()
	case model.StatusError:
		return locales.StatusesError()
	}
	return locales.StatusesIdle()
}
