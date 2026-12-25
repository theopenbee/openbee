package aitest

import (
	"context"
	"slices"
	"sort"
	"sync"

	ai "github.com/theopenbee/openbee/internal/ai"
)

type Engine struct {
	RunFunc   func(ctx context.Context, workDir, prompt string, opts ai.RunOptions, logPath string) (ai.RunResult, error)
	UsageFunc func(ctx context.Context, sessionIDs []string) (map[string][]ai.TokenUsage, error)

	mu         sync.Mutex
	runs       []ai.RunOptions
	usageCalls [][]string
}

func (e *Engine) Run(ctx context.Context, workDir, prompt string, opts ai.RunOptions, logPath string) (ai.RunResult, error) {
	e.mu.Lock()
	e.runs = append(e.runs, opts)
	e.mu.Unlock()
	if e.RunFunc != nil {
		return e.RunFunc(ctx, workDir, prompt, opts, logPath)
	}
	return ai.RunResult{}, nil
}

func (e *Engine) CollectTokenUsage(ctx context.Context, sessionIDs []string) (map[string][]ai.TokenUsage, error) {
	e.mu.Lock()
	e.usageCalls = append(e.usageCalls, slices.Clone(sessionIDs))
	e.mu.Unlock()
	if e.UsageFunc != nil {
		return e.UsageFunc(ctx, sessionIDs)
	}
	return nil, nil
}

func (e *Engine) Runs() []ai.RunOptions {
	e.mu.Lock()
	defer e.mu.Unlock()
	return slices.Clone(e.runs)
}

func (e *Engine) UsageCalls() [][]string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return slices.Clone(e.usageCalls)
}

type ModelEngine struct {
	Engine
	ModelsFunc func(ctx context.Context, extraEnv []string) (ai.ModelList, error)

	modelsMu   sync.Mutex
	modelCalls [][]string
}

func (e *ModelEngine) Models(ctx context.Context, extraEnv []string) (ai.ModelList, error) {
	e.modelsMu.Lock()
	e.modelCalls = append(e.modelCalls, slices.Clone(extraEnv))
	e.modelsMu.Unlock()
	if e.ModelsFunc != nil {
		return e.ModelsFunc(ctx, extraEnv)
	}
	return ai.ModelList{}, nil
}

func (e *ModelEngine) ModelCalls() [][]string {
	e.modelsMu.Lock()
	defer e.modelsMu.Unlock()
	return slices.Clone(e.modelCalls)
}

type TranscriptEngine struct {
	Engine
	TranscriptFunc func(ctx context.Context, logPath string) ([]ai.TranscriptStep, error)
	Usage          []ai.TokenUsage

	transcriptMu    sync.Mutex
	transcriptCalls []string
}

func (e *TranscriptEngine) Transcript(ctx context.Context, logPath string) (ai.Transcript, error) {
	e.transcriptMu.Lock()
	e.transcriptCalls = append(e.transcriptCalls, logPath)
	usage := slices.Clone(e.Usage)
	e.transcriptMu.Unlock()
	if e.TranscriptFunc == nil {
		return ai.Transcript{Usage: usage}, nil
	}
	steps, err := e.TranscriptFunc(ctx, logPath)
	return ai.Transcript{Steps: steps, Usage: usage}, err
}

func (e *TranscriptEngine) TranscriptCalls() []string {
	e.transcriptMu.Lock()
	defer e.transcriptMu.Unlock()
	return slices.Clone(e.transcriptCalls)
}

type Source struct {
	mu      sync.RWMutex
	engines map[string]entry
}

type entry struct {
	name   map[string]string
	icon   string
	engine ai.EngineAdapter
}

func NewSource(engines map[string]ai.EngineAdapter) *Source {
	s := &Source{engines: make(map[string]entry, len(engines))}
	for id, e := range engines {
		s.Add(id, map[string]string{"en": id}, e)
	}
	return s
}

func (s *Source) Add(id string, name map[string]string, e ai.EngineAdapter) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.engines[id] = entry{name: name, engine: e}
}

func (s *Source) SetIcon(id, icon string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e := s.engines[id]
	e.icon = icon
	s.engines[id] = e
}

func (s *Source) Remove(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.engines, id)
}

func (s *Source) Engine(id string) (ai.EngineAdapter, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.engines[id]
	return e.engine, ok
}

func (s *Source) Engines() []ai.EngineInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]ai.EngineInfo, 0, len(s.engines))
	for id, e := range s.engines {
		out = append(out, ai.EngineInfo{ID: id, Name: e.name, Icon: e.icon})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *Source) IDs() []string {
	return ai.EngineIDs(s)
}

func IDs(ids ...string) func() []string {
	return func() []string { return ids }
}
