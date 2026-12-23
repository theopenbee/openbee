package chat

import (
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
	"github.com/theopenbee/openbee/internal/uiblock"
)

const (
	blockPad       = 16
	blockInnerGap  = 12
	blockTitleGap  = 8
	blockNoteSize  = 12
	blockLines     = 12
	tileGap        = 12
	tilePadX       = 14
	tilePadY       = 12
	tileTextGap    = 4
	cardMinWidth   = 192
	cardImageH     = 140
	swatchMinWidth = 140
	swatchChipH    = 64
	metricMinWidth = 160
	metricValue    = 20
	dimOpacity     = 0.4
)

type bodyPart struct {
	text    string
	block   *uiblock.Block
	ordinal int
}

func bodyParts(content string, blocks bool) []bodyPart {
	if !blocks || !uiblock.Has(content) {
		return []bodyPart{{text: hardBreaks(content)}}
	}
	var parts []bodyPart
	ordinal := 0
	for _, seg := range uiblock.Split(content) {
		if !seg.Block {
			if hasText(seg.Text) {
				parts = append(parts, bodyPart{text: hardBreaks(seg.Text)})
			}
			continue
		}
		ordinal++
		if b, err := uiblock.Parse(seg.Code); err == nil && seg.Closed {
			parts = append(parts, bodyPart{block: &b, ordinal: ordinal})
			continue
		}
		parts = append(parts, bodyPart{text: uiblock.Fence(seg.Code)})
	}
	if len(parts) == 0 {
		return []bodyPart{{text: hardBreaks(content)}}
	}
	return parts
}

func hasBlocks(parts []bodyPart) bool {
	return slices.ContainsFunc(parts, func(p bodyPart) bool { return p.block != nil })
}

func collapseParts(parts []bodyPart) ([]bodyPart, bool) {
	lines, size := 0, 0
	for i, p := range parts {
		if lines >= collapsedLines || size >= collapsedBytes {
			return parts[:i], true
		}
		if p.block != nil {
			lines += blockLines
			continue
		}
		text, cut := prefixWithin(p.text, collapsedLines-lines, collapsedBytes-size)
		if cut {
			out := slices.Clone(parts[:i])
			if hasText(text) {
				out = append(out, bodyPart{text: text})
			}
			return out, true
		}
		lines += strings.Count(p.text, "\n") + 1
		size += len(p.text)
	}
	return parts, false
}

func copyText(m model.Message, parts []bodyPart) string {
	if !hasBlocks(parts) {
		return m.Content
	}
	return model.BlockText(m.Content)
}

func (v *View) renderParts(rc rowContext, m model.Message, parts []bodyPart, collapsed bool) {
	ui.Column().Style(s.MinWidth(0), s.Gap(blockGap)).Children(func() {
		for _, p := range parts {
			if p.block != nil {
				v.uiBlock(rc, m, *p.block, p.ordinal)
				continue
			}
			text := p.text
			ui.Column().Style(s.MinWidth(0)).Children(func() {
				ui.DynamicOn(v.md.Get, func(set *markdownSet) {
					o := set.full
					if collapsed {
						o = set.collapsed
					}
					markdown.View(text, o)
				})
			})
		}
	})
}

func (v *View) blockMarkdown(text string) {
	body := hardBreaks(text)
	ui.Column().Style(s.MinWidth(0)).Children(func() {
		ui.DynamicOn(v.md.Get, func(set *markdownSet) { markdown.View(body, set.full) })
	})
}

func (v *View) uiBlock(rc rowContext, m model.Message, b uiblock.Block, ordinal int) {
	switch b.Type {
	case uiblock.TypeChart:
		chartBlock(rc.tk, b)
	case uiblock.TypeSteps:
		v.stepsBlock(rc, m, b, ordinal)
	case uiblock.TypeCards:
		v.cardsBlock(rc.tk, b)
	case uiblock.TypeSwatches:
		v.swatchesBlock(rc.tk, b)
	case uiblock.TypeMetrics:
		metricsBlock(rc.tk, b)
	case uiblock.TypeChecklist:
		v.checklistBlock(rc, m, b)
	case uiblock.TypeForm:
		v.formBlock(rc, m, b, ordinal)
	}
}

