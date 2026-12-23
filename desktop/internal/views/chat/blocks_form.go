package chat

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/l10n"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
	"github.com/theopenbee/openbee/internal/uiblock"
)

const (
	formGap        = 16
	sliderHeight   = 28
	sliderTrack    = 4
	sliderThumb    = 18
	sliderValueMin = 48
	sliderRowGap   = 12
	sliderThumbTop = (sliderHeight - sliderThumb) / 2
	summaryGap     = 6
	helpJoin       = " · "
	rangeJoin      = " – "
)

func checkedItems(m model.Message, b uiblock.Block) []bool {
	if st, ok := m.UIState[b.ID]; ok && len(st.Checked) == len(b.Items) {
		return st.Checked
	}
	out := make([]bool, len(b.Items))
	for i, it := range b.Items {
		out[i] = it.Checked
	}
	return out
}

func (v *View) checklistBlock(rc rowContext, m model.Message, b uiblock.Block) {
	tk, ch := rc.tk, rc.ch
	live := b.ID != ""
	saved := checkedItems(m, b)
	key := store.BlockKey{Message: m.ID, Block: b.ID}
	current := func(i int) bool {
		if pending, ok := ch.Checking(store.ItemKey{BlockKey: key, Item: i}); ok {
			return pending
		}
		return saved[i]
	}
	done := store.Get(v.s, func() int {
		n := 0
		for i := range b.Items {
			if current(i) {
				n++
			}
		}
		return n
	})
	progress := func() {
		blockNote(tk, func() string {
			return locales.UiBlockProgress(strconv.Itoa(done()), strconv.Itoa(len(b.Items)))
		}, tk.TextSecondary).Style(s.FontFeatures("tnum"), s.NoWrap(true))
	}
	blockFrameWith(tk, b, progress, func() {
		ui.Column().Style(s.MinWidth(0)).Children(func() {
			for i, it := range b.Items {
				on := ui.NewSignal(saved[i])
				ui.Watch(store.Get(v.s, func() bool { return current(i) }), func(now, _ bool) { on.Set(now) })
				row := kit.CheckboxRow(tk, on, it.Label, "").Style(s.MinWidth(0))
				if !live {
					row.Disabled(true)
					continue
				}
				row.OnChange(func() { v.checkItem(rc.pane, store.ItemKey{BlockKey: key, Item: i}, on.Peek()) })
			}
		})
	})
}

func (v *View) checkItem(p pane, key store.ItemKey, checked bool) {
	p.ch.CheckItem(key, checked, func(err error) {
		if err == nil || errors.Is(err, context.Canceled) {
			return
		}
		v.s.Toast(kit.Toast{Tone: kit.ToneDanger, Title: locales.UiBlockCheckFailed(), Description: l10n.ErrorText(err)})
	})
}

type formDraft struct {
	text   map[string]*ui.Signal[string]
	number map[string]*ui.Signal[float64]
	toggle map[string]*ui.Signal[bool]
}

func newFormDraft(b uiblock.Block) *formDraft {
	d := &formDraft{text: map[string]*ui.Signal[string]{}, number: map[string]*ui.Signal[float64]{}, toggle: map[string]*ui.Signal[bool]{}}
	for _, f := range b.Fields {
		value := string(f.Value)
		switch f.Input {
		case uiblock.InputSlider:
			n, err := strconv.ParseFloat(value, 64)
			if err != nil {
				n = *f.Min
			}
			d.number[f.Name] = ui.NewSignal(n)
		case uiblock.InputToggle:
			d.toggle[f.Name] = ui.NewSignal(value == "true")
		default:
			d.text[f.Name] = ui.NewSignal(value)
		}
	}
	return d
}

func (cs *convState) form(key store.BlockKey, b uiblock.Block) *formDraft {
	if cs.forms == nil {
		cs.forms = map[store.BlockKey]*formDraft{}
	}
	d, ok := cs.forms[key]
	if !ok {
		d = newFormDraft(b)
		cs.forms[key] = d
	}
	return d
}

