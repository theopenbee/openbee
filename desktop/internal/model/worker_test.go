package model

import (
	"maps"
	"reflect"
	"testing"

	"github.com/theopenbee/openbee/desktop/internal/api"
)

func TestAdvancedCount(t *testing.T) {
	tests := []struct {
		name string
		form CreateForm
		want int
	}{
		{"zero when nothing is set", CreateForm{Engine: "claude"}, 0},
		{
			"ignores whitespace-only text",
			CreateForm{Engine: "claude", Constraints: "  ", WorkDir: "\n", EngineArgs: map[string]string{"claude": " "}},
			0,
		},
		{"counts each filled text setting", CreateForm{Engine: "claude", Constraints: "be brief", WorkDir: "/tmp/w"}, 2},
		{"counts engine args", CreateForm{Engine: "claude", EngineArgs: map[string]string{"claude": "--effort high"}}, 1},
		{
			"counts only the selected engine args",
			CreateForm{Engine: "pi", EngineArgs: map[string]string{"claude": "--effort high"}},
			0,
		},
		{
			"counts permissions once however many scopes are selected",
			CreateForm{Engine: "claude", Scopes: []string{"read:workers", "read:tasks"}},
			1,
		},
		{
			"counts every setting when all are filled",
			CreateForm{
				Engine:      "claude",
				Constraints: "c",
				WorkDir:     "/w",
				EngineArgs:  map[string]string{"claude": "--x"},
				Scopes:      []string{"read:tasks"},
			},
			4,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.form.AdvancedCount(); got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestCreateFormRequestMinimal(t *testing.T) {
	got := CreateForm{Name: "  sam  ", Engine: "pi", Description: "helper"}.Request()
	want := api.CreateWorkerRequest{Name: "sam", Engine: "pi", Description: "helper"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestCreateFormRequestFull(t *testing.T) {
	got := CreateForm{
		Name:        "sam",
		Engine:      "codex",
		Description: "d",
		Constraints: "be brief",
		WorkDir:     "/work/sam",
		EngineArgs:  map[string]string{"claude": "", "codex": "--x", "pi": "  "},
		Scopes:      []string{"read:tasks", "read:workers"},
	}.Request()
	want := api.CreateWorkerRequest{
		Name:             "sam",
		Engine:           "codex",
		Description:      "d",
		Constraints:      "be brief",
		WorkDir:          "/work/sam",
		PermissionScopes: "read:tasks,read:workers",
		EngineArgs:       map[string]string{"codex": "--x"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestCreateFormRequestOmitsBlankEngineArgs(t *testing.T) {
	got := CreateForm{Name: "sam", Engine: "claude", EngineArgs: map[string]string{"claude": " ", "pi": ""}}.Request()
	if got.EngineArgs != nil {
		t.Fatalf("got %#v, want nil", got.EngineArgs)
	}
}

func existingWorker(mutate ...func(*api.Worker)) api.Worker {
	w := api.Worker{
		ID:          "w1",
		Name:        "sam",
		Description: "helper",
		WorkDir:     "/work/sam",
		Engine:      "claude",
		EngineArgs:  map[string]string{"claude": "--effort high"},
	}
	for _, f := range mutate {
		f(&w)
	}
	return w
}

func unchangedEdit(w api.Worker) EditForm {
	return EditForm{
		Name:        w.Name,
		Description: w.Description,
		WorkDir:     w.WorkDir,
		Engine:      w.Engine,
		EngineArgs:  maps.Clone(w.EngineArgs),
	}
}

func TestEditUpdateUnchanged(t *testing.T) {
	w := existingWorker()
	got, ok := EditUpdate(w, unchangedEdit(w))
	if ok || !reflect.DeepEqual(got, api.UpdateWorkerRequest{}) {
		t.Fatalf("got (%#v, %v), want an empty request and false", got, ok)
	}
}

func TestEditUpdateUnchangedIgnoresBlankArgsAndWorkDirPadding(t *testing.T) {
	w := existingWorker()
	f := unchangedEdit(w)
	f.WorkDir = "  /work/sam \n"
	f.EngineArgs["pi"] = "  "
	if _, ok := EditUpdate(w, f); ok {
		t.Fatal("blank engine args and work dir padding must not count as changes")
	}
}

func TestEditUpdateOnlyChanged(t *testing.T) {
	w := existingWorker()
	f := unchangedEdit(w)
	f.Description = "new helper"
	f.WorkDir = "  /work/other  "
	got, ok := EditUpdate(w, f)
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if got.Name != nil {
		t.Fatalf("Name = %q, want nil for an unchanged name", *got.Name)
	}
	if got.WorkDir == nil || *got.WorkDir != "/work/other" {
		t.Fatalf("WorkDir = %v, want the trimmed path", got.WorkDir)
	}
	if got.Description == nil || *got.Description != "new helper" {
		t.Fatalf("Description = %v, want %q", got.Description, "new helper")
	}
	if got.Engine != nil {
		t.Fatalf("Engine = %q, want nil for an unchanged engine", *got.Engine)
	}
	if got.EngineArgs == nil || !maps.Equal(*got.EngineArgs, w.EngineArgs) {
		t.Fatalf("EngineArgs = %v, want the full edited map", got.EngineArgs)
	}
	if got.Constraints != nil || got.PermissionScopes != nil {
		t.Fatalf("Constraints and PermissionScopes must stay nil, got %#v", got)
	}
}

func TestEditUpdateNameChange(t *testing.T) {
	w := existingWorker()
	f := unchangedEdit(w)
	f.Name = "sam2"
	got, ok := EditUpdate(w, f)
	if !ok || got.Name == nil || *got.Name != "sam2" {
		t.Fatalf("got (%#v, %v), want Name sam2", got, ok)
	}
	if got.WorkDir != nil {
		t.Fatalf("WorkDir = %q, want nil for an unchanged work dir", *got.WorkDir)
	}
}

func TestEditUpdateEngineChange(t *testing.T) {
	w := existingWorker()
	f := unchangedEdit(w)
	f.Engine = "pi"
	got, ok := EditUpdate(w, f)
	if !ok || got.Engine == nil || *got.Engine != "pi" {
		t.Fatalf("got (%#v, %v), want Engine pi", got, ok)
	}
}

func TestEditUpdateKeepsAnEmptyEngine(t *testing.T) {
	w := existingWorker(func(w *api.Worker) { w.Engine = "" })
	f := unchangedEdit(w)
	f.Description = "new helper"
	got, ok := EditUpdate(w, f)
	if !ok || got.Engine != nil {
		t.Fatalf("got (%#v, %v), want the follow-the-system-default engine left out", got, ok)
	}
}

func TestEditUpdateKeepsAnUninstalledEngine(t *testing.T) {
	w := existingWorker(func(w *api.Worker) { w.Engine = "gone" })
	f := unchangedEdit(w)
	f.Name = "sam2"
	got, ok := EditUpdate(w, f)
	if !ok || got.Engine != nil {
		t.Fatalf("got (%#v, %v), want the stored engine left out", got, ok)
	}
}

func TestEditUpdateEngineArgsSendsTheFullEditedMap(t *testing.T) {
	w := existingWorker()
	f := unchangedEdit(w)
	f.EngineArgs = map[string]string{"claude": "", "pi": "--x"}
	got, ok := EditUpdate(w, f)
	if !ok || got.EngineArgs == nil {
		t.Fatalf("got (%#v, %v), want engine args", got, ok)
	}
	if want := (map[string]string{"claude": "", "pi": "--x"}); !maps.Equal(*got.EngineArgs, want) {
		t.Fatalf("EngineArgs = %v, want %v", *got.EngineArgs, want)
	}
}

func TestEditUpdateClearedEngineArgsSendsAnEmptyObject(t *testing.T) {
	w := existingWorker()
	f := unchangedEdit(w)
	f.EngineArgs = nil
	got, ok := EditUpdate(w, f)
	if !ok || got.EngineArgs == nil || *got.EngineArgs == nil || len(*got.EngineArgs) != 0 {
		t.Fatalf("got (%#v, %v), want an empty non-nil map", got, ok)
	}
}

func TestEditUpdateWorkerWithoutArgs(t *testing.T) {
	w := existingWorker(func(w *api.Worker) { w.EngineArgs = nil })
	f := unchangedEdit(w)
	f.EngineArgs = map[string]string{"claude": "  "}
	if _, ok := EditUpdate(w, f); ok {
		t.Fatal("a blank-only args map equals a worker without args")
	}
}

func TestEditUpdateDoesNotAliasTheForm(t *testing.T) {
	w := existingWorker()
	f := unchangedEdit(w)
	f.EngineArgs["pi"] = "--x"
	got, _ := EditUpdate(w, f)
	f.EngineArgs["pi"] = "changed"
	if (*got.EngineArgs)["pi"] != "--x" {
		t.Fatalf("request aliases the form map: %v", *got.EngineArgs)
	}
}

func TestCreateFormRequestSendsOnlyTheSelectedEngineModel(t *testing.T) {
	got := CreateForm{Name: "sam", Engine: "pi", EngineModels: map[string]string{"pi": " openai/gpt-5 ", "claude": "opus", "codex": ""}}.Request()
	if want := (map[string]string{"pi": "openai/gpt-5"}); !maps.Equal(got.EngineModels, want) {
		t.Fatalf("EngineModels = %#v, want %#v", got.EngineModels, want)
	}
}

func TestCreateFormRequestOmitsBlankEngineModels(t *testing.T) {
	tests := []struct {
		name string
		form CreateForm
	}{
		{"a blank model", CreateForm{Name: "sam", Engine: "pi", EngineModels: map[string]string{"pi": " ", "claude": "opus"}}},
		{"no model for the engine", CreateForm{Name: "sam", Engine: "pi", EngineModels: map[string]string{"claude": "opus"}}},
		{"no engine", CreateForm{Name: "sam", EngineModels: map[string]string{"": "opus", "claude": "opus"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.form.Request(); got.EngineModels != nil {
				t.Fatalf("EngineModels = %#v, want nil", got.EngineModels)
			}
		})
	}
}

func modelWorker() api.Worker {
	return existingWorker(func(w *api.Worker) {
		w.EngineModels = map[string]string{"claude": "opus", "gone": "old-model"}
	})
}

func modelEdit(w api.Worker) EditForm {
	return NewEditForm(w)
}

func TestNewEditFormCopiesTheWorker(t *testing.T) {
	w := modelWorker()
	f := NewEditForm(w)
	if want := unchangedEdit(w); f.Name != want.Name || f.Description != want.Description || f.WorkDir != want.WorkDir ||
		f.Engine != want.Engine || !maps.Equal(f.EngineArgs, want.EngineArgs) {
		t.Fatalf("form = %#v, want the worker's fields", f)
	}
	f.EngineArgs["claude"] = "--x"
	f.EngineModels["claude"] = "sonnet"
	if w.EngineArgs["claude"] != "--effort high" || w.EngineModels["claude"] != "opus" || f.InitialEngineModels["claude"] != "opus" {
		t.Fatalf("form aliases the worker: args %v, models %v, initial %v", w.EngineArgs, w.EngineModels, f.InitialEngineModels)
	}
	if empty := NewEditForm(api.Worker{}); empty.EngineArgs == nil || empty.EngineModels == nil || empty.InitialEngineModels == nil {
		t.Fatalf("form = %#v, want empty maps for a worker without them", empty)
	}
}

func TestEditUpdateUnchangedModels(t *testing.T) {
	w := modelWorker()
	f := modelEdit(w)
	f.EngineModels["claude"] = "  opus "
	f.EngineModels["pi"] = " "
	if got, ok := EditUpdate(w, f); ok {
		t.Fatalf("got (%#v, true), want padding and blank models to count as unchanged", got)
	}
}

func TestEditUpdateSendsOnlyChangedModels(t *testing.T) {
	w := modelWorker()
	f := modelEdit(w)
	f.EngineModels["claude"] = " sonnet "
	f.EngineModels["pi"] = "openai/gpt-5"
	got, ok := EditUpdate(w, f)
	if !ok || got.EngineModels == nil {
		t.Fatalf("got (%#v, %v), want engine models", got, ok)
	}
	if want := (map[string]string{"claude": "sonnet", "pi": "openai/gpt-5"}); !maps.Equal(*got.EngineModels, want) {
		t.Fatalf("EngineModels = %v, want %v", *got.EngineModels, want)
	}
}

func TestEditUpdateClearedModelRemovesTheEntry(t *testing.T) {
	w := modelWorker()
	f := modelEdit(w)
	f.EngineModels["claude"] = "  "
	got, ok := EditUpdate(w, f)
	if !ok || got.EngineModels == nil {
		t.Fatalf("got (%#v, %v), want engine models", got, ok)
	}
	if want := (map[string]string{"claude": ""}); !maps.Equal(*got.EngineModels, want) {
		t.Fatalf("EngineModels = %v, want %v", *got.EngineModels, want)
	}
}

func TestEditUpdateOmitsUnchangedModels(t *testing.T) {
	w := modelWorker()
	f := modelEdit(w)
	f.Description = "new helper"
	got, ok := EditUpdate(w, f)
	if !ok || got.EngineModels != nil {
		t.Fatalf("got (%#v, %v), want the unchanged models left out", got, ok)
	}
}

func TestEditUpdateKeepsModelsChangedWhileEditing(t *testing.T) {
	w := modelWorker()
	f := modelEdit(w)
	f.EngineModels["claude"] = "sonnet"
	live := modelWorker()
	live.EngineModels = map[string]string{"claude": "haiku", "gone": "new-model", "pi": "openai/gpt-5"}
	got, ok := EditUpdate(live, f)
	if !ok || got.EngineModels == nil {
		t.Fatalf("got (%#v, %v), want engine models", got, ok)
	}
	if want := (map[string]string{"claude": "sonnet"}); !maps.Equal(*got.EngineModels, want) {
		t.Fatalf("EngineModels = %v, want only the model edited in the form", *got.EngineModels)
	}
}

func TestEditUpdateLeavesModelsChangedElsewhereAlone(t *testing.T) {
	w := modelWorker()
	f := modelEdit(w)
	live := modelWorker()
	live.EngineModels = map[string]string{"pi": "openai/gpt-5"}
	if got, ok := EditUpdate(live, f); ok {
		t.Fatalf("got (%#v, true), want no update when only another client changed the models", got)
	}
	f.Description = "new helper"
	got, ok := EditUpdate(live, f)
	if !ok || got.EngineModels != nil {
		t.Fatalf("got (%#v, %v), want the models left out", got, ok)
	}
}

func TestNewEditFormKeepsTheAvatar(t *testing.T) {
	w := existingWorker(func(w *api.Worker) { w.Avatar = "mfers/00042" })
	if f := NewEditForm(w); f.Avatar != "mfers/00042" {
		t.Fatalf("form avatar = %q, want the worker's", f.Avatar)
	}
}

func TestEditUpdateOmitsAnUnchangedAvatar(t *testing.T) {
	w := existingWorker(func(w *api.Worker) { w.Avatar = "mfers/00042" })
	f := NewEditForm(w)
	if _, ok := EditUpdate(w, f); ok {
		t.Fatal("an unchanged avatar must not count as a change")
	}
	f.Description = "changed"
	got, ok := EditUpdate(w, f)
	if !ok || got.Avatar != nil {
		t.Fatalf("got (%#v, %v), want an update without the avatar", got, ok)
	}
}

func TestEditUpdateSetsAndClearsTheAvatar(t *testing.T) {
	w := existingWorker(func(w *api.Worker) { w.Avatar = "mfers/00042" })
	for _, next := range []string{"mfers/00007", ""} {
		f := NewEditForm(w)
		f.Avatar = next
		got, ok := EditUpdate(w, f)
		if !ok || got.Avatar == nil || *got.Avatar != next {
			t.Fatalf("avatar %q: got (%#v, %v), want the avatar sent", next, got, ok)
		}
		if got.Name != nil || got.WorkDir != nil || got.Engine != nil {
			t.Fatalf("avatar %q: got %#v, want only the avatar and the always-sent fields", next, got)
		}
	}
}

func TestCreateFormRequestSendsOnlyTheSelectedEngineEffort(t *testing.T) {
	got := CreateForm{Name: "sam", Engine: "pi", EngineEfforts: map[string]string{"pi": " high ", "claude": "max"}}.Request()
	if want := (map[string]string{"pi": "high"}); !maps.Equal(got.EngineEfforts, want) {
		t.Fatalf("EngineEfforts = %#v, want %#v", got.EngineEfforts, want)
	}
	if got := (CreateForm{Name: "sam", Engine: "pi", EngineEfforts: map[string]string{"pi": " ", "claude": "max"}}).Request(); got.EngineEfforts != nil {
		t.Fatalf("EngineEfforts = %#v, want nil for a blank effort", got.EngineEfforts)
	}
	if n := (CreateForm{Engine: "pi", EngineEfforts: map[string]string{"pi": "high"}}).AdvancedCount(); n != 0 {
		t.Fatalf("AdvancedCount = %d, want the effort left out of the advanced section", n)
	}
}

func effortWorker() api.Worker {
	return existingWorker(func(w *api.Worker) {
		w.EngineEfforts = map[string]string{"claude": "high", "gone": "max"}
	})
}

func TestNewEditFormCopiesTheEfforts(t *testing.T) {
	w := effortWorker()
	f := NewEditForm(w)
	f.EngineEfforts["claude"] = "low"
	if w.EngineEfforts["claude"] != "high" || f.InitialEngineEfforts["claude"] != "high" {
		t.Fatalf("form aliases the worker: efforts %v, initial %v", w.EngineEfforts, f.InitialEngineEfforts)
	}
	if empty := NewEditForm(api.Worker{}); empty.EngineEfforts == nil || empty.InitialEngineEfforts == nil {
		t.Fatalf("form = %#v, want empty maps for a worker without efforts", empty)
	}
}

func TestEditUpdateSendsOnlyChangedEfforts(t *testing.T) {
	w := effortWorker()
	f := NewEditForm(w)
	f.EngineEfforts["claude"] = " high "
	if got, ok := EditUpdate(w, f); ok {
		t.Fatalf("got (%#v, true), want padding to count as unchanged", got)
	}
	f.EngineEfforts["claude"] = ""
	f.EngineEfforts["pi"] = "low"
	got, ok := EditUpdate(w, f)
	if !ok || got.EngineEfforts == nil || got.EngineModels != nil {
		t.Fatalf("got (%#v, %v), want only engine efforts", got, ok)
	}
	if want := (map[string]string{"claude": "", "pi": "low"}); !maps.Equal(*got.EngineEfforts, want) {
		t.Fatalf("EngineEfforts = %v, want %v", *got.EngineEfforts, want)
	}
}

func TestEditUpdateLeavesEffortsChangedElsewhereAlone(t *testing.T) {
	w := effortWorker()
	f := NewEditForm(w)
	live := effortWorker()
	live.EngineEfforts = map[string]string{"pi": "max"}
	f.Description = "new helper"
	got, ok := EditUpdate(live, f)
	if !ok || got.EngineEfforts != nil {
		t.Fatalf("got (%#v, %v), want the efforts left out", got, ok)
	}
}
