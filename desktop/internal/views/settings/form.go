package settings

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/l10n"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	formFieldGap     = 24
	formActionsTop   = 20
	formActionsGap   = 8
	listMinLines     = 3
	listMaxLines     = 8
	checkboxOutdent  = 12
	detailSavedFlash = 2500 * time.Millisecond
	fieldBool        = "bool"
	fieldList        = "list"
	fieldSecret      = "secret"
	listJoin         = ","
)

type fieldInput struct {
	text   *ui.Signal[string]
	on     *ui.Signal[bool]
	reveal *ui.Signal[bool]
	input  ui.Element
}

type formState struct {
	fields  map[string]*fieldInput
	botName *ui.Signal[string]
	invalid *ui.Signal[[]string]
}

func newForm(detail api.PluginDetail) *formState {
	values, bools := model.InitialFieldValues(detail, nil)
	fields := make(map[string]*fieldInput, len(detail.Fields))
	for _, f := range detail.Fields {
		fields[f.Key] = &fieldInput{text: ui.NewSignal(values[f.Key]), on: ui.NewSignal(bools[f.Key]), reveal: ui.NewSignal(false)}
	}
	return &formState{fields: fields, botName: ui.NewSignal(detail.BotName), invalid: ui.NewSignalFunc[[]string](nil, slices.Equal)}
}

func (fs *formState) values() (model.FieldValues, map[string]bool) {
	values := model.FieldValues{}
	bools := map[string]bool{}
	for key, in := range fs.fields {
		values[key] = in.text.Peek()
		bools[key] = in.on.Peek()
	}
	return values, bools
}

func formIdentity(reset int, detail api.PluginDetail) string {
	config, _ := json.Marshal(detail.Config)
	fields, _ := json.Marshal(detail.Fields)
	return strconv.Itoa(reset) + ":" + string(config) + ":" + string(fields) + ":" + detail.BotName
}

func (d *Page) settingsForm(tk theme.Tokens, st *detailState, detail *ui.Memo[api.PluginDetail], name string) {
	identity := func() string { return formIdentity(st.reset.Get(), detail.Get()) }
	ui.DynamicOn(identity, func(string) {
		current := detail.Peek()
		fs := newForm(current)
		submit := func() { d.saveSettings(st, fs, detail.Peek, name) }
		ui.Column().Style(s.MinWidth(0), s.Gap(formFieldGap)).Children(func() {
			for _, f := range current.Fields {
				if in := fs.fields[f.Key]; in != nil {
					settingsField(tk, fs, in, f, current.Config, submit)
				}
			}
			if model.IsChannel(current.Type) {
				label := locales.PluginsDetailBotName()
				kit.Field(tk, label, locales.PluginsDetailBotNameHelp(), "", func() {
					kit.TextInput(tk, fs.botName, label, "").OnSubmit(submit)
				})
			}
			ui.Row().Style(
				s.MinWidth(0), s.Wrap(true), s.Align(s.Center), s.Justify(s.End), s.Gap(formActionsGap),
				s.Padding(formActionsTop, 0, 0, 0), s.BorderWidth(cardBorder, 0, 0, 0), s.BorderColor(tk.BorderSubtle),
			).Children(func() {
				kit.Button(tk, locales.PluginsDetailReset, kit.ButtonOpts{Variant: kit.Ghost, Size: kit.SizeMD, Disabled: st.saving.Get}).
					OnClick(func() { st.reset.Set(st.reset.Peek() + 1) })
				detailSaveButton(tk, st, submit)
			})
		})
	})
}

func detailSaveButton(tk theme.Tokens, st *detailState, submit func()) {
	ui.DynamicOn(st.saved.Get, func(saved bool) {
		opts := kit.ButtonOpts{Variant: kit.Primary, Size: kit.SizeMD, Loading: st.saving.Get}
		text := locales.PluginsDetailSave
		if saved {
			text, opts.Icon = locales.PluginsDetailSaved, "check"
		}
		kit.Button(tk, text, opts).OnClick(submit)
	})
}

func (d *Page) saveSettings(st *detailState, fs *formState, detail func() api.PluginDetail, name string) {
	if st.saving.Peek() {
		return
	}
	current := detail()
	values, bools := fs.values()
	invalid := model.ValidateInts(current.Fields, values)
	fs.invalid.Set(invalid)
	if len(invalid) > 0 {
		if in := fs.fields[invalid[0]]; in != nil && in.input.Valid() {
			in.input.Focus()
		}
		return
	}
	update, changed := model.BuildSettingsPayload(current, values, bools, fs.botName.Peek())
	if !changed {
		d.s.Toast(kit.Toast{Tone: kit.ToneInfo, Title: locales.PluginsDetailNoChanges()})
		return
	}
	st.saving.Set(true)
	enabled, channel := current.Enabled, model.IsChannel(current.Type)
	d.s.Plugins().SaveSettings(current.ID, update, func(err error) {
		st.saving.Set(false)
		if err != nil {
			d.toastError(err)
			return
		}
		st.flash()
		title := locales.PluginsToastSavedEnableHint()
		switch {
		case !channel:
			title = locales.PluginsToastSaved()
		case enabled:
			title = locales.PluginsToastSavedRestarting(name)
		}
		d.s.Toast(kit.Toast{Tone: kit.ToneSuccess, Title: title})
	})
}

func settingsField(tk theme.Tokens, fs *formState, in *fieldInput, f api.PluginConfigField, config map[string]any, submit func()) {
	lang := i18n.Locale()
	label := l10n.Localized(f.Label, lang)
	if label == "" {
		label = f.Key
	}
	title := label
	if f.Required {
		title = locales.PluginsDetailRequiredLabel(label)
	}
	help := l10n.Localized(f.Help, lang)
	hint := ""
	if text := defaultText(f.Default); text != "" {
		hint = locales.PluginsDetailDefaultValue(text)
	}
	box := ui.Column().Style(s.MinWidth(0))
	if f.Type == fieldBool {
		box.Style(s.Margin(0, 0, 0, -checkboxOutdent))
	}
	box.Children(func() {
		switch f.Type {
		case fieldBool:
			kit.CheckboxRow(tk, in.on, title, help)
		case fieldList:
			if help == "" {
				help = locales.PluginsDetailListHelp()
			}
			kit.Field(tk, title, help, "", func() {
				kit.TextArea(tk, in.text, title, locales.PluginsDetailListHelp(), listMinLines, listMaxLines)
			})
		case fieldSecret:
			placeholder := hint
			if mask, ok := config[f.Key].(string); ok && mask != "" {
				placeholder = locales.PluginsDetailSecretSaved(mask)
			}
			kit.Field(tk, title, help, "", func() {
				kit.PasswordInput(tk, in.text, in.reveal, title, placeholder).OnSubmit(submit)
			})
		default:
			invalid := func() bool { return slices.Contains(fs.invalid.Get(), f.Key) }
			errText := func() string {
				if invalid() {
					return locales.PluginsDetailIntInvalid(label)
				}
				return ""
			}
			kit.Field(tk, title, help, errText, func() {
				input := kit.TextInput(tk, in.text, title, hint).OnSubmit(submit).OnChange(func() {
					if list := fs.invalid.Peek(); slices.Contains(list, f.Key) {
						fs.invalid.Set(slices.DeleteFunc(slices.Clone(list), func(key string) bool { return key == f.Key }))
					}
				})
				in.input = input.Element
			})
		}
	})
}

func defaultText(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case []any:
		parts := make([]string, len(x))
		for i, item := range x {
			parts[i] = defaultText(item)
		}
		return strings.Join(parts, listJoin)
	}
	return model.ScalarString(v)
}
