package model

import (
	"maps"
	"testing"
)

func TestParseBeeConfig(t *testing.T) {
	c := ParseBeeConfig(map[string]string{
		KeyDefaultEngine:       "codex",
		KeyBeeArgs:             `{"codex":"--sandbox","pi":"  "}`,
		KeyBeeModels:           `{"codex":" gpt-x ","pi":""}`,
		KeyBeeEfforts:          "not json",
		"engine_models_global": `{"claude":"opus"}`,
	})
	if c.Engine != "codex" {
		t.Fatalf("engine = %q, want codex", c.Engine)
	}
	if !maps.Equal(c.Args, map[string]string{"codex": "--sandbox"}) || !maps.Equal(c.Models, map[string]string{"codex": "gpt-x"}) || len(c.Efforts) != 0 {
		t.Fatalf("config = %+v, want only the set Bee values", c)
	}
	if got := c.For("codex"); got != (BeeValues{Model: "gpt-x", Args: "--sandbox"}) {
		t.Fatalf("For(codex) = %+v", got)
	}
	if got := c.For("claude"); got != (BeeValues{}) {
		t.Fatalf("For(claude) = %+v, want nothing from another layer", got)
	}
}

func TestBeeChanges(t *testing.T) {
	saved := BeeConfig{
		Engine:  "claude",
		Args:    map[string]string{"claude": "--model opus", "pi": "--think"},
		Models:  map[string]string{"claude": "opus", "pi": "deepseek"},
		Efforts: map[string]string{"pi": "turbo"},
	}
	tests := []struct {
		name string
		form BeeForm
		want map[string]string
	}{
		{"nothing changed", BeeForm{Engine: "claude", BeeValues: BeeValues{Model: " opus ", Args: "--model opus"}}, map[string]string{}},
		{"the model of the engine", BeeForm{Engine: "claude", BeeValues: BeeValues{Model: "sonnet", Args: "--model opus"}},
			map[string]string{KeyBeeModels: `{"claude":"sonnet","pi":"deepseek"}`}},
		{"a cleared entry is removed", BeeForm{Engine: "claude", BeeValues: BeeValues{Model: " ", Args: ""}},
			map[string]string{KeyBeeModels: `{"pi":"deepseek"}`, KeyBeeArgs: `{"pi":"--think"}`}},
		{"a new engine keeps the others", BeeForm{Engine: "codex", BeeValues: BeeValues{Model: "gpt-x", Effort: "high", Args: "--sandbox"}},
			map[string]string{
				KeyDefaultEngine: "codex",
				KeyBeeModels:     `{"claude":"opus","codex":"gpt-x","pi":"deepseek"}`,
				KeyBeeEfforts:    `{"codex":"high","pi":"turbo"}`,
				KeyBeeArgs:       `{"claude":"--model opus","codex":"--sandbox","pi":"--think"}`,
			}},
		{"switching to an engine with values", BeeForm{Engine: "pi", BeeValues: saved.For("pi")}, map[string]string{KeyDefaultEngine: "pi"}},
		{"the last entry empties the map", BeeForm{Engine: "pi", BeeValues: BeeValues{Model: "deepseek", Args: "--think"}},
			map[string]string{KeyDefaultEngine: "pi", KeyBeeEfforts: `{}`}},
		{"no engine writes nothing", BeeForm{BeeValues: BeeValues{Model: "x"}}, map[string]string{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := BeeChanges(saved, tc.form); !maps.Equal(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestBeeChangesFromNothingSaved(t *testing.T) {
	got := BeeChanges(BeeConfig{}, BeeForm{Engine: "pi", BeeValues: BeeValues{Effort: " high "}})
	want := map[string]string{KeyDefaultEngine: "pi", KeyBeeEfforts: `{"pi":"high"}`}
	if !maps.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
