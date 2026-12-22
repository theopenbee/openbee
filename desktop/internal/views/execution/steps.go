package execution

import (
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	listGap     = 2
	listBleed   = 12
	rowH        = 36
	rowPadX     = 12
	rowGap      = 12
	metaGap     = 8
	stepGlyph   = 16
	bodyIndent  = rowPadX + stepGlyph + rowGap
	blockPadY   = 8
	glyphNudge  = 2
	boxTop      = 4
	boxBelow    = 8
	stripPadX   = 12
	stripPadY   = 8
	statsGap    = 6
	monoSize    = 12
	monoLeading = 1.625
	bodyMaxH    = 256
	diffPadY    = 6
	markerW     = 8
	markerGap   = 8
	thinkTop    = 4
	tintAlpha   = 0.10
	dangerEdge  = 0.25
	clipSlack   = 0.5
	turnOpen    = 180
	noLigatures = "calt=0"
)

var (
	rowFade     = ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)}
	rowColors   = ui.Animate(&ui.Transition{Animation: rowFade, Colors: true})
	chevronTurn = ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true})
	titleFont   = s.Of(s.Font(theme.FontStack), s.FontSize(textSize))
	monoText    = s.Of(s.Font(theme.FontMono), s.FontSize(monoSize), s.LineHeight(monoLeading), s.FontFeatures(noLigatures))
)

var toolIcons = map[string]string{
	"command":         "terminal",
	"read":            "file-text",
	"edit":            "file-pen-line",
	"search":          "search",
	"web":             "globe",
	model.ToolMessage: "send",
	model.ToolOther:   "wrench",
}

type stepItem struct {
	index  int
	step   api.ExecutionStep
	active bool
}

func toolLabel(kind, name string) string {
	switch kind {
	case "command":
		return locales.ExecutionToolCommand()
	case "read":
		return locales.ExecutionToolRead()
	case "edit":
		return locales.ExecutionToolEdit()
	case "search":
		return locales.ExecutionToolSearch()
	case "web":
		return locales.ExecutionToolWeb()
	case model.ToolMessage:
		return locales.ExecutionToolMessage()
	}
	return locales.ExecutionToolOther(name)
}

func ToolTitle(step api.ExecutionStep) string {
	kind := model.ToolKind(step.Kind)
	summary := model.OneLine(step.Summary)
	if kind == model.ToolOther || summary == "" {
		return toolLabel(kind, step.Name)
	}
	switch kind {
	case "command":
		return locales.ExecutionToolTitleCommand(summary)
	case "read":
		return locales.ExecutionToolTitleRead(summary)
	case "edit":
		return locales.ExecutionToolTitleEdit(summary)
	case "search":
		return locales.ExecutionToolTitleSearch(summary)
	case "web":
		return locales.ExecutionToolTitleWeb(summary)
	}
	return locales.ExecutionToolTitleMessage(summary)
}

func (p *Panel) timeline(tk theme.Tokens, steps *ui.Memo[[]api.ExecutionStep], running *ui.Memo[bool], failure *ui.Memo[string]) {
	open := ui.NewSet[int]()
	items := func() []stepItem {
		list := steps.Get()
		run := running.Get()
		out := make([]stepItem, len(list))
		for i, step := range list {
			out[i] = stepItem{index: i, step: step, active: run && step.Type == model.StepTool && step.Status == model.ToolRunning}
		}
		return out
	}
	ui.Column().Style(s.MinWidth(0), s.Margin(0, -listBleed, 0, -listBleed), s.Gap(listGap)).Role(ui.RoleList).Children(func() {
		ui.For(items, func(it stepItem) int { return it.index }, func(it stepItem) {
			listItem(func() {
				switch it.step.Type {
				case model.StepThinking:
					thinkingStep(tk, it.step.Text, open, it.index)
				case model.StepText:
					p.textStep(tk, it.step.Text)
				case model.StepError:
					errorStep(tk, it.step.Text)
				case model.StepTool:
					toolStep(tk, it.step, it.active, open, it.index)
				}
			})
		})
		ui.DynamicOn(failure.Get, func(message string) {
			if message != "" {
				listItem(func() { failureStep(tk, message) })
			}
		})
	})
}

