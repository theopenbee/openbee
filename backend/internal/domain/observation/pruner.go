package observation

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/theopenbee/openbee/internal/infra/logger"
)

const (
	Retention     = 30 * 24 * time.Hour
	pruneInterval = time.Hour
)

var log = logger.With(zap.String("component", "observation"))

type deleter interface {
	DeleteBefore(ctx context.Context, before int64) (int64, error)
}

type Pruner struct {
	store     deleter
	retention time.Duration
	interval  time.Duration
	now       func() time.Time
}

func NewPruner(store deleter) *Pruner {
	return &Pruner{store: store, retention: Retention, interval: pruneInterval, now: time.Now}
}

func (p *Pruner) Run(ctx context.Context) {
	p.prune(ctx)
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			p.prune(ctx)
		case <-ctx.Done():
			return
		}
	}
}

func (p *Pruner) prune(ctx context.Context) {
	before := p.now().Add(-p.retention).UnixMilli()
	n, err := p.store.DeleteBefore(ctx, before)
	if err != nil {
		if ctx.Err() == nil {
			log.Error("prune observations failed", zap.Error(err))
		}
		return
	}
	if n > 0 {
		log.Info("pruned old observations", zap.Int64("count", n))
	}
}
