package worker_test

import (
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/fakeapi"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
	"github.com/theopenbee/openbee/desktop/locales"
)

func effortCrew(st *fakeapi.State) {
	crew(st)
	st.Models = map[string][]api.EngineModel{
		"claude": {{ID: "opus", Name: "Claude Opus", Efforts: []string{"low", "medium", "high", "max"}, DefaultEffort: "high"}, {ID: "sonnet"}},
	}
	st.Efforts = map[string][]string{"claude": {"low", "medium", "high"}, "pi": {}}
	st.Workers[0].EngineModels = map[string]string{"claude": "opus"}
	st.Workers[0].EngineEfforts = map[string]string{"claude": "max"}
}

func editFixture(t *testing.T, id string, seed func(st *fakeapi.State)) *fixture {
	t.Helper()
	f := newFixture(t, wideW, route.ChatPanel(id, route.PanelConstraints), seed)
	f.T.Resize(wideW, tallH)
	f.settle()
	return f
}

func (f *fixture) wantEfforts(body map[string]any, want map[string]string) {
	f.t.Helper()
	raw, _ := body["engine_efforts"].(map[string]any)
	got := map[string]string{}
	for engine, level := range raw {
		got[engine], _ = level.(string)
	}
	if !maps.Equal(got, want) || (want == nil) != (body["engine_efforts"] == nil) {
		f.t.Fatalf("engine_efforts = %v, want %v; body %v", body["engine_efforts"], want, body)
	}
}

func (f *fixture) effortControl() (ui.AccessInfo, bool) {
	for _, a := range f.T.AccessAll() {
		if a.Name == locales.WorkersFormEffort() && a.Focusable {
			return a, true
		}
	}
	return ui.AccessInfo{}, false
}

func (f *fixture) placeholder(name string) string {
	f.t.Helper()
	for _, a := range f.T.AccessAll() {
		if a.Name == name && a.Focusable {
			return a.Placeholder
		}
	}
	f.t.Fatalf("no control named %q; texts %q", name, f.T.Texts())
	return ""
}

func (f *fixture) wantEffort(text string) {
	f.t.Helper()
	a, ok := f.effortControl()
	if !ok {
		f.t.Fatalf("no effort control; texts %q", f.T.Texts())
	}
	box := a.Bounds
	r, found := f.T.Find(text)
	if !found || r.X < box.X || r.Y < box.Y || r.X+r.W > box.X+box.W || r.Y+r.H > box.Y+box.H {
		f.t.Fatalf("effort control at %+v does not show %q (found %v at %+v); texts %q", box, text, found, r, f.T.Texts())
	}
}

func (f *fixture) wantNoEffort() {
	f.t.Helper()
	if _, ok := f.effortControl(); ok {
		f.t.Fatalf("the effort control is shown; texts %q", f.T.Texts())
	}
}

func (f *fixture) chooseEffort(option string) {
	f.t.Helper()
	f.clickControl(locales.WorkersFormEffort())
	f.click(option)
}

func TestCreateShowsTheEffortUnderTheModel(t *testing.T) {
	f := newPanelFixture(t, effortCrew)
	f.wantEffort(locales.WorkersFormEffortDefault())
	f.wantShown(locales.WorkersFormEffortHelper())
	model, effort, description := f.top(locales.WorkersFormModelHelper(claudeName)), f.top(locales.WorkersFormEffortHelper()),
		f.top(locales.WorkersFormDescriptionOptional())
	if model >= effort || effort >= description {
		t.Fatalf("model helper y=%v, effort helper y=%v, description y=%v; want the effort between them", model, effort, description)
	}
	f.clickControl(locales.WorkersFormEffort())
	f.wantShown("Low", "Medium", "High")
	f.wantHidden("Max")
	f.click("High")
	f.wantEffort("High")
	f.replaceText(locales.WorkersFormName(), "Nova")
	f.click(locales.WorkersCreateWorker())
	body := f.lastPost()
	f.wantKeys(body, "description", "engine", "engine_efforts", "name")
	f.wantEfforts(body, map[string]string{"claude": "high"})
	if got := f.Fake.Snapshot().Workers[2].EngineEfforts; got["claude"] != "high" {
		t.Fatalf("server efforts = %v, want the picked level", got)
	}
	if n := len(f.Fake.Calls(http.MethodGet, claudeModelsPath)); n != 1 {
		t.Fatalf("claude model list calls = %d, want one list for the model and effort fields", n)
	}
	f.wantTracked()
}

