package store

import (
	"context"

	"github.com/theopenbee/openbee/desktop/internal/api"
)

func (s *Store) initStorage() {
	s.StorageUsage = NewResource(s, func(ctx context.Context, c *api.Client) (api.StorageUsage, error) {
		return c.StorageUsage(ctx)
	})
	s.StorageCleanup = NewResource(s, func(ctx context.Context, c *api.Client) (api.StorageCleanup, error) {
		return c.StorageCleanup(ctx)
	})
}

func (s *Store) SaveStorageCleanup(settings api.StorageCleanup, done func(error)) {
	s.touch()
	done = orNop(done)
	s.async(func(ctx context.Context, c *api.Client) func() {
		saved, err := c.SetStorageCleanup(ctx, settings)
		return func() {
			if err == nil {
				s.StorageCleanup.Set(saved)
			}
			done(err)
		}
	}, canceledBy(done))
}

func (s *Store) RunStorageCleanup(retentionDays int, done func(api.StorageCleanupResult, error)) {
	s.touch()
	if done == nil {
		done = func(api.StorageCleanupResult, error) {}
	}
	s.async(func(ctx context.Context, c *api.Client) func() {
		res, err := c.RunStorageCleanup(ctx, retentionDays)
		return func() {
			s.StorageUsage.Invalidate()
			done(res, err)
		}
	}, func() { done(api.StorageCleanupResult{}, context.Canceled) })
}