func listItem(body func()) {
	ui.Column().Style(s.MinWidth(0)).Role(ui.RoleListItem).Children(body)
}

func glyph(name string, color s.Color) ui.Element {
	return ui.Icon(icons.Get(name)).Style(s.Width(stepGlyph), s.Height(stepGlyph), s.NoShrink(true), s.TextColor(color))
}

type stepRow struct {
	label      string
	expandable bool
	open       func() bool
	toggle     func()
	icon       func()
	title      func()
	meta       func()
}

func (r stepRow) show(tk theme.Tokens) {
	content := func() {
		r.icon()
		r.title()
		ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(metaGap), s.FontSize(metaSize), s.TextColor(tk.TextMuted), s.FontFeatures("tnum")).Children(func() {
			if r.meta != nil {
				r.meta()
			}
			if !r.expandable {
				ui.Box().Style(s.Width(stepGlyph), s.Height(stepGlyph), s.NoShrink(true))
				return
			}
			glyph("chevron-down", tk.TextMuted).Style(s.When(r.open, s.Rotate(turnOpen)), chevronTurn)
		})
	}
	if !r.expandable {
		ui.Row().Style(s.MinWidth(0), s.Height(rowH), s.Align(s.Center), s.Gap(rowGap), s.Padding(0, rowPadX, 0, rowPadX)).Children(content)
		return
	}
	ui.ButtonBase().Label(r.label).Expanded(r.open).Style(
		s.MinWidth(0), s.Height(rowH), s.Align(s.Center), s.Justify(s.Start), s.Gap(rowGap), s.Padding(0, rowPadX, 0, rowPadX), s.Radius(theme.RadiusControl),
		s.Background(tk.SurfaceMuted.Alpha(0)), s.Hover(s.Background(tk.SurfaceMuted)), s.Pressed(s.Background(tk.SurfaceMuted)), rowColors,
	).OnClick(r.toggle).Children(content)
}

func fitTitle(truncated *ui.Signal[bool], text string, body func()) ui.Element {
	box := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center))
	natural := ui.ShapeText(text, titleFont, 0).Width
	size := box.Size()
	ui.Watch(func() bool {
		w := size.Get().Width
		if w <= 0 {
			return truncated.Peek()
		}
		return natural > w+clipSlack
	}, func(v, _ bool) { truncated.Set(v) })
	return box.Children(body)
}

func titleText(tk theme.Tokens, text string) ui.Element {
	return ui.Text(text).Style(s.FontSize(textSize), s.TextColor(tk.Foreground), s.SingleLine(true), s.Shrink(1), s.MinWidth(0))
}

func thinkingStep(tk theme.Tokens, text string, open *ui.Set[int], index int) {
	title, rest := model.SplitThinking(text)
	truncated := ui.NewSignal(false)
	expandable := ui.NewMemo(func() bool { return rest != "" || truncated.Get() })
	thinking := locales.ExecutionThinking()
	ui.DynamicOn(expandable.Get, func(canOpen bool) {
		stepRow{
			label:      thinking + runJoin + title,
			expandable: canOpen,
			open:       func() bool { return open.Has(index) },
			toggle:     func() { open.Toggle(index) },
			icon: func() {
				glyph("sparkles", tk.TextSecondary).Label(thinking).Role(ui.RoleImage)
			},
			title: func() { fitTitle(truncated, title, func() { titleText(tk, title) }) },
		}.show(tk)
	})
	ui.Show(func() bool { return expandable.Get() && open.Has(index) }, func() {
		ui.Text(func() string {
			if truncated.Get() {
				return strings.TrimSpace(text)
			}
			return rest
		}).Style(s.FontSize(textSize), s.TextColor(tk.TextSecondary), s.Padding(thinkTop, rowPadX, blockPadY, bodyIndent)).Selectable()
	})
}

func (p *Panel) textStep(tk theme.Tokens, text string) {
	ui.Row().Style(s.MinWidth(0), s.Align(s.Start), s.Gap(rowGap), s.Padding(blockPadY, rowPadX)).Children(func() {
		glyph("message-square-text", tk.TextSecondary).Style(s.AlignSelf(s.Start), s.Margin(glyphNudge, 0, 0, 0))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.FontSize(textSize), s.TextColor(tk.Foreground)).Children(func() {
			if p.prose != nil {
				p.prose(text)
				return
			}
			ui.Text(text).Selectable()
		})
	})
}

