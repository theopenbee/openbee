package store

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/model"
)

const staleAfter = 30 * time.Second

func (s *Store) initData() {
	s.Workers = NewResource(s, func(ctx context.Context, c *api.Client) ([]api.Worker, error) {
		return c.Workers(ctx)
	})
	s.Conversations = NewResource(s, func(ctx context.Context, c *api.Client) ([]api.ConversationSummary, error) {
		return c.Conversations(ctx)
	})
	s.Conversations.settled = s.syncUnread
	s.SystemConfigs = NewResource(s, func(ctx context.Context, c *api.Client) (map[string]string, error) {
		return c.SystemConfigs(ctx)
	})
	s.ServerVersion = NewResource(s, serverVersion)
	s.details = map[string]*Resource[api.Worker]{}
	s.routines = map[string]*Resource[[]api.WorkerTask]{}
	s.envs = map[envScope]*Resource[[]api.EnvConfig]{}
	s.models = map[modelsKey]*Resource[[]api.EngineModel]{}
	s.initPlugins()
}

func serverVersion(ctx context.Context, c *api.Client) (api.ServerVersion, error) {
	v, err := c.Version(ctx)
	if errors.Is(err, api.ErrNotOpenBee) || api.IsStatus(err, http.StatusNotFound) {
		return api.ServerVersion{}, nil
	}
	return v, err
}

func (s *Store) AppVersion() string {
	return s.o.Version
}

func (s *Store) Updater() Updater {
	return s.o.Updater
}

func (s *Store) Activity(cid string) api.ConversationActivity {
	for _, sum := range s.summaries() {
		if sum.ID == cid {
			return sum.Activity
		}
	}
	return api.ConversationActivity{State: model.ActivityIdle}
}

func (s *Store) WorkerMap() map[string]api.Worker {
	if !s.Workers.Loaded {
		return nil
	}
	m := make(map[string]api.Worker, len(s.Workers.Data))
	for _, w := range s.Workers.Data {
		m[w.ID] = w
	}
	return m
}

func (s *Store) Worker(id string) (api.Worker, bool) {
	i := s.workerIndex(id)
	if i < 0 {
		return api.Worker{}, false
	}
	return s.Workers.Data[i], true
}

func (s *Store) WorkerDetail(id string) *Resource[api.Worker] {
	if r, ok := s.details[id]; ok {
		return r
	}
	r := NewResource(s, func(ctx context.Context, c *api.Client) (api.Worker, error) {
		return c.Worker(ctx, id)
	})
	s.details[id] = r
	return r
}

func (s *Store) WorkerRoutines(id string) *Resource[[]api.WorkerTask] {
	if r, ok := s.routines[id]; ok {
		if r.Stale(staleAfter) {
			r.markStale()
		}
		return r
	}
	r := NewResource(s, func(ctx context.Context, c *api.Client) ([]api.WorkerTask, error) {
		return c.WorkerRoutines(ctx, id)
	})
	s.routines[id] = r
	return r
}

func (s *Store) refreshRoutines(workerID string) {
	r, ok := s.routines[workerID]
	if !ok {
		return
	}
	if workerID == s.openWorker() {
		r.Invalidate()
	} else {
		r.markStale()
	}
}

func (s *Store) EnabledEngines() []api.EngineInfo {
	s.Config.Ensure()
	return model.EnabledEngines(s.Config.Data)
}

func (s *Store) ProfileEngine(w api.Worker) (engine, modelName string) {
	s.SystemConfigs.Ensure()
	return model.ProfileEngine(w, s.SystemConfigs.Data["default_engine"], model.EngineIDs(s.EnabledEngines()), s.DefaultModels())
}

func (s *Store) DefaultModels() map[string]string {
	s.SystemConfigs.Ensure()
	return model.ParseEngineModelsConfig(s.SystemConfigs.Data["engine_models_global"])
}

func (s *Store) workerIndex(id string) int {
	if !s.Workers.Loaded {
		return -1
	}
	return slices.IndexFunc(s.Workers.Data, func(w api.Worker) bool { return w.ID == id })
}

func (s *Store) summaries() []api.ConversationSummary {
	if !s.Conversations.Loaded {
		return nil
	}
	return s.Conversations.Data
}

func (s *Store) invalidateWorkers() {
	s.Workers.Invalidate()
	open := s.openWorker()
	for id, r := range s.details {
		if id == open {
			r.Invalidate()
		} else {
			r.markStale()
		}
	}
}

func (s *Store) openWorker() string {
	id, _ := api.ConversationWorkerID(s.active)
	return id
}

func (s *Store) patchWorkerStatus(id, status string) {
	if i := s.workerIndex(id); i >= 0 && s.Workers.Data[i].Status != status {
		workers := slices.Clone(s.Workers.Data)
		workers[i].Status = status
		s.Workers.patch(workers)
	}
	s.patchDetailStatus(id, status)
}

func (s *Store) patchDetailStatus(id, status string) {
	if r, ok := s.details[id]; ok && r.Loaded && r.Data.Status != status {
		w := r.Data
		w.Status = status
		r.patch(w)
	}
}

func (s *Store) refetchStale() {
	refetchIfStale(s.Workers)
	open := s.openWorker()
	for id, r := range s.details {
		switch {
		case id == open:
			refetchIfStale(r)
		case r.Stale(staleAfter):
			r.markStale()
		}
	}
	for id, r := range s.routines {
		switch {
		case id == open:
			refetchIfStale(r)
		case r.Stale(staleAfter):
			r.markStale()
		}
	}
	refetchIfStale(s.Conversations)
}

func refetchIfStale[T any](r *Resource[T]) {
	if !r.Loading && r.Stale(staleAfter) {
		r.Invalidate()
	}
}
