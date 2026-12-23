package observation

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeDeleter struct {
	mu    sync.Mutex
	calls []int64
}

func (f *fakeDeleter) DeleteBefore(_ context.Context, before int64) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, before)
	return 1, nil
}

func (f *fakeDeleter) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

func TestPrunerDeletesOlderThanRetentionOnStartAndEachTick(t *testing.T) {
	d := &fakeDeleter{}
	now := time.UnixMilli(100 * 24 * 3600 * 1000)
	p := NewPruner(d)
	p.interval = 10 * time.Millisecond
	p.now = func() time.Time { return now }

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		p.Run(ctx)
		close(done)
	}()
	require.Eventually(t, func() bool { return d.count() >= 2 }, 5*time.Second, 5*time.Millisecond)
	cancel()
	<-done

	assert.Equal(t, now.Add(-30*24*time.Hour).UnixMilli(), d.calls[0])
}