func errorStep(tk theme.Tokens, text string) {
	ui.Row().Style(s.MinWidth(0), s.Align(s.Start), s.Gap(rowGap), s.Padding(blockPadY, rowPadX)).Children(func() {
		glyph("circle-alert", tk.Danger).Style(s.AlignSelf(s.Start), s.Margin(glyphNudge, 0, 0, 0))
		ui.Text(text).Style(s.Grow(1), s.MinWidth(0), s.FontSize(textSize), s.TextColor(tk.Danger)).Selectable()
	})
}

func toolStep(tk theme.Tokens, step api.ExecutionStep, active bool, open *ui.Set[int], index int) {
	kind := model.ToolKind(step.Kind)
	failed := step.Status == model.ToolError
	title := ToolTitle(step)
	summary := strings.TrimSpace(step.Summary)
	truncated := ui.NewSignal(false)
	hasBody := model.ToolOutput(step) != "" || step.Diff != ""
	expandable := ui.NewMemo(func() bool {
		return hasBody || summary != "" && (kind == model.ToolMessage || kind == model.ToolOther || truncated.Get())
	})
	iconColor := tk.TextSecondary
	if failed {
		iconColor = tk.Danger
	}
	ui.DynamicOn(expandable.Get, func(canOpen bool) {
		stepRow{
			label:      toolName(title, step.Status, active),
			expandable: canOpen,
			open:       func() bool { return open.Has(index) },
			toggle:     func() { open.Toggle(index) },
			icon:       func() { glyph(toolIcons[kind], iconColor) },
			title: func() {
				box := fitTitle(truncated, title, func() {
					if active {
						kit.Shimmer(title).Style(s.Shrink(1))
					} else {
						titleText(tk, title)
					}
				})
				if summary != "" {
					kit.Tooltip(tk, box, func() string {
						if truncated.Get() {
							return title
						}
						return ""
					})
				}
			},
			meta: func() {
				if model.ToolDurationShown(step.DurationMS) {
					ui.Text(Duration(step.DurationMS)).Style(s.SingleLine(true))
				}
				toolMark(tk, step.Status, active)
			},
		}.show(tk)
	})
	ui.Show(func() bool { return expandable.Get() && open.Has(index) }, func() {
		ToolDetail(tk, step)
	})
}

func toolName(title, status string, active bool) string {
	switch {
	case status == model.ToolError:
		return title + runJoin + locales.ExecutionStatusFailed()
	case status == model.ToolDone || active:
		return title
	}
	return title + runJoin + locales.ExecutionToolStopped()
}

func toolMark(tk theme.Tokens, status string, active bool) {
	switch {
	case status == model.ToolError:
		glyph("x", tk.Danger).Label(locales.ExecutionStatusFailed()).Role(ui.RoleImage)
	case status == model.ToolDone:
		glyph("check", tk.Success)
	case active:
		kit.Spinner(tk, stepGlyph).Style(s.TextColor(tk.TextSecondary)).Label(locales.ExecutionStatusRunning())
	default:
		stopped := locales.ExecutionToolStopped()
		kit.Tooltip(tk, glyph("circle-slash", tk.TextMuted).Label(stopped).Role(ui.RoleImage), stopped)
	}
}

func detailBox(border s.Color) ui.Element {
	return ui.Column().Style(s.MinWidth(0), s.Margin(boxTop, rowPadX, boxBelow, bodyIndent), s.Radius(theme.RadiusInset), s.BorderWidth(1), s.BorderColor(border), s.Overflow(s.Clip))
}