func TestCreateEffortFollowsTheModel(t *testing.T) {
	f := newPanelFixture(t, effortCrew)
	f.replaceText(locales.WorkersFormModel(), "opus")
	f.wantEffort(locales.WorkersFormEffortDefaultNamed("High"))
	f.chooseEffort("Max")
	f.replaceText(locales.WorkersFormModel(), "sonnet")
	f.wantEffort("Max")
	f.wantShown(locales.WorkersFormEffortUnsupported("Max"))
	f.wantHidden(locales.WorkersFormEffortHelper())
	f.replaceText(locales.WorkersFormName(), "Nova")
	f.click(locales.WorkersCreateWorker())
	body := f.lastPost()
	f.wantModels(body, map[string]string{"claude": "sonnet"})
	f.wantEfforts(body, map[string]string{"claude": "max"})
}

func TestCreateInheritsNothingFromTheBee(t *testing.T) {
	f := newPanelFixture(t, func(st *fakeapi.State) {
		effortCrew(st)
		st.SystemConfigs = map[string]string{"engine_models_bee": `{"claude":"opus"}`, "engine_efforts_bee": `{"claude":"medium"}`}
	})
	f.wantEffort(locales.WorkersFormEffortDefault())
	f.wantHidden(locales.WorkersFormEffortDefaultNamed("Medium"), locales.WorkersFormEffortDefaultNamed("High"))
	if got := f.fieldText(locales.WorkersFormModel()); got != "" {
		t.Fatalf("model field = %q, want it empty", got)
	}
	if got := f.placeholder(locales.WorkersFormModel()); got != locales.WorkersFormModelPlaceholder() {
		t.Fatalf("model placeholder = %q, want %q", got, locales.WorkersFormModelPlaceholder())
	}
	f.replaceText(locales.WorkersFormModel(), "opus")
	f.wantEffort(locales.WorkersFormEffortDefaultNamed("High"))
	f.replaceText(locales.WorkersFormName(), "Nova")
	f.click(locales.WorkersCreateWorker())
	body := f.lastPost()
	f.wantKeys(body, "description", "engine", "engine_models", "name")
	f.wantEfforts(body, nil)
}

func TestCreateEffortFollowsTheEngine(t *testing.T) {
	f := newPanelFixture(t, effortCrew)
	f.wantEffort(locales.WorkersFormEffortDefault())
	f.clickControl(locales.WorkersFormEngine())
	f.click(codexName)
	f.wantNoEffort()
	f.wantHidden(locales.WorkersFormEffortHelper())
	f.clickControl(locales.WorkersFormEngine())
	f.click(piName)
	f.wantShown(locales.WorkersFormEffortTextHelper(piName))
	f.replaceText(locales.WorkersFormEffort(), " turbo ")
	f.replaceText(locales.WorkersFormName(), "Nova")
	f.click(locales.WorkersCreateWorker())
	body := f.lastPost()
	f.wantEfforts(body, map[string]string{"pi": "turbo"})
	if body["engine"] != "pi" {
		t.Fatalf("POST body = %v, want pi", body)
	}
}

func TestEditShowsAndChangesTheEffort(t *testing.T) {
	f := editFixture(t, "w1", effortCrew)
	f.click(locales.WorkerDetailEditInfo())
	f.wantEffort("Max")
	model, effort, args := f.top(locales.WorkersFormModel()), f.top(locales.WorkersFormEffortHelper()), f.top(locales.WorkersFormEngineArgsHelper(claudeName))
	if model >= effort || effort >= args {
		t.Fatalf("model y=%v, effort helper y=%v, args helper y=%v; want the effort between the model and the args", model, effort, args)
	}
	f.chooseEffort("Low")
	f.click(locales.WorkerDetailSaveInfo())
	body := f.lastPut(alicePath)
	if keys := slices.Sorted(maps.Keys(body)); !slices.Equal(keys, []string{"description", "engine_args", "engine_efforts"}) {
		t.Fatalf("PUT keys = %q, want description, engine_args, engine_efforts; body %v", keys, body)
	}
	f.wantEfforts(body, map[string]string{"claude": "low"})
	f.wantHidden(locales.WorkerDetailEditInfoTitle(), "Low")
	f.wantShown(claudeName + " · opus")
	calls := f.Fake.Calls(http.MethodGet, claudeModelsPath)
	if len(calls) != 1 || calls[0].Query != "worker_id=w1" {
		t.Fatalf("model list calls = %+v, want one for w1", calls)
	}
	f.wantTracked()
}

