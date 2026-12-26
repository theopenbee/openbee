package worker_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/fakeapi"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	systemPath     = "/api/system-configs"
	keyEngine      = "default_engine"
	keyBeeModels   = "engine_models_bee"
	keyBeeEfforts  = "engine_efforts_bee"
	keyBeeArgs     = "engine_args_bee"
	beeClaudeArgs  = "--add-dir ~/shared"
	beePiModel     = "openai/gpt-5"
	beePiArgs      = "--thinking low"
	beePiEffort    = "turbo"
	beeModelsSaved = `{"claude":"opus","pi":"openai/gpt-5"}`
)

func beeCrew(st *fakeapi.State) {
	effortCrew(st)
	st.Models["pi"] = []api.EngineModel{{ID: beePiModel}, {ID: "deepseek/deepseek-flash"}}
	st.SystemConfigs = map[string]string{
		keyEngine:     "claude",
		keyBeeModels:  beeModelsSaved,
		keyBeeEfforts: `{"claude":"max","pi":"turbo"}`,
		keyBeeArgs:    `{"claude":"--add-dir ~/shared","pi":"--thinking low"}`,
	}
}

func beeFixture(t *testing.T, seed func(st *fakeapi.State)) *fixture {
	t.Helper()
	f := newFixture(t, wideW, route.ChatPanel(api.BeeConversation, route.PanelBee), seed)
	f.T.Resize(wideW, tallH)
	f.settle()
	return f
}

func (f *fixture) configPuts() map[string]string {
	f.t.Helper()
	out := map[string]string{}
	for _, call := range f.Fake.Calls(http.MethodPut, systemPath+"/") {
		var body map[string]string
		if err := json.Unmarshal(call.Body, &body); err != nil {
			f.t.Fatalf("decode PUT %s body %q: %v", call.Path, call.Body, err)
		}
		key := strings.TrimPrefix(call.Path, systemPath+"/")
		if _, twice := out[key]; twice {
			f.t.Fatalf("%s written twice", key)
		}
		out[key] = body["value"]
	}
	return out
}

func (f *fixture) wantConfigPuts(want map[string]string) {
	f.t.Helper()
	if got := f.configPuts(); !maps.Equal(got, want) {
		f.t.Fatalf("system config PUTs = %v, want %v", got, want)
	}
}

func (f *fixture) count(text string) int {
	n := 0
	for _, shown := range f.T.Texts() {
		if shown == text {
			n++
		}
	}
	return n
}

func TestBeePanelShowsTheSummary(t *testing.T) {
	f := beeFixture(t, beeCrew)
	f.wantShown(locales.ChatPanelTitle(), locales.ChatBeeLabel(), claudeName+" · opus", locales.BeePanelDescription(), locales.WorkerDetailEditInfo(),
		locales.WorkersFormModel(), "opus", locales.WorkersFormEffort(), locales.WorkersFormEffortLevelsMax(), locales.WorkersFormEngineArgs(), beeClaudeArgs)
	f.wantHidden(locales.BeePanelNotSet(), beePiModel, beePiArgs, locales.WorkersRowActions(locales.ChatBeeLabel()), locales.WorkersDeleteWorker(),
		locales.ChatPanelTabsConstraints(), locales.WorkersFormEngineHelper())
	if n := len(f.Fake.Calls(http.MethodGet, "/api/engines/")); n != 0 {
		t.Fatalf("model list calls = %d before editing, want none", n)
	}
	model, effort, args := f.top(locales.WorkersFormModel()), f.top(locales.WorkersFormEffort()), f.top(locales.WorkersFormEngineArgs())
	if f.top(locales.BeePanelDescription()) >= model || model >= effort || effort >= args {
		t.Fatalf("description, model y=%v, thinking y=%v, args y=%v; want the summary under the header in that order", model, effort, args)
	}
	f.wantTracked()
}

func beeEnvCrew(st *fakeapi.State) {
	crewEnvs(st)
	beeCrew(st)
}