func ToolDetail(tk theme.Tokens, step api.ExecutionStep) {
	summary := strings.TrimSpace(step.Summary)
	var diff []model.DiffLine
	if step.Diff != "" {
		diff = model.DiffLines(step.Diff)
	}
	output := model.ToolOutput(step)
	hasBody := output != "" || diff != nil
	detailBox(tk.Border).Children(func() {
		if summary != "" {
			ui.Row().Style(s.MinWidth(0), s.Align(s.Start), s.Gap(metaGap), s.Padding(stripPadY, stripPadX)).Children(func() {
				text := ui.Text(summary).Style(s.Grow(1), s.MinWidth(0), s.TextColor(tk.Foreground)).Selectable()
				if model.ToolKind(step.Kind) == model.ToolMessage {
					text.Style(s.FontSize(textSize))
				} else {
					text.Style(monoText)
				}
				if diff != nil {
					diffStats(tk, diff)
				}
			})
		}
		if !hasBody {
			return
		}
		section := ui.Column().Style(s.MinWidth(0), s.MaxHeight(bodyMaxH))
		if summary != "" {
			section.Style(s.BorderWidth(1, 0, 0, 0), s.BorderColor(tk.Border))
		}
		section.Children(func() {
			ui.ScrollView().Style(s.Shrink(1), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.MinWidth(0)).Children(func() {
					if diff != nil {
						diffView(tk, diff)
					}
					if output == "" {
						return
					}
					fg := tk.TextSecondary
					if step.Status == model.ToolError {
						fg = tk.Danger
					}
					out := ui.Column().Style(s.MinWidth(0), s.Padding(stripPadY, stripPadX))
					if diff != nil {
						out.Style(s.BorderWidth(1, 0, 0, 0), s.BorderColor(tk.Border))
					}
					out.Children(func() {
						ui.Text(output).Style(monoText, s.TextColor(fg)).Selectable()
					})
				})
			})
		})
	})
}

func diffStats(tk theme.Tokens, lines []model.DiffLine) {
	added, removed := model.DiffStats(lines)
	ui.Row().Style(s.NoShrink(true), s.Gap(statsGap), monoText).Children(func() {
		if added > 0 {
			ui.Text("+" + strconv.Itoa(added)).Style(s.TextColor(tk.Success))
		}
		if removed > 0 {
			ui.Text("-" + strconv.Itoa(removed)).Style(s.TextColor(tk.Danger))
		}
	})
}

func diffView(tk theme.Tokens, lines []model.DiffLine) {
	ui.Column().Style(s.MinWidth(0), s.Padding(diffPadY, 0, diffPadY, 0), monoText).Children(func() {
		for _, line := range lines {
			row := ui.Row().Style(s.MinWidth(0), s.Align(s.Start), s.Gap(markerGap), s.Padding(0, stripPadX, 0, stripPadX))
			fg, markColor, marker := tk.TextSecondary, tk.TextSecondary, " "
			switch line.Kind {
			case model.DiffAdd:
				fg, markColor, marker = tk.Foreground, tk.Success, "+"
				row.Style(s.Background(tk.Success.Alpha(tintAlpha)))
			case model.DiffRemove:
				fg, markColor, marker = tk.Foreground, tk.Danger, "-"
				row.Style(s.Background(tk.Danger.Alpha(tintAlpha)))
			case model.DiffNote:
				fg = tk.TextMuted
			}
			text := line.Text
			if text == "" {
				text = " "
			}
			row.Style(s.TextColor(fg)).Children(func() {
				ui.Text(marker).Style(s.Width(markerW), s.NoShrink(true), s.TextColor(markColor)).Unselectable()
				ui.Text(text).Style(s.Grow(1), s.MinWidth(0)).Selectable()
			})
		}
	})
}

func failureStep(tk theme.Tokens, message string) {
	ui.Row().Style(s.MinWidth(0), s.Height(rowH), s.Align(s.Center), s.Gap(rowGap), s.Padding(0, rowPadX, 0, rowPadX)).Children(func() {
		glyph("circle-alert", tk.Danger)
		titleText(tk, locales.ExecutionFailedTitle()).Style(s.Grow(1))
	})
	detailBox(tk.Danger.Alpha(dangerEdge)).Style(s.Background(tk.Danger.Alpha(tintAlpha))).Children(func() {
		ui.Text(message).Style(s.FontSize(textSize), s.TextColor(tk.Danger), s.Padding(stripPadY, stripPadX)).Selectable()
	})
}
