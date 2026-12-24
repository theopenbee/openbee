package execution

import (
	"context"
	"fmt"

	"github.com/theopenbee/openbee/internal/infra/model"
	"github.com/theopenbee/openbee/internal/infra/store"
	"github.com/theopenbee/openbee/internal/platform/local"
)

const (
	DefaultTaskLimit = 50
	MaxTaskLimit     = 200
)

type TaskQuery struct {
	WorkerID string
	Types    string
	Statuses string
	Limit    int
}

type WorkerTask struct {
	ID          string   `json:"id"`
	Instruction string   `json:"instruction"`
	Type        string   `json:"type"`
	Status      string   `json:"status"`
	Platform    string   `json:"platform"`
	CronExpr    string   `json:"cron_expr,omitempty"`
	ScheduledAt *int64   `json:"scheduled_at,omitempty"`
	NextRunAt   *int64   `json:"next_run_at,omitempty"`
	CreatedAt   int64    `json:"created_at"`
	LastRun     *Summary `json:"last_run,omitempty"`
}

func (s *Service) WorkerTasks(ctx context.Context, userID string, q TaskQuery) ([]WorkerTask, error) {
	limit := q.Limit
	if limit <= 0 {
		limit = DefaultTaskLimit
	}
	tasks, err := s.tasks.List(ctx, store.TaskFilter{WorkerID: q.WorkerID, Type: q.Types, Status: q.Statuses, Limit: min(limit, MaxTaskLimit)})
	if err != nil {
		return nil, err
	}
	visible := make([]model.Task, 0, len(tasks))
	ids := make([]string, 0, len(tasks))
	for _, t := range tasks {
		if owner, _, ok := local.ParseSessionKey(t.SessionKey); ok && owner != userID {
			continue
		}
		visible = append(visible, t)
		ids = append(ids, t.ID)
	}
	runs := map[string][]model.WorkerExecution{}
	if len(ids) > 0 {
		if runs, err = s.executions.ListByTaskIDs(ctx, ids, 1); err != nil {
			return nil, fmt.Errorf("list task runs: %w", err)
		}
	}
	out := make([]WorkerTask, 0, len(visible))
	for _, t := range visible {
		item := WorkerTask{
			ID: t.ID, Instruction: t.Instruction, Type: t.Type, Status: t.Status, Platform: t.Platform,
			CronExpr: t.CronExpr, ScheduledAt: t.ScheduledAt, NextRunAt: t.NextRunAt, CreatedAt: t.CreatedAt,
		}
		if list := runs[t.ID]; len(list) > 0 {
			last := summarize(list[0])
			item.LastRun = &last
		}
		out = append(out, item)
	}
	return out, nil
}
