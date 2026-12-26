package store_test

import (
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/fakeapi"
)

const claudeModelsPath = "/api/engines/claude/models"

func withModels(st *fakeapi.State) {
	team(st)
	st.Models = map[string][]api.EngineModel{"claude": {{ID: "opus", Name: "Opus"}, {ID: "sonnet"}}}
}

func modelIDs(models []api.EngineModel) []string {
	ids := make([]string, len(models))
	for i, m := range models {
		ids[i] = m.ID
	}
	return ids
}

func TestEngineModelsAreCachedPerEngineAndWorker(t *testing.T) {
	st, fake, fix := loaded(t, withModels)
	unscoped := st.EngineModels("claude", "")
	if st.EngineModels("claude", "") != unscoped {
		t.Fatal("EngineModels created a new resource for the same engine")
	}
	scoped := st.EngineModels("claude", "w1")
	bee := st.BeeEngineModels("claude", api.DefaultBeeID)
	pi := st.EngineModels("pi", "")
	if scoped == unscoped || pi == unscoped || bee == unscoped || bee == scoped {
		t.Fatal("EngineModels shared a resource across engines or workers")
	}
	for range 3 {
		unscoped.Ensure()
		scoped.Ensure()
		bee.Ensure()
		pi.Ensure()
		fix.Settle(t)
	}
	if got := modelIDs(unscoped.Data.Models); !slices.Equal(got, []string{"opus", "sonnet"}) {
		t.Fatalf("claude models = %v, want opus, sonnet", got)
	}
	if !pi.Loaded || len(pi.Data.Models) != 0 || pi.Data.Efforts != nil {
		t.Fatalf("pi models Loaded=%v Data=%v, want a loaded empty list", pi.Loaded, pi.Data)
	}
	var queries []string
	for _, call := range fake.Calls(http.MethodGet, claudeModelsPath) {
		queries = append(queries, call.Query)
	}
	if slices.Sort(queries); !slices.Equal(queries, []string{"", "bee_id=default", "worker_id=w1"}) {
		t.Fatalf("claude model queries = %q, want one without an owner, one for the Bee and one for w1", queries)
	}
}

func TestEngineModelsReloadAfterAnEnvChange(t *testing.T) {
	st, fake, fix := loaded(t, withModels)
	models := st.EngineModels("claude", "")
	models.Ensure()
	fix.Settle(t)
	if err := createEnv(t, st, fix, api.CreateEnvRequest{Scope: "bee", ScopeID: "default", Key: "ANTHROPIC_API_KEY", Value: "sk-ant"}); err != nil {
		t.Fatalf("CreateEnv: %v", err)
	}
	models.Ensure()
	fix.Settle(t)
	if n := len(fake.Calls(http.MethodGet, claudeModelsPath)); n != 2 {
		t.Fatalf("model list calls = %d, want a reload after the env change", n)
	}
}

func TestEngineModelsErrorKeepsTheMessage(t *testing.T) {
	st, fake, fix := loaded(t, withModels)
	fake.FailNext(http.MethodGet, claudeModelsPath, http.StatusBadGateway, map[string]string{"error": "plugin timed out"})
	models := st.EngineModels("claude", "")
	models.Ensure()
	fix.Settle(t)
	if models.Loaded || models.Err == nil || models.Err.Error() != "plugin timed out" {
		t.Fatalf("Loaded=%v Err=%v, want the plugin error", models.Loaded, models.Err)
	}
	models.Invalidate()
	fix.Settle(t)
	if !models.Loaded || models.Err != nil || len(models.Data.Models) != 2 {
		t.Fatalf("Loaded=%v Err=%v Data=%v after a retry, want the list", models.Loaded, models.Err, models.Data)
	}
}

func TestEngineModelsDropRepeatedIDs(t *testing.T) {
	st, _, fix := loaded(t, func(st *fakeapi.State) {
		team(st)
		st.Models = map[string][]api.EngineModel{"claude": {{ID: "opus", Name: "Opus"}, {ID: "sonnet"}, {ID: "opus", Name: "Opus again"}, {ID: "sonnet"}}}
	})
	models := st.EngineModels("claude", "")
	models.Ensure()
	fix.Settle(t)
	if want := []api.EngineModel{{ID: "opus", Name: "Opus"}, {ID: "sonnet"}}; !reflect.DeepEqual(models.Data.Models, want) {
		t.Fatalf("models = %v, want %v", models.Data.Models, want)
	}
}

func TestEngineModelsKeepTheEffortLevels(t *testing.T) {
	st, _, fix := loaded(t, func(st *fakeapi.State) {
		team(st)
		st.Models = map[string][]api.EngineModel{
			"claude": {{ID: "opus", Efforts: []string{"low", "high", "low", ""}, DefaultEffort: "high"}, {ID: "sonnet", Efforts: []string{}}, {ID: "haiku"}},
		}
		st.Efforts = map[string][]string{"claude": {"low", "medium", "medium", "high"}, "pi": {}}
	})
	claude, pi := st.EngineModels("claude", ""), st.EngineModels("pi", "")
	claude.Ensure()
	pi.Ensure()
	fix.Settle(t)
	want := api.EngineCatalog{
		Models: []api.EngineModel{
			{ID: "opus", Efforts: []string{"low", "high"}, DefaultEffort: "high"}, {ID: "sonnet", Efforts: []string{}}, {ID: "haiku"},
		},
		Efforts: []string{"low", "medium", "high"},
	}
	if !reflect.DeepEqual(claude.Data, want) {
		t.Fatalf("claude catalog = %#v, want %#v", claude.Data, want)
	}
	if pi.Data.Efforts == nil || len(pi.Data.Efforts) != 0 {
		t.Fatalf("pi efforts = %#v, want an empty list kept apart from none", pi.Data.Efforts)
	}
}
