package model

import (
	"maps"
	"slices"
	"testing"

	"github.com/theopenbee/openbee/desktop/internal/api"
)

func effortCatalog() api.EngineCatalog {
	return api.EngineCatalog{
		Models: []api.EngineModel{
			{ID: "gpt-x", Efforts: []string{"low", "medium", "high"}, DefaultEffort: "medium"},
			{ID: "gpt-mini", DefaultEffort: "low"},
			{ID: "gpt-plain", Efforts: []string{}},
		},
		Efforts: []string{"low", "medium", "high", "xhigh"},
	}
}

func TestEffortSupported(t *testing.T) {
	tests := []struct {
		name    string
		catalog api.EngineCatalog
		want    bool
	}{
		{"engine levels", api.EngineCatalog{Efforts: []string{"low"}}, true},
		{"free input", api.EngineCatalog{Efforts: []string{}}, true},
		{"a model with levels", api.EngineCatalog{Models: []api.EngineModel{{ID: "m"}, {ID: "n", Efforts: []string{"high"}}}}, true},
		{"an old plugin", api.EngineCatalog{Models: []api.EngineModel{{ID: "m", DefaultEffort: "high"}}}, false},
		{"nothing listed", api.EngineCatalog{}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := EffortSupported(tc.catalog); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEffortLevels(t *testing.T) {
	tests := []struct {
		name        string
		model       string
		wantLevels  []string
		wantDefault string
	}{
		{"the model's own levels", " gpt-x ", []string{"low", "medium", "high"}, "medium"},
		{"the engine levels with the model default", "gpt-mini", []string{"low", "medium", "high", "xhigh"}, "low"},
		{"a model with free input", "gpt-plain", []string{}, ""},
		{"an unknown model", "custom", []string{"low", "medium", "high", "xhigh"}, ""},
		{"no model", "", []string{"low", "medium", "high", "xhigh"}, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			levels, def := EffortLevels(effortCatalog(), tc.model)
			if !slices.Equal(levels, tc.wantLevels) || (levels == nil) != (tc.wantLevels == nil) || def != tc.wantDefault {
				t.Fatalf("got (%#v, %q), want (%#v, %q)", levels, def, tc.wantLevels, tc.wantDefault)
			}
		})
	}
}

func TestResolveEffort(t *testing.T) {
	listed := func(src EffortSource) EffortSource {
		src.Catalog, src.Listed = effortCatalog(), true
		return src
	}
	old := api.EngineCatalog{Models: []api.EngineModel{{ID: "gpt-x"}}}
	tests := []struct {
		name string
		src  EffortSource
		want EffortView
	}{
		{"levels of the chosen model", listed(EffortSource{Model: "gpt-x"}),
			EffortView{Mode: EffortChoice, Levels: []string{"low", "medium", "high"}, Default: "medium"}},
		{"a padded model id still finds its default", listed(EffortSource{Model: " gpt-x "}),
			EffortView{Mode: EffortChoice, Levels: []string{"low", "medium", "high"}, Default: "medium"}},
		{"engine levels without a model", listed(EffortSource{}),
			EffortView{Mode: EffortChoice, Levels: []string{"low", "medium", "high", "xhigh"}}},
		{"a saved level the model lacks", listed(EffortSource{Model: "gpt-x", Saved: "xhigh", Value: "xhigh"}),
			EffortView{Mode: EffortChoice, Levels: []string{"low", "medium", "high"}, Default: "medium", Unsupported: "xhigh"}},
		{"a listed value is supported", listed(EffortSource{Model: "gpt-x", Value: "high"}),
			EffortView{Mode: EffortChoice, Levels: []string{"low", "medium", "high"}, Default: "medium"}},
		{"free input for empty levels", listed(EffortSource{Model: "gpt-plain"}), EffortView{Mode: EffortFree}},
		{"hidden for an old plugin", EffortSource{Catalog: old, Listed: true}, EffortView{}},
		{"an old plugin keeps a saved level as text", EffortSource{Catalog: old, Listed: true, Saved: "high"}, EffortView{Mode: EffortFree}},
		{"hidden while loading", EffortSource{Value: " "}, EffortView{}},
		{"a saved level shows as text while loading", EffortSource{Saved: "high"}, EffortView{Mode: EffortFree}},
		{"a typed level stays shown", EffortSource{Value: "high"}, EffortView{Mode: EffortFree}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ResolveEffort(tc.src); !got.Equal(tc.want) {
				t.Fatalf("got %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestResolveEffortDoesNotAliasTheCatalog(t *testing.T) {
	c := effortCatalog()
	view := ResolveEffort(EffortSource{Catalog: c, Listed: true, Model: "gpt-x"})
	view.Levels[0] = "changed"
	if c.Models[0].Efforts[0] != "low" {
		t.Fatalf("catalog levels = %v, want them untouched", c.Models[0].Efforts)
	}
}

func TestChangedEngineEfforts(t *testing.T) {
	got := ChangedEngineEfforts(map[string]string{"claude": "high", "pi": "low"}, map[string]string{"claude": " high ", "pi": " ", "codex": "xhigh"})
	if want := (map[string]string{"pi": "", "codex": "xhigh"}); !maps.Equal(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	if got := ParseEngineEffortsConfig(`{"claude":" max ","pi":"","codex":3}`); !maps.Equal(got, map[string]string{"claude": "max"}) {
		t.Fatalf("parsed %#v", got)
	}
}
