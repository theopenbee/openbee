package store_test

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/fakeapi"
)

const routinesPath = "/api/workers/w1/tasks"

func withRoutines(st *fakeapi.State) {
	team(st)
	next := int64(5000)
	done := int64(1900)
	st.WorkerTasks = map[string][]api.WorkerTask{"w1": {
		{ID: "t1", Instruction: "Check links", Type: "scheduled", Status: "pending", CronExpr: "0 9 * * *", NextRunAt: &next,
			LastRun: &api.ExecutionSummary{ID: "e1", Status: "completed", StartedAt: 1100, CompletedAt: &done}},
		{ID: "t2", Instruction: "Reply now", Type: "immediate", Status: "pending"},
		{ID: "t3", Instruction: "Old report", Type: "countdown", Status: "completed"},
	}}
}

func TestWorkerRoutinesListPendingScheduledTasks(t *testing.T) {
	st, fake, fix := loaded(t, withRoutines)
	r := st.WorkerRoutines("w1")
	r.Ensure()
	fix.Settle(t)
	if !r.Loaded || len(r.Data) != 1 || r.Data[0].ID != "t1" {
		t.Fatalf("routines = %+v (err %v), want only t1", r.Data, r.Err)
	}
	if run := r.Data[0].LastRun; run == nil || run.ID != "e1" {
		t.Fatalf("last run = %+v, want e1", run)
	}
	calls := fake.Calls(http.MethodGet, routinesPath)
	if len(calls) != 1 {
		t.Fatalf("%d routine fetches, want 1", len(calls))
	}
	q, err := url.ParseQuery(calls[0].Query)
	if err != nil || q.Get("type") != api.RoutineTypes || q.Get("status") != api.RoutineStatuses {
		t.Fatalf("query = %q, want type=%s and status=%s", calls[0].Query, api.RoutineTypes, api.RoutineStatuses)
	}
}

func TestWorkerRoutinesFollowTaskEvents(t *testing.T) {
	st, fake, fix := loaded(t, withRoutines)
	r := st.WorkerRoutines("w1")
	r.Ensure()
	st.SetActive("worker:w1")
	fix.Settle(t)
	gets := func() int { return countCalls(fake, http.MethodGet, routinesPath) }

	fake.Emit(api.ChatEvent{Type: "task", ConversationID: "worker:w1", TaskID: "t1", WorkerID: "w1", State: "running", ExecutionID: "e2"})
	fix.Await(t, func() bool { return gets() == 2 })

	fake.Emit(api.ChatEvent{Type: "task", ConversationID: "worker:w1", TaskID: "t1", WorkerID: "w1", State: "running", ExecutionID: "e2", Phase: "working"})
	fix.Await(t, func() bool { return summaryOf(t, st, "worker:w1").Activity.Phase == "working" })
	fix.Settle(t)
	if n := gets(); n != 2 {
		t.Fatalf("%d routine fetches after a phase change, want 2", n)
	}

	fake.Emit(api.ChatEvent{Type: "message", ConversationID: "bee", Message: &api.ChatMessage{
		ID: "h2", Sender: api.ChatSender{Type: "bee"}, Kind: "handoff", Content: "Daily digest", TS: 3000,
		Handoff: &api.HandoffInfo{WorkerID: "w1", TaskID: "t4", TaskType: "scheduled", ConversationID: "worker:w1"},
	}})
	fix.Await(t, func() bool { return gets() == 3 })
}

func TestWorkerRoutinesOfAnotherWorkerWaitUntilShown(t *testing.T) {
	st, fake, fix := loaded(t, withRoutines)
	r := st.WorkerRoutines("w1")
	r.Ensure()
	st.SetActive("worker:w2")
	fix.Settle(t)
	gets := func() int { return countCalls(fake, http.MethodGet, routinesPath) }

	fake.Emit(api.ChatEvent{Type: "task", ConversationID: "worker:w1", TaskID: "t1", WorkerID: "w1", State: "queued", QueuedAhead: 1})
	fix.Await(t, func() bool { return summaryOf(t, st, "worker:w1").Activity.State == "queued" })
	fix.Settle(t)
	if n := gets(); n != 1 {
		t.Fatalf("%d fetches of a hidden worker's routines, want 1", n)
	}
	r.Ensure()
	fix.Settle(t)
	if n := gets(); n != 2 {
		t.Fatalf("%d fetches after showing the stale routines, want 2", n)
	}
}

func TestWorkerRoutinesRefreshWhenOldOnOpen(t *testing.T) {
	st, fake, fix := loaded(t, withRoutines)
	st.WorkerRoutines("w1").Ensure()
	fix.Settle(t)
	gets := func() int { return countCalls(fake, http.MethodGet, routinesPath) }

	st.WorkerRoutines("w1").Ensure()
	fix.Settle(t)
	if n := gets(); n != 1 {
		t.Fatalf("%d fetches when reopened right away, want 1", n)
	}
	fix.Clock.Advance(time.Minute)
	st.WorkerRoutines("w1").Ensure()
	fix.Settle(t)
	if n := gets(); n != 2 {
		t.Fatalf("%d fetches when reopened a minute later, want 2", n)
	}
}

func TestPhaseChangesDoNotRefetchHandoffChats(t *testing.T) {
	st, fake, fix := loaded(t, withHandoff)
	ensured(t, st, fix, "bee")
	st.SetActive("bee")
	fix.Settle(t)
	gets := func() int { return countCalls(fake, http.MethodGet, conversationPath("bee", "messages")) }

	fake.Emit(api.ChatEvent{Type: "task", ConversationID: "worker:w1", TaskID: "t1", WorkerID: "w1", State: "running", ExecutionID: "e1", Phase: "thinking"})
	fix.Await(t, func() bool { return gets() == 2 })
	fix.Settle(t)

	fake.Emit(api.ChatEvent{Type: "task", ConversationID: "worker:w1", TaskID: "t1", WorkerID: "w1", State: "running", ExecutionID: "e1", Phase: "working"})
	fix.Await(t, func() bool { return summaryOf(t, st, "worker:w1").Activity.Phase == "working" })
	fix.Settle(t)
	if n := gets(); n != 2 {
		t.Fatalf("%d bee fetches after a phase change, want 2", n)
	}

	fake.Emit(api.ChatEvent{Type: "task", ConversationID: "worker:w1", TaskID: "t1", WorkerID: "w1", State: "completed", ExecutionID: "e1"})
	fix.Await(t, func() bool { return gets() == 3 })
}