func TestBeePanelShowsTheBeeVariables(t *testing.T) {
	f := beeFixture(t, beeEnvCrew)
	f.wantShown(locales.EnvConfigBeeTitle(), locales.EnvConfigBeeDescription(), "BEE_ONLY", "bee-****",
		locales.EnvConfigEditLabel("BEE_ONLY"), locales.EnvConfigDeleteLabel("BEE_ONLY"))
	f.wantHidden("REGION", "DB_URL", "BOB_ONLY", locales.EnvConfigEffectiveTitle(), locales.EnvConfigEmpty())
	if f.top(locales.WorkersFormEngineArgs()) >= f.top(locales.EnvConfigBeeTitle()) {
		t.Fatalf("Bee variables y=%v, want them under the summary", f.top(locales.EnvConfigBeeTitle()))
	}
	calls := f.Fake.Calls(http.MethodGet, "/api/envs")
	if len(calls) != 1 || !strings.Contains(calls[0].Query, "scope=bee") || !strings.Contains(calls[0].Query, "scope_id=default") {
		t.Fatalf("env list calls = %+v, want the Bee list once", calls)
	}
	f.click(locales.WorkerDetailEditInfo())
	f.wantHidden(locales.EnvConfigBeeTitle(), "BEE_ONLY")
	f.click(locales.CommonCancel())
	f.wantShown(locales.EnvConfigBeeTitle(), "BEE_ONLY")
	f.wantTracked()
}

func TestBeePanelAddsABeeVariable(t *testing.T) {
	f := beeFixture(t, func(st *fakeapi.State) {
		beeCrew(st)
		st.Envs = nil
	})
	f.wantShown(locales.EnvConfigBeeTitle(), locales.EnvConfigEmpty())
	f.wantHidden(locales.EnvConfigEmptyWorker())
	f.click(locales.EnvConfigAdd())
	f.wantShown(locales.EnvConfigAddDescription())
	f.T.Type("routing_hint")
	f.click(locales.EnvConfigValue())
	f.T.Type("prefer-ada")
	f.T.Key(0, ui.KeyEnter)
	f.settle()
	f.wantHidden(locales.EnvConfigAddDescription(), locales.EnvConfigEmpty())
	f.wantShown("ROUTING_HINT")
	var posted map[string]string
	calls := f.Fake.Calls(http.MethodPost, "/api/envs")
	if len(calls) != 1 || json.Unmarshal(calls[0].Body, &posted) != nil ||
		posted["scope"] != "bee" || posted["scope_id"] != api.DefaultBeeID || posted["key"] != "ROUTING_HINT" || posted["value"] != "prefer-ada" {
		t.Fatalf("POST calls = %+v, want ROUTING_HINT for the Bee", calls)
	}
}

func TestBeePanelSummaryOfTheDefaultEngine(t *testing.T) {
	f := beeFixture(t, func(st *fakeapi.State) {
		beeCrew(st)
		st.SystemConfigs[keyEngine] = "pi"
	})
	f.wantShown(piName+" · "+beePiModel, beePiModel, beePiEffort, beePiArgs)
	f.wantHidden("opus", beeClaudeArgs)
}

func TestBeePanelSummaryWhenNothingIsSet(t *testing.T) {
	f := beeFixture(t, func(st *fakeapi.State) {
		crew(st)
		st.SystemConfigs = map[string]string{keyEngine: "codex", keyBeeModels: `{"claude":"opus"}`}
	})
	f.wantShown(codexName, locales.BeePanelDescription())
	if n := f.count(locales.BeePanelNotSet()); n != 3 {
		t.Fatalf("%q shows %d times, want once per row; texts %q", locales.BeePanelNotSet(), n, f.T.Texts())
	}
	f.wantHidden("opus", codexName+" · opus")
}

