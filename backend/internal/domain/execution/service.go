package execution

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"os"
	"slices"
	"sync"

	"go.uber.org/zap"

	ai "github.com/theopenbee/openbee/internal/ai"
	"github.com/theopenbee/openbee/internal/infra/logger"
	"github.com/theopenbee/openbee/internal/infra/model"
	"github.com/theopenbee/openbee/internal/infra/store"
	"github.com/theopenbee/openbee/internal/platform/local"
)

const (
	maxRuns         = 20
	maxCacheEntries = 16

	StepsErrorUnsupported = "transcript_unsupported"
	StepsErrorUnavailable = "engine_unavailable"
	StepsErrorFailed      = "transcript_failed"
	StepsErrorLogMissing  = "log_missing"
)

var ErrNotFound = errors.New("execution not found")

var log = logger.With(zap.String("component", "execution"))

type executionStore interface {
	GetByID(id string) (model.WorkerExecution, error)
	ListByTaskIDs(ctx context.Context, taskIDs []string, limitPerTask int) (map[string][]model.WorkerExecution, error)
}

type taskStore interface {
	GetByID(ctx context.Context, id string) (model.Task, error)
	List(ctx context.Context, f store.TaskFilter) ([]model.Task, error)
}

type Summary struct {
	ID          string `json:"id"`
	Status      string `json:"status"`
	StartedAt   int64  `json:"started_at"`
	CompletedAt *int64 `json:"completed_at"`
}

type Detail struct {
	ID          string              `json:"id"`
	TaskID      string              `json:"task_id"`
	WorkerID    string              `json:"worker_id"`
	Engine      string              `json:"engine"`
	Status      string              `json:"status"`
	Instruction string              `json:"instruction"`
	StartedAt   int64               `json:"started_at"`
	CompletedAt *int64              `json:"completed_at"`
	Error       string              `json:"error"`
	Steps       []ai.TranscriptStep `json:"steps"`
	StepsError  string              `json:"steps_error"`
	Usage       *Usage              `json:"usage,omitempty"`
	Runs        []Summary           `json:"runs,omitempty"`
}

type Usage struct {
	InputTokens         int64 `json:"input_tokens"`
	OutputTokens        int64 `json:"output_tokens"`
	CacheReadTokens     int64 `json:"cache_read_tokens"`
	CacheCreationTokens int64 `json:"cache_creation_tokens"`
	TotalTokens         int64 `json:"total_tokens"`
}

type Service struct {
	executions executionStore
	tasks      taskStore
	engines    ai.EngineSource
	cache      *stepsCache
}

func New(executions executionStore, tasks taskStore, engines ai.EngineSource) *Service {
	return &Service{executions: executions, tasks: tasks, engines: engines, cache: newStepsCache(maxCacheEntries)}
}

func (s *Service) Detail(ctx context.Context, userID, id string) (Detail, error) {
	exec, err := s.executions.GetByID(id)
	if errors.Is(err, sql.ErrNoRows) {
		return Detail{}, ErrNotFound
	}
	if err != nil {
		return Detail{}, err
	}
	if exec.WorkerID == nil {
		return s.beeDetail(ctx, userID, exec)
	}
	if exec.TaskID == "" {
		return Detail{}, ErrNotFound
	}
	task, err := s.tasks.GetByID(ctx, exec.TaskID)
	if errors.Is(err, sql.ErrNoRows) {
		return Detail{}, ErrNotFound
	}
	if err != nil {
		return Detail{}, err
	}
	if owner, _, ok := local.ParseSessionKey(task.SessionKey); ok && owner != userID {
		return Detail{}, ErrNotFound
	}

	detail := s.detail(ctx, exec, task.Instruction)
	detail.TaskID = exec.TaskID
	detail.WorkerID = *exec.WorkerID

	runs, err := s.executions.ListByTaskIDs(ctx, []string{exec.TaskID}, maxRuns)
	if err != nil {
		return Detail{}, err
	}
	if list := runs[exec.TaskID]; len(list) > 1 {
		detail.Runs = make([]Summary, 0, len(list))
		for _, run := range list {
			detail.Runs = append(detail.Runs, summarize(run))
		}
	}
	return detail, nil
}

func (s *Service) beeDetail(ctx context.Context, userID string, exec model.WorkerExecution) (Detail, error) {
	if owner, _, ok := local.ParseSessionKey(exec.SessionKey); !ok || owner != userID {
		return Detail{}, ErrNotFound
	}
	return s.detail(ctx, exec, exec.Instruction), nil
}

