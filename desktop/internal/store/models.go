package store

import (
	"context"
	"slices"

	"github.com/theopenbee/openbee/desktop/internal/api"
)

type modelsKey struct{ engine, workerID, beeID string }

func (s *Store) EngineModels(engine, workerID string) *Resource[api.EngineCatalog] {
	return s.engineModels(modelsKey{engine: engine, workerID: workerID}, func(ctx context.Context, c *api.Client) (api.EngineCatalog, error) {
		return c.EngineModels(ctx, engine, workerID)
	})
}

func (s *Store) BeeEngineModels(engine, beeID string) *Resource[api.EngineCatalog] {
	return s.engineModels(modelsKey{engine: engine, beeID: beeID}, func(ctx context.Context, c *api.Client) (api.EngineCatalog, error) {
		return c.BeeEngineModels(ctx, engine, beeID)
	})
}

func (s *Store) engineModels(key modelsKey, fetch func(context.Context, *api.Client) (api.EngineCatalog, error)) *Resource[api.EngineCatalog] {
	if r, ok := s.models[key]; ok {
		return r
	}
	r := NewResource(s, func(ctx context.Context, c *api.Client) (api.EngineCatalog, error) {
		catalog, err := fetch(ctx, c)
		return uniqueCatalog(catalog), err
	})
	s.models[key] = r
	return r
}

func uniqueCatalog(c api.EngineCatalog) api.EngineCatalog {
	seen := make(map[string]bool, len(c.Models))
	c.Models = slices.DeleteFunc(c.Models, func(m api.EngineModel) bool {
		if seen[m.ID] {
			return true
		}
		seen[m.ID] = true
		return false
	})
	for i := range c.Models {
		c.Models[i].Efforts = uniqueLevels(c.Models[i].Efforts)
	}
	c.Efforts = uniqueLevels(c.Efforts)
	return c
}

func uniqueLevels(levels []string) []string {
	seen := make(map[string]bool, len(levels))
	return slices.DeleteFunc(levels, func(level string) bool {
		if level == "" || seen[level] {
			return true
		}
		seen[level] = true
		return false
	})
}

func (s *Store) staleModels() {
	for _, r := range s.models {
		r.markStale()
	}
}

func (s *Store) forgetModels(workerID string) {
	for key := range s.models {
		if key.workerID == workerID {
			delete(s.models, key)
		}
	}
}
