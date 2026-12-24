package local_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/theopenbee/openbee/internal/platform/local"
)

func TestTaskPhasePublishesOnlyChanges(t *testing.T) {
	hub := local.NewSSEHub()
	pub := local.NewEventPublisher(hub)
	ch, unsub := hub.Subscribe("u1")
	defer unsub()
	key := "local:u1:worker:w1"

	pub.TaskPhase(key, "t1", "thinking")
	assertNoEvent(t, ch)

	pub.TaskState(key, "t1", "w1", "running", 0, "exec-1")
	recvEvent(t, ch)
	pub.TaskPhase(key, "t1", "thinking")
	assert.Equal(t, local.Event{
		Type: "task", Seq: 2, ConversationID: "worker:w1", TaskID: "t1", WorkerID: "w1",
		State: "running", ExecutionID: "exec-1", Phase: "thinking",
	}, recvEvent(t, ch))
	pub.TaskPhase(key, "t1", "thinking")
	assertNoEvent(t, ch)
	assert.Equal(t, local.Activity{State: "running", ExecutionID: "exec-1", Phase: "thinking"}, pub.Activity(key))

	pub.TaskState(key, "t1", "w1", "running", 0, "")
	assert.Equal(t, "thinking", recvEvent(t, ch).Phase, "a repeated running state keeps the phase")
	pub.TaskPhase(key, "t1", "working")
	assert.Equal(t, "working", recvEvent(t, ch).Phase)

	pub.TaskState(key, "t1", "w1", "running", 0, "exec-2")
	assert.Empty(t, recvEvent(t, ch).Phase, "a new execution starts without a phase")

	pub.TaskState(key, "t1", "w1", "completed", 0, "")
	recvEvent(t, ch)
	pub.TaskPhase(key, "t1", "working")
	assertNoEvent(t, ch)
	assert.Equal(t, local.Activity{State: "idle"}, pub.Activity(key))
}

type phaseScript struct {
	mu    sync.Mutex
	phase string
	ok    bool
	asked map[string]int
}

func (s *phaseScript) set(phase string, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.phase, s.ok = phase, ok
}

func (s *phaseScript) source(_ context.Context, executionID string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.asked[executionID]++
	return s.phase, s.ok
}

func (s *phaseScript) times(executionID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.asked[executionID]
}

func TestPhaseTrackerFollowsARunningExecution(t *testing.T) {
	hub := local.NewSSEHub()
	pub := local.NewEventPublisher(hub)
	ch, unsub := hub.Subscribe("u1")
	defer unsub()
	script := &phaseScript{phase: "thinking", ok: true, asked: map[string]int{}}
	tracker := local.NewPhaseTracker(pub, script.source, 5*time.Millisecond)
	defer tracker.Close()
	key := "local:u1:worker:w1"

	pub.TaskState(key, "t1", "w1", "running", 0, "exec-1")
	recvEvent(t, ch)
	tracker.Track(key, "t1", "running", "exec-1")
	assert.Equal(t, "thinking", recvEvent(t, ch).Phase)

	script.set("working", true)
	assert.Equal(t, "working", recvEvent(t, ch).Phase)

	tracker.Track(key, "t1", "completed", "")
	asked := script.times("exec-1")
	time.Sleep(30 * time.Millisecond)
	assert.LessOrEqual(t, script.times("exec-1"), asked+1, "the tracker stops once the task leaves running")
}

func TestPhaseTrackerStopsWhenThePhaseIsUnknown(t *testing.T) {
	script := &phaseScript{ok: false, asked: map[string]int{}}
	tracker := local.NewPhaseTracker(local.NewEventPublisher(local.NewSSEHub()), script.source, 5*time.Millisecond)
	defer tracker.Close()

	tracker.Track("local:u1:worker:w1", "t1", "running", "exec-1")
	require.Eventually(t, func() bool { return script.times("exec-1") == 1 }, time.Second, time.Millisecond)
	time.Sleep(30 * time.Millisecond)
	assert.Equal(t, 1, script.times("exec-1"))
}

func TestPhaseTrackerIgnoresOtherPlatformsAndRunsWithoutAnExecution(t *testing.T) {
	script := &phaseScript{phase: "thinking", ok: true, asked: map[string]int{}}
	tracker := local.NewPhaseTracker(local.NewEventPublisher(local.NewSSEHub()), script.source, 5*time.Millisecond)
	defer tracker.Close()

	tracker.Track("telegram:42", "t1", "running", "exec-1")
	tracker.Track("local:u1:worker:w1", "t2", "running", "")
	tracker.Track("local:u1:worker:w1", "t3", "queued", "exec-3")
	time.Sleep(30 * time.Millisecond)
	assert.Zero(t, script.times("exec-1"))
	assert.Zero(t, script.times(""))
	assert.Zero(t, script.times("exec-3"))
}