func (s *Service) detail(ctx context.Context, exec model.WorkerExecution, instruction string) Detail {
	detail := Detail{
		ID:          exec.ID,
		Engine:      exec.Engine,
		Status:      reportedStatus(exec.Status),
		Instruction: instruction,
		CompletedAt: exec.CompletedAt,
	}
	if exec.StartedAt != nil {
		detail.StartedAt = *exec.StartedAt
	}
	if exec.Status == model.ExecStatusFailed {
		detail.Error = exec.Result
	}
	transcript, stepsError := s.transcript(ctx, exec)
	detail.Steps, detail.StepsError, detail.Usage = transcript.Steps, stepsError, sumUsage(transcript.Usage)
	return detail
}

func sumUsage(list []ai.TokenUsage) *Usage {
	var u Usage
	for _, entry := range list {
		u.InputTokens += entry.InputTokens
		u.OutputTokens += entry.OutputTokens
		u.CacheReadTokens += entry.CacheReadTokens
		u.CacheCreationTokens += entry.CacheCreationTokens
	}
	u.TotalTokens = u.InputTokens + u.OutputTokens + u.CacheReadTokens + u.CacheCreationTokens
	if u.TotalTokens <= 0 {
		return nil
	}
	return &u
}

func reportedStatus(status model.ExecutionStatus) string {
	if status == model.ExecStatusPending {
		return string(model.ExecStatusRunning)
	}
	return string(status)
}

func summarize(exec model.WorkerExecution) Summary {
	summary := Summary{ID: exec.ID, Status: reportedStatus(exec.Status), CompletedAt: exec.CompletedAt}
	if exec.StartedAt != nil {
		summary.StartedAt = *exec.StartedAt
	}
	return summary
}

func (s *Service) transcript(ctx context.Context, exec model.WorkerExecution) (ai.Transcript, string) {
	empty := ai.Transcript{Steps: []ai.TranscriptStep{}}
	if exec.LogPath == "" {
		return empty, ""
	}
	info, err := os.Stat(exec.LogPath)
	if errors.Is(err, fs.ErrNotExist) {
		if finished(exec.Status) {
			return empty, StepsErrorLogMissing
		}
		return empty, ""
	}
	if err != nil {
		log.Error("stat execution log", zap.String("executionID", exec.ID), zap.Error(err))
		return empty, StepsErrorFailed
	}
	adapter, ok := s.engines.Engine(exec.Engine)
	if !ok {
		return empty, StepsErrorUnavailable
	}
	reader, ok := adapter.(ai.TranscriptReader)
	if !ok {
		return empty, StepsErrorUnsupported
	}

	key := cacheKey{path: exec.LogPath, size: info.Size(), modTime: info.ModTime().UnixNano()}
	if transcript, ok := s.cache.get(key); ok {
		return transcript, ""
	}
	transcript, err := reader.Transcript(ctx, exec.LogPath)
	switch {
	case errors.Is(err, ai.ErrTranscriptUnsupported):
		return empty, StepsErrorUnsupported
	case err != nil:
		if ctx.Err() == nil {
			log.Error("read execution transcript", zap.String("executionID", exec.ID), zap.String("engine", exec.Engine), zap.Error(err))
		}
		return empty, StepsErrorFailed
	}
	if transcript.Steps == nil {
		transcript.Steps = empty.Steps
	}
	s.cache.put(key, transcript)
	return cloneTranscript(transcript), ""
}

func finished(status model.ExecutionStatus) bool {
	return status == model.ExecStatusCompleted || status == model.ExecStatusFailed
}

func cloneTranscript(t ai.Transcript) ai.Transcript {
	return ai.Transcript{Steps: slices.Clone(t.Steps), Usage: slices.Clone(t.Usage)}
}

type cacheKey struct {
	path    string
	size    int64
	modTime int64
}

type stepsCache struct {
	mu      sync.Mutex
	limit   int
	order   []cacheKey
	entries map[cacheKey]ai.Transcript
}

func newStepsCache(limit int) *stepsCache {
	return &stepsCache{limit: limit, entries: make(map[cacheKey]ai.Transcript, limit)}
}

func (c *stepsCache) get(key cacheKey) (ai.Transcript, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	transcript, ok := c.entries[key]
	if !ok {
		return ai.Transcript{}, false
	}
	return cloneTranscript(transcript), true
}

func (c *stepsCache) put(key cacheKey, transcript ai.Transcript) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, k := range c.order {
		if k.path == key.path {
			delete(c.entries, k)
		}
	}
	c.order = slices.DeleteFunc(c.order, func(k cacheKey) bool { return k.path == key.path })
	for len(c.order) >= c.limit {
		delete(c.entries, c.order[0])
		c.order = c.order[1:]
	}
	c.entries[key] = cloneTranscript(transcript)
	c.order = append(c.order, key)
}