func TestBeePanelEditSavesOnlyChanged(t *testing.T) {
	f := beeFixture(t, beeCrew)
	f.click(locales.WorkerDetailEditInfo())
	f.wantShown(locales.WorkersFormEngine(), locales.BeePanelEngineHelper(), locales.WorkersFormModelHelper(claudeName),
		locales.WorkersFormEngineArgsHelper(claudeName), locales.CommonCancel(), locales.WorkerDetailSaveInfo())
	f.wantEffort(locales.WorkersFormEffortLevelsMax())
	if got := f.fieldText(locales.WorkersFormModel()); got != "opus" {
		t.Fatalf("model field = %q, want the Bee's model", got)
	}
	if got := f.fieldText(locales.WorkersFormEngineArgs()); got != beeClaudeArgs {
		t.Fatalf("args field = %q, want the Bee's args", got)
	}
	f.replaceText(locales.WorkersFormModel(), "son")
	f.click("sonnet")
	f.replaceText(locales.WorkersFormEngineArgs(), "")
	f.click(locales.WorkerDetailSaveInfo())
	f.wantConfigPuts(map[string]string{
		keyBeeModels: `{"claude":"sonnet","pi":"openai/gpt-5"}`,
		keyBeeArgs:   `{"pi":"--thinking low"}`,
	})
	f.wantHidden(locales.WorkerDetailSaveInfo(), locales.BeePanelEngineHelper())
	f.wantShown(claudeName+" · sonnet", "sonnet", locales.BeePanelNotSet())
	if got := f.Store.SystemConfigs.Data[keyBeeModels]; got != `{"claude":"sonnet","pi":"openai/gpt-5"}` {
		t.Fatalf("store Bee models = %q, want the refetched value", got)
	}
	calls := f.Fake.Calls(http.MethodGet, claudeModelsPath)
	if len(calls) != 1 || calls[0].Query != "" {
		t.Fatalf("claude model list calls = %+v, want one list for the model and thinking fields", calls)
	}
	f.wantTracked()
}

func TestBeePanelEditsTheThinkingLevel(t *testing.T) {
	f := beeFixture(t, beeCrew)
	f.click(locales.WorkerDetailEditInfo())
	f.chooseEffort(locales.WorkersFormEffortDefaultNamed("High"))
	f.click(locales.WorkerDetailSaveInfo())
	f.wantConfigPuts(map[string]string{keyBeeEfforts: `{"pi":"turbo"}`})
	f.wantShown(locales.BeePanelNotSet())
	f.wantHidden(locales.WorkersFormEffortLevelsMax())
}

func TestBeePanelEngineSwitchShowsThatEnginesValues(t *testing.T) {
	f := beeFixture(t, beeCrew)
	f.click(locales.WorkerDetailEditInfo())
	f.clickControl(locales.WorkersFormEngine())
	f.click(piName)
	f.wantShown(locales.WorkersFormModelHelper(piName), locales.WorkersFormEngineArgsHelper(piName), locales.WorkersFormEffortTextHelper(piName))
	for _, field := range []struct{ name, want string }{
		{locales.WorkersFormEffort(), beePiEffort}, {locales.WorkersFormEngineArgs(), beePiArgs}, {locales.WorkersFormModel(), beePiModel},
	} {
		if got := f.fieldText(field.name); got != field.want {
			t.Fatalf("%s field = %q after switching to pi, want pi's Bee value %q", field.name, got, field.want)
		}
	}
	f.clickControl(locales.WorkersFormEngine())
	f.click(codexName)
	f.wantShown(locales.WorkersFormModelHelper(codexName))
	if got := f.fieldText(locales.WorkersFormModel()); got != "" {
		t.Fatalf("codex model field = %q, want it empty", got)
	}
	f.clickControl(locales.WorkersFormEngine())
	f.click(claudeName)
	if got := f.fieldText(locales.WorkersFormModel()); got != "opus" {
		t.Fatalf("model field = %q after switching back, want claude's Bee model", got)
	}
	f.wantEffort(locales.WorkersFormEffortLevelsMax())
	f.clickControl(locales.WorkersFormEngine())
	f.click(piName)
	f.replaceText(locales.WorkersFormModel(), "deepseek")
	f.click("deepseek/deepseek-flash")
	f.click(locales.WorkerDetailSaveInfo())
	f.wantConfigPuts(map[string]string{
		keyEngine:    "pi",
		keyBeeModels: `{"claude":"opus","pi":"deepseek/deepseek-flash"}`,
	})
	f.wantShown(piName+" · deepseek/deepseek-flash", beePiEffort, beePiArgs)
}

func TestBeePanelSwitchingEngineAloneWritesOnlyTheEngine(t *testing.T) {
	f := beeFixture(t, beeCrew)
	f.click(locales.WorkerDetailEditInfo())
	f.clickControl(locales.WorkersFormEngine())
	f.click(piName)
	f.click(locales.WorkerDetailSaveInfo())
	f.wantConfigPuts(map[string]string{keyEngine: "pi"})
	if got := f.Store.SystemConfigs.Data[keyEngine]; got != "pi" {
		t.Fatalf("store default engine = %q, want pi", got)
	}
}

