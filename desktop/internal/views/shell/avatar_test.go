package shell_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/fakeapi"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
	"github.com/theopenbee/openbee/desktop/locales"
)

func TestRowsShowWorkerAvatarImages(t *testing.T) {
	now := time.Now()
	workers := team()
	workers[1].Status = "working"
	f := newFixture(t, wideW, wideH, route.Chat("bee"), func(st *fakeapi.State) {
		seed(workers, conversation("w1", said("worker", "done", now), 0), conversation("w2", said("worker", "busy", now), 0))(st)
		refs := st.AddAvatarPack("mfers", nil, 4)
		st.Workers[0].Avatar = refs[0]
		st.Workers[1].Avatar = refs[1]
	})
	f.wantShown("Alice", "Bob", "Carol", locales.StatusesWorking())
	if f.T.HasText("AL") || f.T.HasText("BO") {
		t.Fatalf("rows with avatar images still show initials; texts %q", f.T.Texts())
	}
	f.wantHidden("CA")
	f.wantShown(locales.StatusesIdle())
	for _, path := range []string{"/api/avatars/mfers/00001", "/api/avatars/mfers/00002"} {
		if n := len(f.Fake.Calls(http.MethodGet, path)); n != 1 {
			t.Fatalf("GET %s ran %d times, want once", path, n)
		}
	}
}

func TestRowAvatarFallsBackToFaceWhenTheImageFails(t *testing.T) {
	f := newFixture(t, wideW, wideH, route.ChatPath, nil)
	f.Fake.Update(func(st *fakeapi.State) {
		seed(team())(st)
		refs := st.AddAvatarPack("mfers", nil, 2)
		st.Workers[0].Avatar = refs[0]
		st.Workers[0].Status = "working"
	})
	f.Fake.FailNext(http.MethodGet, "/api/avatars/mfers/00001", http.StatusInternalServerError, map[string]any{"error": "boom"})
	f.Store.Workers.Invalidate()
	f.Store.Conversations.Invalidate()
	f.Settle()
	f.wantShown("Alice")
	f.wantHidden("AL")
	r, ok := f.T.Find(locales.StatusesWorking())
	if !ok {
		t.Fatal("missing working avatar")
	}
	got := f.T.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/4))
	want := theme.Light().Avatars[model.AvatarIndex("w1")]
	if got.R != want.R || got.G != want.G || got.B != want.B {
		t.Errorf("fallback portrait color is %v, want %v", got, want)
	}
	f.untracked()
	if n := len(f.Fake.Calls(http.MethodGet, "/api/avatars/mfers/00001")); n != 1 {
		t.Fatalf("the failed image was fetched %d times, want once", n)
	}
}

func TestRowAvatarFollowsTheRunPhase(t *testing.T) {
	now := time.Now()
	f := newFixture(t, wideW, wideH, route.Chat("bee"), seed(team(), conversation("w1", said("worker", "done", now), 0)))
	phase := func(state, phase string) {
		f.t.Helper()
		f.Fake.Emit(api.ChatEvent{Type: "task", ConversationID: api.WorkerConversation("w1"), TaskID: "t1", WorkerID: "w1", State: state, ExecutionID: "e1", Phase: phase})
		f.Fix.Await(t, func() bool {
			act := f.Store.Activity(api.WorkerConversation("w1"))
			return act.Phase == phase && (state == "running") == (act.State == "running")
		})
		f.Settle()
	}

	phase("running", "thinking")
	f.wantShown(locales.AvatarStateThinking())
	f.wantHidden(locales.StatusesWorking())

	phase("running", "working")
	f.wantShown(locales.StatusesWorking())
	f.wantHidden(locales.AvatarStateThinking())

	phase("completed", "")
	f.wantHidden(locales.StatusesWorking(), locales.AvatarStateThinking())
}
