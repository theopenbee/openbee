package chat

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
	"github.com/theopenbee/openbee/internal/uiblock"
)

const (
	stepTrackHeight = 4
	stepImageH      = 200
	stepNavGap      = 8
	stepHeadGap     = 8
)

type blockPicture struct {
	src    ui.ImageSource
	failed bool
}

func (cs *convState) step(key store.BlockKey) *ui.Signal[int] {
	if cs.steps == nil {
		cs.steps = map[store.BlockKey]*ui.Signal[int]{}
	}
	at, ok := cs.steps[key]
	if !ok {
		at = ui.NewSignal(0)
		cs.steps[key] = at
	}
	return at
}

func (v *View) stepsBlock(rc rowContext, m model.Message, b uiblock.Block, ordinal int) {
	tk := rc.tk
	n := len(b.Steps)
	at := rc.cs.step(blockKey(m, b, ordinal))
	shown := func() int { return min(at.Get(), n-1) }
	blockFrame(tk, b, func() {
		if n > 1 {
			ui.Column().Style(s.Gap(stepHeadGap), s.MinWidth(0)).Children(func() {
				blockNote(tk, func() string {
					return locales.UiBlockStepOf(strconv.Itoa(shown()+1), strconv.Itoa(n))
				}, tk.TextSecondary).Style(s.FontFeatures("tnum"))
				ui.Box().Style(s.Height(stepTrackHeight), s.AlignSelf(s.Stretch), s.Radius(theme.RadiusPill), s.Background(tk.ControlTrack), s.Overflow(s.Clip)).Children(func() {
					ui.Box().Style(s.Height(s.Fill), s.Radius(theme.RadiusPill), s.Background(tk.ControlOn),
						s.Width(func() s.Length { return s.Percent(100 * float32(shown()+1) / float32(n)) }))
				})
			})
		}
		ui.DynamicOn(shown, func(i int) {
			step := b.Steps[i]
			ui.Column().Style(s.Gap(blockTitleGap), s.MinWidth(0)).Children(func() {
				ui.Text(step.Title).Style(s.FontSize(bodySize), s.FontWeight(s.Weight(mediumWeight)), s.TextColor(tk.Foreground))
				if step.Image != "" {
					v.blockImage(tk, step.Image, stepImageH, theme.Concentric(theme.RadiusInset, blockPad))
				}
				if step.Body != "" {
					v.blockMarkdown(step.Body)
				}
			})
		})
		if n > 1 {
			ui.Row().Style(s.Gap(stepNavGap), s.Justify(s.End)).Children(func() {
				kit.Button(tk, locales.UiBlockBack(), kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM, Icon: "chevron-left",
					Disabled: func() bool { return shown() == 0 }}).OnClick(func() { at.Set(max(0, min(at.Peek(), n-1)-1)) })
				kit.Button(tk, locales.UiBlockNext(), kit.ButtonOpts{Variant: kit.Primary, Size: kit.SizeSM,
					Disabled: func() bool { return shown() == n-1 }}).OnClick(func() { at.Set(min(n-1, at.Peek()+1)) })
			})
		}
	})
}

func (v *View) blockImage(tk theme.Tokens, url string, height, radius float32) {
	c := ui.Current()
	images := v.images
	pic := ui.NewSignal(blockPicture{})
	go func() {
		src, err := images.Load(url)
		c.Post(func() { pic.Set(blockPicture{src: src, failed: err != nil}) })
	}()
	state := func() thumbState {
		switch p := pic.Get(); {
		case p.failed:
			return thumbFailed
		case p.src != nil:
			return thumbReady
		}
		return thumbPending
	}
	frame := s.Of(s.Height(height), s.AlignSelf(s.Stretch), s.Radius(radius), s.Overflow(s.Clip), s.Background(tk.SurfaceMuted))
	ui.DynamicOn(state, func(st thumbState) {
		switch st {
		case thumbReady:
			ui.Box().Style(frame).Children(func() {
				ui.Image(func() ui.ImageSource { return pic.Peek().src }).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			})
		case thumbPending:
			kit.SkeletonBar(tk, 0, height).Style(frame, s.Width(s.Fill))
		}
	})
}
