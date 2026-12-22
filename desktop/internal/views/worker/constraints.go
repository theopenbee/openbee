package worker

import (
	"strings"
	"unicode/utf16"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	metaSeparator   = " · "
	editorRows      = 14
	editorPad       = 24
	editorGap       = 16
	barGap          = 12
	barPadY         = 16
	barPadX         = 24
	bodyPadY        = 20
	bodyPadX        = 24
	bodyLineHeight  = 2
	templatesGap    = 12
	templateMin     = 64
	templateGap     = 16
	templatePadY    = 16
	templatePadX    = 24
	templateGlyph   = 20
	templateCopyGap = 2
	chevronGlyph    = 16
)

const (
	constraintsEmptyMode = iota
	constraintsFilledMode
	constraintsEditingMode
)

type constraintsState struct {
	editing *ui.Signal[bool]
	draft   *ui.Signal[string]
	saving  *ui.Signal[bool]
	err     *ui.Signal[error]
}

type template struct {
	icon              string
	title, desc, body func() string
}

var templates = []template{
	{icon: "message-square-text", title: locales.WorkerDetailConstraintsPanelTemplatesToneTitle,
		desc: locales.WorkerDetailConstraintsPanelTemplatesToneDesc, body: locales.WorkerDetailConstraintsPanelTemplatesToneBody},
	{icon: "shield", title: locales.WorkerDetailConstraintsPanelTemplatesScopeTitle,
		desc: locales.WorkerDetailConstraintsPanelTemplatesScopeDesc, body: locales.WorkerDetailConstraintsPanelTemplatesScopeBody},
	{icon: "clipboard-check", title: locales.WorkerDetailConstraintsPanelTemplatesDeliveryTitle,
		desc: locales.WorkerDetailConstraintsPanelTemplatesDeliveryDesc, body: locales.WorkerDetailConstraintsPanelTemplatesDeliveryBody},
}

func charCount(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

func newConstraintsState() *constraintsState {
	return &constraintsState{editing: ui.NewSignal(false), draft: ui.NewSignal(""), saving: ui.NewSignal(false), err: newError()}
}

func (cs *constraintsState) start(draft string) {
	cs.draft.Set(draft)
	cs.saving.Set(false)
	cs.err.Set(nil)
	cs.editing.Set(true)
}

func (cs *constraintsState) cancel() {
	cs.editing.Set(false)
	cs.draft.Set("")
	cs.saving.Set(false)
	cs.err.Set(nil)
}

func (p *Panel) constraints(tk theme.Tokens, id string, w func() api.Worker) {
	cs := newConstraintsState()
	text := ui.NewMemo(func() string { return w().Constraints })
	name := ui.NewMemo(func() string { return w().Name })
	mode := ui.NewMemo(func() int {
		switch {
		case cs.editing.Get():
			return constraintsEditingMode
		case strings.TrimSpace(text.Get()) != "":
			return constraintsFilledMode
		}
		return constraintsEmptyMode
	})
	ui.Column().Style(style.MinWidth(0), style.Gap(sectionGap)).Children(func() {
		ui.DynamicOn(mode.Get, func(m int) {
			switch m {
			case constraintsEditingMode:
				p.constraintsEditor(tk, cs, id)
			case constraintsFilledMode:
				constraintsCard(tk, cs, text)
			default:
				constraintsEmpty(tk, cs, name)
			}
		})
	})
}

func constraintsCard(tk theme.Tokens, cs *constraintsState, text *ui.Memo[string]) {
	card(tk).Children(func() {
		ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(barGap), style.Padding(barPadY, barPadX), style.BorderColor(tk.BorderSubtle), style.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Text(func() string { return locales.WorkerDetailConstraintsPanelCharCount(charCount(text.Get())) }).Style(style.TextColor(tk.TextSecondary), style.FontFeatures("tnum"))
			ui.Row().Style(style.MarginStart(style.AutoMargin), style.Align(style.Center), style.Gap(buttonsGap)).Children(func() {
				kit.CopyIconButton(tk, text, locales.CommonCopy())
				kit.Button(tk, locales.WorkerDetailEditConstraints(), kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM, Icon: "pencil"}).
					OnClick(func() { cs.start(text.Peek()) })
			})
		})
		ui.Text(text).Style(style.LineHeight(bodyLineHeight), style.Padding(bodyPadY, bodyPadX))
	})
}

