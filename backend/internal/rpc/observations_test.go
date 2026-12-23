package rpc_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/theopenbee/openbee/internal/infra/store"
	"github.com/theopenbee/openbee/internal/infra/utils"
	"github.com/theopenbee/openbee/internal/rpc"
)

func seedObservations(t *testing.T, s *store.ObservationStore) {
	t.Helper()
	for _, o := range []store.NewObservation{
		{Platform: "telegram", ChatID: "-100", ChatName: "Team", SenderID: "1", SenderName: "Alice", Content: "ship friday", ObservedAt: 1000},
		{Platform: "telegram", ChatID: "-100", SenderID: "2", SenderName: "Bob", Content: "agreed", ObservedAt: 2000},
		{Platform: "discord", ChatID: "9", SenderID: "3", Content: "hello", ObservedAt: 3000},
	} {
		_, err := s.Insert(context.Background(), o)
		require.NoError(t, err)
	}
}

func TestCallTool_ListObservations(t *testing.T) {
	s, db, _, _ := newTestServer(t, nil)
	seedObservations(t, store.NewObservationStore(db))
	ctx := context.Background()

	m := decodeResult(t, mustCall(t, s, ctx, utils.ListObservations, map[string]any{}))
	assert.Equal(t, float64(3), m["total"])
	items := m["items"].([]any)
	require.Len(t, items, 3)
	first := items[0].(map[string]any)
	assert.Equal(t, "ship friday", first["content"])
	assert.Equal(t, "Alice", first["sender_name"])
	assert.Equal(t, "Team", first["chat_name"])

	m = decodeResult(t, mustCall(t, s, ctx, utils.ListObservations, map[string]any{
		"platform": "telegram", "chat_id": "-100", "observed_at_from": 1500,
	}))
	assert.Equal(t, float64(1), m["total"])
	assert.Equal(t, "agreed", m["items"].([]any)[0].(map[string]any)["content"])

	m = decodeResult(t, mustCall(t, s, ctx, utils.ListObservations, map[string]any{"page_size": 500}))
	assert.Equal(t, float64(200), m["page_size"])
}

func TestCallTool_ListObservedChats(t *testing.T) {
	s, db, _, _ := newTestServer(t, nil)
	seedObservations(t, store.NewObservationStore(db))

	got := mustCall(t, s, context.Background(), utils.ListObservedChats, map[string]any{"platform": "telegram"})
	assert.Equal(t, []store.ObservedChat{{Platform: "telegram", ChatID: "-100", ChatName: "Team", Count: 2, LastObservedAt: 2000}}, got)
}

func TestCallTool_ObservationsNeedScopeForWorkers(t *testing.T) {
	s := setupServerWithMessaging(t)
	w := mustCreateWorker(t, s, map[string]any{"name": "Watcher"})
	for _, tool := range []string{utils.ListObservations, utils.ListObservedChats} {
		_, err := s.CallTool(workerCtx(w.ID, []string{"read:messages"}), tool, mustMarshal(t, map[string]any{}))
		require.Error(t, err, tool)
		assert.Contains(t, err.Error(), "scope read:observations required", tool)

		_, err = s.CallTool(workerCtx(w.ID, []string{"read:observations"}), tool, mustMarshal(t, map[string]any{}))
		assert.NoError(t, err, tool)
	}
}

func mustCall(t *testing.T, s *rpc.Server, ctx context.Context, tool string, args map[string]any) any {
	t.Helper()
	result, err := s.CallTool(ctx, tool, mustMarshal(t, args))
	require.NoError(t, err)
	return result
}
