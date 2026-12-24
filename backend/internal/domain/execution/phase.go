package execution

import (
	"context"

	ai "github.com/theopenbee/openbee/internal/ai"
)

const (
	PhaseThinking = "thinking"
	PhaseWorking  = "working"

	stepThinking = "thinking"
)

func (s *Service) Phase(ctx context.Context, executionID string) (string, bool) {
	exec, err := s.executions.GetByID(executionID)
	if err != nil || finished(exec.Status) {
		return "", false
	}
	transcript, stepsError := s.transcript(ctx, exec)
	if stepsError != "" {
		return "", false
	}
	return phaseOf(transcript.Steps), true
}

func phaseOf(steps []ai.TranscriptStep) string {
	if len(steps) == 0 || steps[len(steps)-1].Type == stepThinking {
		return PhaseThinking
	}
	return PhaseWorking
}