func TestEditLeavesAnUnchangedEffortOut(t *testing.T) {
	f := editFixture(t, "w1", effortCrew)
	f.click(locales.WorkerDetailEditInfo())
	f.replaceText(locales.WorkersFormDescription(), "Ships every release")
	f.click(locales.WorkerDetailSaveInfo())
	f.wantEfforts(f.lastPut(alicePath), nil)
}

func TestEditClearsTheEffort(t *testing.T) {
	f := editFixture(t, "w1", effortCrew)
	f.click(locales.WorkerDetailEditInfo())
	f.chooseEffort(locales.WorkersFormEffortDefaultNamed("High"))
	f.click(locales.WorkerDetailSaveInfo())
	f.wantEfforts(f.lastPut(alicePath), map[string]string{"claude": ""})
	if got := f.Fake.Snapshot().Workers[0].EngineEfforts; len(got) != 0 {
		t.Fatalf("server efforts = %v, want none", got)
	}
}

func TestEditKeepsAnEffortTheModelLacks(t *testing.T) {
	f := editFixture(t, "w1", effortCrew)
	f.click(locales.WorkerDetailEditInfo())
	f.wantHidden(locales.WorkersFormEffortUnsupported("Max"))
	f.replaceText(locales.WorkersFormModel(), "son")
	f.click("sonnet")
	f.wantEffort("Max")
	f.wantShown(locales.WorkersFormEffortUnsupported("Max"))
	f.clickControl(locales.WorkersFormEffort())
	f.wantShown("Low", "Medium", "High", "Max")
	f.T.Key(0, ui.KeyEscape)
	f.settle()
	f.click(locales.WorkerDetailSaveInfo())
	body := f.lastPut(alicePath)
	f.wantModels(body, map[string]string{"claude": "sonnet"})
	f.wantEfforts(body, nil)
	if got := f.Fake.Snapshot().Workers[0].EngineEfforts; got["claude"] != "max" {
		t.Fatalf("server efforts = %v, want max kept", got)
	}
}

func TestEditEffortOfAnOldEngine(t *testing.T) {
	f := editFixture(t, "w2", func(st *fakeapi.State) {
		effortCrew(st)
		st.Workers[1].EngineEfforts = map[string]string{"codex": "high"}
	})
	f.click(locales.WorkerDetailEditInfo())
	f.wantShown(locales.WorkersFormEffortTextHelper(codexName))
	if got := f.fieldText(locales.WorkersFormEffort()); got != "high" {
		t.Fatalf("effort field = %q, want the stored level as text", got)
	}
	f.replaceText(locales.WorkersFormEffort(), "")
	f.wantShown(locales.WorkersFormEffortTextHelper(codexName))
	f.click(locales.WorkerDetailSaveInfo())
	f.wantEfforts(f.lastPut(bobPath), map[string]string{"codex": ""})
}

func TestEditEffortWithoutSupportIsHidden(t *testing.T) {
	f := editFixture(t, "w2", effortCrew)
	f.click(locales.WorkerDetailEditInfo())
	f.wantShown(locales.WorkersFormModelHelper(codexName))
	f.wantNoEffort()
	f.wantHidden(locales.WorkersFormEffort())
}

func TestEditEffortWhenTheListFails(t *testing.T) {
	f := editFixture(t, "w1", effortCrew)
	f.Fake.FailNext(http.MethodGet, claudeModelsPath, http.StatusBadGateway, map[string]string{"error": "timed out"})
	f.click(locales.WorkerDetailEditInfo())
	f.wantShown(locales.WorkersFormEffortTextHelper(claudeName))
	if got := f.fieldText(locales.WorkersFormEffort()); got != "max" {
		t.Fatalf("effort field = %q, want the stored level as text", got)
	}
}

func TestEditEffortOfAnUninstalledEngine(t *testing.T) {
	f := editFixture(t, "w1", func(st *fakeapi.State) {
		engineCrew("gone", "pi")(st)
		st.Workers[0].EngineEfforts = map[string]string{"gone": "max"}
	})
	f.click(locales.WorkerDetailEditInfo())
	f.wantShown(locales.WorkersFormEffortTextHelper("gone"))
	if got := f.fieldText(locales.WorkersFormEffort()); got != "max" {
		t.Fatalf("effort field = %q, want the stored level", got)
	}
	if n := len(f.Fake.Calls(http.MethodGet, "/api/engines/")); n != 0 {
		t.Fatalf("model list calls = %d for an uninstalled engine, want none", n)
	}
}
