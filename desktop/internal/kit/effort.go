package kit

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/l10n"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

type EffortOpts struct {
	Label    string
	Name     string
	Engine   string
	View     func() model.EffortView
	Submit   func()
	Disabled func() bool
	OnChange func()
}

func EffortOptions(v model.EffortView) []SelectOption {
	text := locales.WorkersFormEffortDefault()
	if v.Default != "" {
		text = locales.WorkersFormEffortDefaultNamed(l10n.EffortLabel(v.Default))
	}
	out := make([]SelectOption, 0, len(v.Levels)+2)
	out = append(out, SelectOption{Value: "", Text: text})
	for _, level := range v.Levels {
		out = append(out, SelectOption{Value: level, Text: l10n.EffortLabel(level)})
	}
	if v.Unsupported != "" {
		out = append(out, SelectOption{Value: v.Unsupported, Text: l10n.EffortLabel(v.Unsupported)})
	}
	return out
}

func EffortWarning(v model.EffortView) string {
	if v.Unsupported == "" {
		return ""
	}
	return locales.WorkersFormEffortUnsupported(l10n.EffortLabel(v.Unsupported))
}

func EffortField(tk theme.Tokens, value *ui.Signal[string], o EffortOpts) {
	view := ui.NewMemoFunc(o.View, model.EffortView.Equal)
	mode := ui.NewMemo(func() model.EffortMode { return view.Get().Mode })
	ui.DynamicOn(mode.Get, func(m model.EffortMode) {
		switch m {
		case model.EffortFree:
			effortText(tk, value, o)
		case model.EffortChoice:
			effortSelect(tk, value, view, o)
		}
	})
}

func effortText(tk theme.Tokens, value *ui.Signal[string], o EffortOpts) {
	Field(tk, o.Label, locales.WorkersFormEffortTextHelper(o.Engine), "", func() {
		ui.Column().Style(s.MinWidth(0)).Children(func() {
			in := TextInput(tk, value, o.Name, locales.WorkersFormEffortPlaceholder())
			if o.Submit != nil {
				in.OnSubmit(o.Submit)
			}
			if o.OnChange != nil {
				in.OnChange(o.OnChange)
			}
			if o.Disabled != nil {
				in.Disabled(o.Disabled)
			}
		})
	})
}

func effortSelect(tk theme.Tokens, value *ui.Signal[string], view *ui.Memo[model.EffortView], o EffortOpts) {
	options := ui.NewMemoFunc(func() []SelectOption { return EffortOptions(view.Get()) }, slices.Equal)
	warning := func() string { return EffortWarning(view.Get()) }
	help := func() string {
		if warning() != "" {
			return ""
		}
		return locales.WorkersFormEffortHelper()
	}
	ui.Field(o.Label, func() {
		ui.Column().Style(s.MinWidth(0)).Children(func() {
			sel := Select(tk, value, o.Name, options.Get, locales.WorkersFormEffortDefault())
			if o.OnChange != nil {
				sel.OnChange(o.OnChange)
			}
			if o.Disabled != nil {
				sel.Disabled(o.Disabled)
			}
		})
		fieldNote(help, tk.TextMuted)
		fieldNote(warning, tk.Warning)
	}).Style(s.Gap(fieldGap))
}
