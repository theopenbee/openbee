package kit_test

import (
	"reflect"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

func TestEffortOptions(t *testing.T) {
	tests := []struct {
		name string
		view model.EffortView
		want []kit.SelectOption
	}{
		{
			"a plain default and the levels",
			model.EffortView{Mode: model.EffortChoice, Levels: []string{"low", "xhigh", "turbo"}},
			[]kit.SelectOption{{Value: "", Text: locales.WorkersFormEffortDefault()}, {Value: "low", Text: "Low"},
				{Value: "xhigh", Text: "Extra high"}, {Value: "turbo", Text: "turbo"}},
		},
		{
			"the default level in the first option",
			model.EffortView{Mode: model.EffortChoice, Levels: []string{"low", "high"}, Default: "high"},
			[]kit.SelectOption{{Value: "", Text: locales.WorkersFormEffortDefaultNamed("High")}, {Value: "low", Text: "Low"}, {Value: "high", Text: "High"}},
		},
		{
			"an unsupported saved level stays last",
			model.EffortView{Mode: model.EffortChoice, Levels: []string{"low"}, Unsupported: "max"},
			[]kit.SelectOption{{Value: "", Text: locales.WorkersFormEffortDefault()}, {Value: "low", Text: "Low"}, {Value: "max", Text: "Max"}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := kit.EffortOptions(tc.view); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v, want %#v", got, tc.want)
			}
		})
	}
	if got := kit.EffortWarning(model.EffortView{Unsupported: "xhigh"}); got != locales.WorkersFormEffortUnsupported("Extra high") {
		t.Fatalf("warning = %q", got)
	}
	if got := kit.EffortWarning(model.EffortView{}); got != "" {
		t.Fatalf("warning = %q, want none", got)
	}
}

func TestEffortFieldFollowsTheView(t *testing.T) {
	value := ui.NewSignal("max")
	view := ui.NewSignalFunc(model.EffortView{}, model.EffortView.Equal)
	changes := 0
	tt := newTester(500, 500, func(tk theme.Tokens) {
		ui.Column().Style(s.Width(320)).Children(func() {
			kit.EffortField(tk, value, kit.EffortOpts{Label: "Thinking", Name: "Thinking", Engine: "Codex", View: view.Get, OnChange: func() { changes++ }})
		})
	})
	if tt.HasText("Thinking") {
		t.Fatal("the field shows while hidden")
	}
	view.Set(model.EffortView{Mode: model.EffortChoice, Levels: []string{"low", "high"}, Default: "high", Unsupported: "max"})
	settle(tt)
	if !tt.HasText("Max") || !tt.HasText(locales.WorkersFormEffortUnsupported("Max")) || tt.HasText(locales.WorkersFormEffortHelper()) {
		t.Fatalf("texts %q, want the kept level and its warning", tt.Texts())
	}
	if err := tt.Click("Max"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	if err := tt.Click(locales.WorkersFormEffortDefaultNamed("High")); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	if value.Peek() != "" || changes != 1 {
		t.Fatalf("value = %q after %d changes, want the default picked once", value.Peek(), changes)
	}
	view.Set(model.EffortView{Mode: model.EffortChoice, Levels: []string{"low", "high"}, Default: "high"})
	settle(tt)
	if !tt.HasText(locales.WorkersFormEffortDefaultNamed("High")) || !tt.HasText(locales.WorkersFormEffortHelper()) {
		t.Fatalf("texts %q, want the default shown in the trigger and the helper", tt.Texts())
	}
	view.Set(model.EffortView{Mode: model.EffortFree})
	settle(tt)
	if !tt.HasText(locales.WorkersFormEffortTextHelper("Codex")) {
		t.Fatalf("texts %q, want the free input helper", tt.Texts())
	}
	if err := tt.Click("Thinking"); err != nil {
		t.Fatal(err)
	}
	tt.Type("turbo")
	if value.Peek() != "turbo" {
		t.Fatalf("value = %q, want the typed level", value.Peek())
	}
}