func blockName(b uiblock.Block) string {
	if b.Title != "" {
		return b.Title
	}
	l := model.BlockLabels()
	switch b.Type {
	case uiblock.TypeChart:
		return l.Chart
	case uiblock.TypeSteps:
		return l.Steps
	case uiblock.TypeCards:
		return l.Cards
	case uiblock.TypeSwatches:
		return l.Swatches
	case uiblock.TypeMetrics:
		return l.Metrics
	case uiblock.TypeChecklist:
		return l.Checklist
	}
	return l.Form
}

func blockKey(m model.Message, b uiblock.Block, ordinal int) store.BlockKey {
	id := b.ID
	if id == "" {
		id = "#" + strconv.Itoa(ordinal)
	}
	return store.BlockKey{Message: m.ID, Block: id}
}

func blockTitle(tk theme.Tokens, title string) ui.Element {
	return ui.Text(title).Style(s.FontSize(bodySize), s.FontWeight(s.Weight(mediumWeight)), s.TextColor(tk.Foreground))
}

func blockNote[T ui.StringValue](tk theme.Tokens, text T, color s.Color) ui.Element {
	return ui.Text(text).Style(s.FontSize(blockNoteSize), s.TextColor(color), s.MinWidth(0))
}

func blockFrame(tk theme.Tokens, b uiblock.Block, body func()) ui.Element {
	return blockFrameWith(tk, b, nil, body)
}

func blockFrameWith(tk theme.Tokens, b uiblock.Block, trailing, body func()) ui.Element {
	return ui.Column().Role(ui.RoleGroup).Label(blockName(b)).Style(
		s.AlignSelf(s.Stretch), s.MinWidth(0), s.Gap(blockInnerGap), s.Padding(blockPad),
		s.Background(tk.Surface), s.BorderWidth(1), s.BorderColor(tk.Border), s.Radius(theme.RadiusInset),
	).Children(func() {
		if b.Title != "" || trailing != nil {
			ui.Row().Style(s.Gap(blockTitleGap), s.Align(s.Center), s.MinWidth(0)).Children(func() {
				if b.Title != "" {
					blockTitle(tk, b.Title).Style(s.Grow(1), s.MinWidth(0))
				} else {
					ui.Spacer()
				}
				if trailing != nil {
					trailing()
				}
			})
		}
		body()
	})
}

func blockGrid(tk theme.Tokens, b uiblock.Block, minTile float32, tiles func()) ui.Element {
	return ui.Column().Role(ui.RoleGroup).Label(blockName(b)).Style(s.AlignSelf(s.Stretch), s.MinWidth(0), s.Gap(blockTitleGap)).Children(func() {
		if b.Title != "" {
			blockTitle(tk, b.Title)
		}
		ui.Box().Style(s.Columns(s.RepeatAutoFit(s.Fr(1).Min(minTile))), s.Gap(tileGap), s.MinWidth(0)).Children(tiles)
	})
}

func tile(tk theme.Tokens) ui.Element {
	return ui.Column().Style(s.MinWidth(0), s.Background(tk.Surface), s.BorderWidth(1), s.BorderColor(tk.Border), s.Radius(theme.RadiusInset), s.Overflow(s.Clip))
}

