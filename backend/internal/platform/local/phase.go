package local

import (
	"context"
	"sync"
	"time"
)

type PhaseSource func(ctx context.Context, executionID string) (phase string, ok bool)

type PhaseTracker struct {
	pub    *EventPublisher
	source PhaseSource
	every  time.Duration
	mu     sync.Mutex
	runs   map[string]phaseRun
	closed bool
}

type phaseRun struct {
	executionID string
	stop        context.CancelFunc
}

func NewPhaseTracker(pub *EventPublisher, source PhaseSource, every time.Duration) *PhaseTracker {
	return &PhaseTracker{pub: pub, source: source, every: every, runs: make(map[string]phaseRun)}
}

func (t *PhaseTracker) Track(sessionKey, taskID, state, executionID string) {
	if t == nil {
		return
	}
	if _, _, ok := ParseSessionKey(sessionKey); !ok {
		return
	}
	key := sessionKey + "\x00" + taskID
	t.mu.Lock()
	defer t.mu.Unlock()
	run, tracked := t.runs[key]
	if state == taskStateRunning && executionID == "" && tracked {
		return
	}
	if tracked && (state != taskStateRunning || run.executionID != executionID) {
		run.stop()
		delete(t.runs, key)
		tracked = false
	}
	if tracked || t.closed || state != taskStateRunning || executionID == "" {
		return
	}
	ctx, stop := context.WithCancel(context.Background())
	t.runs[key] = phaseRun{executionID: executionID, stop: stop}
	go t.watch(ctx, sessionKey, taskID, executionID)
}

func (t *PhaseTracker) watch(ctx context.Context, sessionKey, taskID, executionID string) {
	tick := time.NewTicker(t.every)
	defer tick.Stop()
	for {
		phase, ok := t.source(ctx, executionID)
		if ctx.Err() != nil || !ok {
			return
		}
		t.pub.TaskPhase(sessionKey, taskID, phase)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (t *PhaseTracker) Close() {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.closed = true
	for key, run := range t.runs {
		run.stop()
		delete(t.runs, key)
	}
}