func (d *formDraft) values(b uiblock.Block) map[string]string {
	out := make(map[string]string, len(b.Fields))
	for _, f := range b.Fields {
		switch f.Input {
		case uiblock.InputSlider:
			out[f.Name] = uiblock.Number(sliderValue(f, d.number[f.Name].Get()))
		case uiblock.InputToggle:
			out[f.Name] = strconv.FormatBool(d.toggle[f.Name].Get())
		default:
			out[f.Name] = strings.TrimSpace(d.text[f.Name].Get())
		}
	}
	return out
}

func sliderValue(f uiblock.Field, v float64) float64 {
	if f.Step == nil {
		return math.Round(v*chartDecimals) / chartDecimals
	}
	steps := math.Round((v - *f.Min) / *f.Step)
	return math.Min(*f.Max, *f.Min+steps**f.Step)
}

func numberRange(f uiblock.Field) string {
	var lo, hi string
	if f.Min != nil {
		lo = uiblock.Number(*f.Min)
	}
	if f.Max != nil {
		hi = uiblock.Number(*f.Max)
	}
	text := ""
	switch {
	case lo != "" && hi != "":
		text = lo + rangeJoin + hi
	case lo != "":
		text = "≥ " + lo
	case hi != "":
		text = "≤ " + hi
	}
	if f.Unit != "" {
		text = strings.TrimSpace(text + " " + f.Unit)
	}
	return text
}

func fieldHelp(f uiblock.Field) string {
	var parts []string
	if f.Required {
		parts = append(parts, locales.UiBlockRequired())
	}
	if f.Input == uiblock.InputNumber {
		if r := numberRange(f); r != "" {
			parts = append(parts, r)
		}
	}
	return strings.Join(parts, helpJoin)
}

func (v *View) formBlock(rc rowContext, m model.Message, b uiblock.Block, ordinal int) {
	tk := rc.tk
	if sent := m.UIState[b.ID].Values; len(sent) > 0 {
		blockFrame(tk, b, func() { formSummary(tk, b, sent) })
		return
	}
	live := b.ID != ""
	key := store.BlockKey{Message: m.ID, Block: b.ID}
	d := rc.cs.form(blockKey(m, b, ordinal), b)
	submitting := store.Get(v.s, func() bool { return rc.ch.Submitting(key) })
	valid := ui.NewMemo(func() bool {
		_, err := uiblock.Values(b, d.values(b))
		return err == nil
	})
	label := b.Submit
	if label == "" {
		label = locales.UiBlockSubmit()
	}
	submit := func() {
		if !live || submitting() || !valid.Peek() {
			return
		}
		v.submitForm(rc.pane, key, ui.Untrack(func() map[string]string { return d.values(b) }))
	}
	blockFrame(tk, b, func() {
		ui.Column().Style(s.Gap(formGap), s.MinWidth(0)).Children(func() {
			for _, f := range b.Fields {
				formField(tk, f, d, submitting, submit)
			}
		})
		kit.Button(tk, label, kit.ButtonOpts{Variant: kit.Primary, Size: kit.SizeSM, Icon: "send", Loading: submitting,
			Disabled: func() bool { return !live || !valid.Get() }}).Style(s.AlignSelf(s.Start)).OnClick(submit)
	})
}

func (v *View) submitForm(p pane, key store.BlockKey, values map[string]string) {
	p.cs.scrollToEnd()
	p.ch.SubmitForm(key, values, func(err error) {
		switch {
		case err == nil, errors.Is(err, context.Canceled):
		case api.IsStatus(err, http.StatusConflict):
			v.s.Toast(kit.Toast{Tone: kit.ToneDanger, Title: locales.UiBlockAlreadySubmitted()})
		default:
			v.s.Toast(kit.Toast{Tone: kit.ToneDanger, Title: locales.UiBlockSubmitFailed(), Description: l10n.ErrorText(err)})
		}
	})
}

