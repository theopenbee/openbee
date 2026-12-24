package worker_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/fakeapi"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/views/execution"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
	"github.com/theopenbee/openbee/desktop/locales"
)

const routinesPath = "/api/workers/w1/tasks"

func withRoutines(tasks ...api.WorkerTask) func(st *fakeapi.State) {
	return func(st *fakeapi.State) {
		crew(st)
		st.WorkerTasks = map[string][]api.WorkerTask{"w1": tasks}
	}
}

func at(d time.Duration) *int64 {
	ms := time.Now().Add(d).UnixMilli()
	return &ms
}

func indexOf(texts []string, text string) int {
	return slices.Index(texts, text)
}

func TestPanelListsScheduledTasks(t *testing.T) {
	done := time.Now().Add(-time.Hour).UnixMilli()
	run := api.ExecutionSummary{ID: "e5", Status: "failed", StartedAt: done - 12_000, CompletedAt: &done}
	recurring := api.WorkerTask{ID: "t1", Instruction: "Check the  broken\nlinks", Type: "scheduled", Status: "pending", CronExpr: "0 9 * * 1", NextRunAt: at(72 * time.Hour), LastRun: &run}
	once := api.WorkerTask{ID: "t2", Instruction: "Send the launch email", Type: "countdown", Status: "pending", ScheduledAt: at(48 * time.Hour)}
	f := newFixture(t, wideW, route.ChatPanel("w1", route.PanelConstraints), withRoutines(recurring, once))
	f.wantShown(locales.WorkerRoutines(), "Check the broken links", "0 9 * * 1", "Send the launch email", locales.ChatTaskTypeCountdown(),
		execution.RunLabel(run, true))

	texts := f.T.Texts()
	nextOnce := locales.WorkerRoutinesNext(model.MessageTime(*once.ScheduledAt, time.Now(), "en"))
	nextRecurring := locales.WorkerRoutinesNext(model.MessageTime(*recurring.NextRunAt, time.Now(), "en"))
	if i, j := indexOf(texts, nextOnce), indexOf(texts, nextRecurring); i < 0 || j < 0 || i > j {
		t.Fatalf("next runs at %d and %d, want the sooner one first; texts %q", i, j, texts)
	}
	if i, j := indexOf(texts, "Send the launch email"), indexOf(texts, "Check the broken links"); i > j {
		t.Fatalf("tasks at %d and %d, want the sooner one first", i, j)
	}

	f.click("Check the broken links")
	if got, want := f.router.Location(), route.ChatRun(route.Param(api.WorkerConversation("w1")), "e5"); got != want {
		t.Fatalf("location = %q, want %q", got, want)
	}
}

func TestPanelRoutineWithoutARunIsNotALink(t *testing.T) {
	once := api.WorkerTask{ID: "t2", Instruction: "Send the launch email", Type: "countdown", Status: "pending", ScheduledAt: at(48 * time.Hour)}
	f := newFixture(t, wideW, route.ChatPanel("w1", route.PanelConstraints), withRoutines(once))
	before := f.router.Location()
	f.click("Send the launch email")
	if got := f.router.Location(); got != before {
		t.Fatalf("location = %q after clicking a task that never ran, want %q", got, before)
	}
	for _, text := range f.T.Texts() {
		if strings.HasPrefix(text, locales.ExecutionLatest()) {
			t.Fatalf("a task that never ran shows %q", text)
		}
	}
}

func TestPanelHidesRoutinesWhenThereAreNone(t *testing.T) {
	f := newFixture(t, wideW, route.ChatPanel("w1", route.PanelConstraints), crew)
	if n := len(f.gets(routinesPath)); n != 1 {
		t.Fatalf("%d routine fetches, want 1", n)
	}
	f.wantHidden(locales.WorkerRoutines(), locales.WorkerRoutinesLoadError())
}

func TestPanelRoutinesLoadErrors(t *testing.T) {
	once := api.WorkerTask{ID: "t2", Instruction: "Send the launch email", Type: "countdown", Status: "pending", ScheduledAt: at(48 * time.Hour)}
	open := func(status int) *fixture {
		f := newFixture(t, wideW, route.Chat("w1"), withRoutines(once))
		f.Fake.FailNext(http.MethodGet, routinesPath, status, map[string]string{"error": "tasks down"})
		f.router.Replace(route.ChatPanel("w1", route.PanelConstraints))
		f.settle()
		return f
	}

	old := open(http.StatusNotFound)
	old.wantHidden(locales.WorkerRoutines(), locales.WorkerRoutinesLoadError())
	old.wantShown(locales.WorkerDetailEditInfo())

	broken := open(http.StatusInternalServerError)
	broken.wantShown(locales.WorkerRoutinesLoadError())
	broken.click(locales.CommonRetry())
	broken.settle()
	broken.wantHidden(locales.WorkerRoutinesLoadError())
	broken.wantShown(locales.WorkerRoutines(), "Send the launch email")
}
