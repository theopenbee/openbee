package execution

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ai "github.com/theopenbee/openbee/internal/ai"
	"github.com/theopenbee/openbee/internal/infra/model"
)

func TestPhaseFollowsTheLatestStep(t *testing.T) {
	f := newFixture(t)
	var steps []ai.TranscriptStep
	f.engine.TranscriptFunc = func(context.Context, string) ([]ai.TranscriptStep, error) { return steps, nil }
	f.addExecution(model.WorkerExecution{ID: "live", TaskID: "t1", Engine: "claude", Status: model.ExecStatusRunning, LogPath: f.logPath})

	for _, tc := range []struct {
		name  string
		steps []ai.TranscriptStep
		want  string
	}{
		{"nothing yet", nil, PhaseThinking},
		{"reasoning", []ai.TranscriptStep{{Type: "thinking", Text: "plan"}}, PhaseThinking},
		{"calling a tool", []ai.TranscriptStep{{Type: "thinking"}, {Type: "tool", Kind: "command", Status: "running"}}, PhaseWorking},
		{"writing", []ai.TranscriptStep{{Type: "tool", Status: "done"}, {Type: "text", Text: "done"}}, PhaseWorking},
	} {
		t.Run(tc.name, func(t *testing.T) {
			steps = tc.steps
			require.NoError(t, os.WriteFile(f.logPath, []byte(tc.name+"\n"), 0o644))
			got, ok := f.service.Phase(context.Background(), "live")
			assert.True(t, ok)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestPhaseGivesUpWhenItCannotTell(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	_, ok := f.service.Phase(ctx, "missing")
	assert.False(t, ok, "unknown execution")

	_, ok = f.service.Phase(ctx, "e1")
	assert.False(t, ok, "finished execution")

	f.addExecution(model.WorkerExecution{ID: "other-engine", TaskID: "t1", Engine: "gone", Status: model.ExecStatusRunning, LogPath: f.logPath})
	_, ok = f.service.Phase(ctx, "other-engine")
	assert.False(t, ok, "engine not installed")

	f.addExecution(model.WorkerExecution{ID: "no-log", TaskID: "t1", Engine: "claude", Status: model.ExecStatusRunning,
		LogPath: filepath.Join(t.TempDir(), "not-yet.log")})
	got, ok := f.service.Phase(ctx, "no-log")
	assert.True(t, ok, "a run that has not written its log yet")
	assert.Equal(t, PhaseThinking, got)
}