func constraintsEmpty(tk theme.Tokens, cs *constraintsState, name *ui.Memo[string]) {
	card(tk).Children(func() {
		ui.DynamicOn(name.Get, func(n string) {
			kit.EmptyState(tk, "scroll-text", locales.WorkerDetailConstraintsPanelEmptyTitle(n),
				locales.WorkerDetailConstraintsPanelEmptyDescription(), func() {
					kit.Button(tk, locales.WorkerDetailConstraintsPanelAdd(), kit.ButtonOpts{Size: kit.SizeMD, Icon: "plus"}).
						OnClick(func() { cs.start("") })
				})
		})
	})
	ui.Column().Style(style.MinWidth(0), style.Gap(templatesGap)).Children(func() {
		heading(locales.WorkerDetailConstraintsPanelTemplatesLabel(), 2)
		card(tk).Children(func() {
			for i, tpl := range templates {
				templateRow(tk, tpl, i > 0, cs)
			}
		})
	})
}

func templateRow(tk theme.Tokens, tpl template, divided bool, cs *constraintsState) {
	b := ui.ButtonBase().Label(tpl.title()).Style(
		style.MinHeight(templateMin), style.Gap(templateGap), style.Padding(templatePadY, templatePadX), style.Align(style.Center),
		style.When(divided, style.BorderWidth(1, 0, 0, 0), style.BorderColor(tk.BorderSubtle)),
		style.Background(tk.SurfaceMuted.Alpha(0)), style.Hover(style.Background(tk.SurfaceMuted)), style.Pressed(style.Background(tk.SurfaceMuted)),
		fastColors,
	)
	b.OnClick(func() { cs.start(tpl.body()) }).Children(func() {
		ui.Icon(icons.Get(tpl.icon)).Style(style.Width(templateGlyph), style.Height(templateGlyph), style.NoShrink(true), style.TextColor(tk.TextSecondary))
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(templateCopyGap)).Children(func() {
			ui.Text(tpl.title()).Style(style.FontWeight(style.Weight(mediumWeight)), style.TextColor(tk.Foreground))
			ui.Text(tpl.desc()).Style(style.TextColor(tk.TextSecondary))
		})
		ui.Icon(icons.Get("chevron-right")).Style(style.Width(chevronGlyph), style.Height(chevronGlyph), style.NoShrink(true), style.TextColor(tk.TextMuted))
	})
}

func (p *Panel) constraintsEditor(tk theme.Tokens, cs *constraintsState, id string) {
	save := func() { p.saveConstraints(cs, id) }
	hint := func() string {
		return locales.WorkerDetailConstraintsPanelCharCount(charCount(cs.draft.Get())) + metaSeparator + locales.WorkerDetailConstraintsPanelShortcuts()
	}
	card(tk).Style(style.Padding(editorPad), style.Gap(editorGap)).Children(func() {
		kit.Field(tk, locales.WorkerDetailEditConstraints(), hint, "", func() {
			editor := kit.TextArea(tk, cs.draft, locales.WorkerDetailEditConstraints(), locales.WorkersFormConstraintsPlaceholder(), editorRows, editorRows)
			editor.OnTextKey(func(k ui.TextKey) bool {
				switch {
				case k.Key == ui.KeyEscape:
					cs.cancel()
				case k.Key == ui.KeyEnter && k.Mods&(ui.Super|ui.Ctrl) != 0:
					cs.draft.Set(k.Text())
					save()
				default:
					return false
				}
				return true
			})
			editor.AutoFocus().Disabled(cs.saving)
		})
		errorAlert(tk, locales.WorkerDetailConstraintsPanelSaveError(), cs.err)
		ui.Row().Style(style.Justify(style.End), style.Gap(buttonsGap)).Children(func() {
			kit.Button(tk, locales.CommonCancel(), kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeMD, Disabled: cs.saving.Get}).
				OnClick(cs.cancel)
			kit.Button(tk, locales.WorkerDetailConstraintsPanelSave(), kit.ButtonOpts{Size: kit.SizeMD, Loading: cs.saving.Get}).OnClick(save)
		})
	})
}

func (p *Panel) saveConstraints(cs *constraintsState, id string) {
	if cs.saving.Peek() {
		return
	}
	draft := cs.draft.Peek()
	cs.saving.Set(true)
	cs.err.Set(nil)
	p.s.UpdateWorker(id, api.UpdateWorkerRequest{Constraints: &draft}, func(_ api.Worker, err error) {
		cs.saving.Set(false)
		if err != nil {
			cs.err.Set(failure(err))
			return
		}
		cs.editing.Set(false)
	})
}
