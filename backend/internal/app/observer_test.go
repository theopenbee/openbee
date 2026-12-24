package app

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/theopenbee/openbee/internal/domain/task"
	"github.com/theopenbee/openbee/internal/infra/model"
	"github.com/theopenbee/openbee/internal/platform/local"
)

func TestBeeRunStateReachesBeeConversation(t *testing.T) {
	hub := local.NewSSEHub()
	pub := local.NewEventPublisher(hub)
	observer := localTaskObserver{pub: pub}
	key := local.SessionKey("u1")
	ch, unsub := hub.Subscribe("u1")
	defer unsub()

	observer.BeeRunStateChanged(key, "bee-exec-1", model.ExecStatusRunning)

	assert.Equal(t, local.Activity{State: "running", ExecutionID: "bee-exec-1"}, pub.Activity(key))
	select {
	case data := <-ch:
		var ev local.Event
		require.NoError(t, json.Unmarshal([]byte(data), &ev))
		assert.Equal(t, local.Event{
			Type:           "task",
			Seq:            ev.Seq,
			ConversationID: local.BeeConversationID,
			TaskID:         "bee-exec-1",
			State:          "running",
			ExecutionID:    "bee-exec-1",
		}, ev)
	case <-time.After(time.Second):
		require.FailNow(t, "no task event")
	}

	observer.BeeRunStateChanged(key, "bee-exec-1", model.ExecStatusCompleted)
	assert.Equal(t, local.Activity{State: "idle"}, pub.Activity(key))
}

func TestWorkerRunReportsItsPhase(t *testing.T) {
	hub := local.NewSSEHub()
	pub := local.NewEventPublisher(hub)
	phases := local.NewPhaseTracker(pub, func(_ context.Context, executionID string) (string, bool) {
		return "working", executionID == "exec-1"
	}, 5*time.Millisecond)
	defer phases.Close()
	observer := localTaskObserver{pub: pub, phases: phases}
	key := local.WorkerSessionKey("u1", "w1")
	run := task.DispatchTask{TaskID: "t1", WorkerID: "w1", SessionKey: key}

	observer.TaskStateChanged(run, "running", 0, "exec-1")

	require.Eventually(t, func() bool { return pub.Activity(key).Phase == "working" }, time.Second, time.Millisecond)
	observer.TaskStateChanged(run, "completed", 0, "")
	assert.Equal(t, local.Activity{State: "idle"}, pub.Activity(key))
}