func TestBeePanelUnchangedSaveSendsNothing(t *testing.T) {
	f := beeFixture(t, beeCrew)
	f.click(locales.WorkerDetailEditInfo())
	f.click(locales.WorkerDetailSaveInfo())
	f.wantConfigPuts(map[string]string{})
	f.wantHidden(locales.WorkerDetailSaveInfo())
	f.wantShown(locales.WorkerDetailEditInfo(), "opus")
}

func TestBeePanelCancelDiscardsTheDraft(t *testing.T) {
	f := beeFixture(t, beeCrew)
	f.click(locales.WorkerDetailEditInfo())
	f.replaceText(locales.WorkersFormEngineArgs(), "--draft")
	f.click(locales.CommonCancel())
	f.wantShown(beeClaudeArgs)
	f.wantHidden("--draft", locales.WorkerDetailSaveInfo())
	f.click(locales.WorkerDetailEditInfo())
	if got := f.fieldText(locales.WorkersFormEngineArgs()); got != beeClaudeArgs {
		t.Fatalf("args field = %q after reopening, want the saved args", got)
	}
	f.wantConfigPuts(map[string]string{})
}

func TestBeePanelSaveError(t *testing.T) {
	f := beeFixture(t, beeCrew)
	f.Fake.FailNext(http.MethodPut, systemPath+"/"+keyBeeArgs, http.StatusBadRequest, map[string]string{"error": "flags rejected"})
	f.click(locales.WorkerDetailEditInfo())
	f.replaceText(locales.WorkersFormEngineArgs(), "--bogus")
	f.click(locales.WorkerDetailSaveInfo())
	f.wantShown(locales.BeePanelSaveError(), "flags rejected", locales.WorkerDetailSaveInfo())
	if got := f.Store.SystemConfigs.Data[keyBeeArgs]; got != `{"claude":"--add-dir ~/shared","pi":"--thinking low"}` {
		t.Fatalf("store Bee args = %q after a failed save, want them unchanged", got)
	}
	f.replaceText(locales.WorkersFormEngineArgs(), "--add-dir ~/team")
	f.click(locales.WorkerDetailSaveInfo())
	f.wantHidden(locales.BeePanelSaveError(), locales.WorkerDetailSaveInfo())
	f.wantShown("--add-dir ~/team")
	if n := len(f.Fake.Calls(http.MethodPut, systemPath+"/"+keyBeeArgs)); n != 2 {
		t.Fatalf("Bee args writes = %d, want the failed one and the retry", n)
	}
}

func TestBeePanelLoadErrorRetry(t *testing.T) {
	f := newFixture(t, wideW, route.Chat(api.BeeConversation), beeCrew)
	f.Store.SystemConfigs.Reset()
	f.Fake.FailNext(http.MethodGet, systemPath, http.StatusInternalServerError, map[string]string{"error": "configs down"})
	f.router.Push(route.ChatPanel(api.BeeConversation, route.PanelBee))
	f.settle()
	f.wantShown(locales.SystemSettingsLoadError(), "configs down")
	f.wantHidden(locales.WorkerDetailEditInfo())
	f.click(locales.CommonRetry())
	f.wantShown(locales.WorkerDetailEditInfo(), claudeName+" · opus")
	f.wantHidden(locales.SystemSettingsLoadError())
}

func TestBeePanelWithoutAnEngine(t *testing.T) {
	f := beeFixture(t, func(st *fakeapi.State) {
		beeCrew(st)
		st.Engines = nil
	})
	f.wantShown(locales.BeePanelDescription())
	f.wantHidden(claudeName, claudeName+" · opus")
	f.click(locales.WorkerDetailEditInfo())
	f.wantShown(locales.WorkersFormNoEngine())
	f.wantHidden(locales.WorkersFormModel(), locales.WorkersFormEngineArgs())
	f.click(locales.WorkerDetailSaveInfo())
	f.wantConfigPuts(map[string]string{})
}