func (v *View) cardsBlock(tk theme.Tokens, b uiblock.Block) {
	blockGrid(tk, b, cardMinWidth, func() {
		for _, c := range b.Cards {
			tile(tk).Role(ui.RoleGroup).Label(c.Title).Children(func() {
				if c.Image != "" {
					v.blockImage(tk, c.Image, cardImageH, 0)
				}
				ui.Column().Style(s.MinWidth(0), s.Gap(tileTextGap), s.Padding(tilePadY, tilePadX)).Children(func() {
					ui.Row().Style(s.MinWidth(0), s.Gap(blockTitleGap), s.Align(s.Start)).Children(func() {
						ui.Text(c.Title).Style(s.FontSize(bodySize), s.FontWeight(s.Weight(mediumWeight)), s.TextColor(tk.Foreground), s.Grow(1), s.MinWidth(0))
						if c.Tag != "" {
							kit.SmallBadge(tk, c.Tag, kit.ToneNeutral)
						}
					})
					if c.Subtitle != "" {
						blockNote(tk, c.Subtitle, tk.TextSecondary)
					}
					if c.Body != "" {
						v.blockMarkdown(c.Body)
					}
					if c.URL != "" {
						url := c.URL
						kit.Button(tk, locales.UiBlockOpenLink(), kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM, Icon: "external-link"}).
							Description(url).Style(s.AlignSelf(s.Start), s.Margin(tileTextGap, 0, 0, 0)).OnClick(func() { v.showLink(url) })
					}
				})
			})
		}
	})
}

func (v *View) swatchesBlock(tk theme.Tokens, b uiblock.Block) {
	c := ui.Current()
	blockGrid(tk, b, swatchMinWidth, func() {
		for _, sw := range b.Colors {
			hex := strings.ToUpper(sw.Hex)
			ui.ButtonBase().Label(locales.UiBlockCopyColor(hex)).Style(
				s.Direction(s.Vertical), s.Align(s.Stretch), s.Justify(s.Start), s.MinWidth(0), s.Background(tk.Surface), s.BorderWidth(1), s.BorderColor(tk.Border), s.Radius(theme.RadiusInset), s.Overflow(s.Clip),
				s.Cursor(s.CursorPointer), s.Hover(s.BorderColor(tk.BorderStrong)), s.Pressed(s.BorderColor(tk.BorderStrong)), fadeColors,
			).OnClick(func() {
				c.WriteClipboard(hex)
				c.Announce(locales.UiBlockColorCopied(hex))
				v.s.Toast(kit.Toast{Tone: kit.ToneSuccess, Title: locales.UiBlockColorCopied(hex)})
			}).Children(func() {
				ui.Box().Style(s.Height(swatchChipH), s.AlignSelf(s.Stretch), s.Background(theme.Swatch(sw.Hex)), s.BorderColor(tk.Border), s.BorderWidth(0, 0, 1, 0))
				ui.Column().Style(s.MinWidth(0), s.Gap(tileTextGap), s.Padding(tilePadY, tilePadX)).Children(func() {
					if sw.Name != "" {
						ui.Text(sw.Name).Style(s.FontSize(bodySize), s.FontWeight(s.Weight(mediumWeight)), s.TextColor(tk.Foreground))
					}
					ui.Text(hex).Style(s.Font(theme.FontMono), s.FontSize(blockNoteSize), s.TextColor(tk.TextSecondary))
					if sw.Note != "" {
						blockNote(tk, sw.Note, tk.TextMuted)
					}
				})
			})
		}
	})
}

func metricTone(tk theme.Tokens, tone string) s.Color {
	switch tone {
	case uiblock.TonePositive:
		return tk.Success
	case uiblock.ToneNegative:
		return tk.Danger
	}
	return tk.TextSecondary
}

func metricsBlock(tk theme.Tokens, b uiblock.Block) {
	blockGrid(tk, b, metricMinWidth, func() {
		for _, m := range b.Metrics {
			tile(tk).Role(ui.RoleGroup).Label(m.Label).Style(s.Gap(tileTextGap), s.Padding(tilePadY, tilePadX)).Children(func() {
				blockNote(tk, m.Label, tk.TextSecondary)
				ui.Text(string(m.Value)).Style(s.FontSize(metricValue), s.FontWeight(s.Weight(mediumWeight)), s.TextColor(tk.Foreground), s.FontFeatures("tnum"))
				if m.Change != "" {
					blockNote(tk, m.Change, metricTone(tk, m.Tone)).Style(s.FontWeight(s.Weight(mediumWeight)), s.FontFeatures("tnum"))
				}
				if m.Note != "" {
					blockNote(tk, m.Note, tk.TextMuted)
				}
			})
		}
	})
}