func formField(tk theme.Tokens, f uiblock.Field, d *formDraft, busy func() bool, submit func()) {
	switch f.Input {
	case uiblock.InputToggle:
		kit.SwitchRow(tk, d.toggle[f.Name], f.Label, fieldHelp(f), busy)
	case uiblock.InputSlider:
		kit.Field(tk, f.Label, fieldHelp(f), "", func() { slider(tk, f, d.number[f.Name], busy) })
	case uiblock.InputSelect:
		options := make([]kit.SelectOption, len(f.Options))
		for i, o := range f.Options {
			options[i] = kit.SelectOption{Value: o, Text: o}
		}
		kit.Field(tk, f.Label, fieldHelp(f), "", func() {
			kit.Select(tk, d.text[f.Name], f.Label, options, f.Placeholder).Disabled(busy)
		})
	default:
		value := d.text[f.Name]
		bad := func() string {
			if f.Input != uiblock.InputNumber || numberOK(f, value.Get()) {
				return ""
			}
			return numberRange(f)
		}
		required, help := "", fieldHelp(f)
		if f.Required {
			required = locales.UiBlockRequired()
		}
		kit.Field(tk, f.Label, func() string {
			if bad() != "" {
				return required
			}
			return help
		}, bad, func() {
			kit.TextInput(tk, value, f.Label, f.Placeholder).OnSubmit(submit).Disabled(busy)
		})
	}
}

func numberOK(f uiblock.Field, text string) bool {
	text = strings.TrimSpace(text)
	if text == "" {
		return true
	}
	n, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return false
	}
	return (f.Min == nil || n >= *f.Min) && (f.Max == nil || n <= *f.Max)
}

func slider(tk theme.Tokens, f uiblock.Field, value *ui.Signal[float64], busy func() bool) {
	lo, hi := *f.Min, *f.Max
	frac := func() float32 {
		return float32((min(hi, max(lo, value.Get())) - lo) / (hi - lo))
	}
	step := 0.0
	if f.Step != nil {
		step = *f.Step
	}
	ui.Row().Style(s.Gap(sliderRowGap), s.Align(s.Center), s.MinWidth(0)).Children(func() {
		ui.SliderBase(value, lo, hi, ui.SliderOptions{Step: step}).Label(f.Label).Disabled(busy).Style(
			s.Height(sliderHeight), s.Grow(1), s.MinWidth(0), s.Cursor(s.CursorPointer), s.Justify(s.Center),
		).Children(func() {
			ui.Box().Style(s.Height(sliderTrack), s.AlignSelf(s.Stretch), s.Radius(theme.RadiusPill), s.Background(tk.ControlTrack)).Children(func() {
				ui.Box().Style(s.Height(s.Fill), s.Radius(theme.RadiusPill), s.Background(tk.ControlOn),
					s.Width(func() s.Length { return s.Percent(100 * frac()) }))
			})
			ui.Box().Style(s.Position(s.Absolute), s.Width(sliderThumb), s.Height(sliderThumb), s.Radius(theme.RadiusPill),
				s.Background(tk.ControlThumb), s.BorderWidth(1), s.BorderColor(tk.BorderStrong), theme.Thumb.Constant(),
				s.Top(sliderThumbTop), s.Left(func() s.Length { return s.Percent(100 * frac()) }), s.X(-sliderThumb/2))
		})
		ui.Text(func() string { return withUnit(uiblock.Number(sliderValue(f, value.Get())), f.Unit) }).
			Style(s.MinWidth(sliderValueMin), s.TextAlign(s.End), s.FontFeatures("tnum"), s.TextColor(tk.Foreground), s.NoWrap(true))
	})
}

func withUnit(v, unit string) string {
	if unit == "" {
		return v
	}
	return v + " " + unit
}

func formSummary(tk theme.Tokens, b uiblock.Block, values map[string]string) {
	ui.Column().Style(s.Gap(summaryGap), s.MinWidth(0)).Children(func() {
		for _, f := range b.Fields {
			v := values[f.Name]
			switch f.Input {
			case uiblock.InputToggle:
				v = locales.UiBlockNo()
				if values[f.Name] == "true" {
					v = locales.UiBlockYes()
				}
			case uiblock.InputNumber, uiblock.InputSlider:
				if v != "" {
					v = withUnit(v, f.Unit)
				}
			}
			if v == "" {
				continue
			}
			ui.Row().Style(s.Gap(blockTitleGap), s.Align(s.Start), s.MinWidth(0), s.Wrap(true)).Children(func() {
				ui.Text(f.Label).Style(s.FontSize(bodySize), s.TextColor(tk.TextSecondary))
				ui.Text(v).Style(s.FontSize(bodySize), s.TextColor(tk.Foreground), s.MinWidth(0))
			})
		}
	})
	kit.Button(tk, locales.UiBlockSent(), kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM, Icon: choiceChecked, Inert: true}).Style(s.AlignSelf(s.Start))
}
