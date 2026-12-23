package store

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestObservationStoreInsertDeduplicatesByPlatformMessageID(t *testing.T) {
	s := NewObservationStore(newTestDB(t))
	ctx := context.Background()
	o := NewObservation{Platform: "telegram", ChatID: "-100", SenderID: "7", PlatformMessageID: "telegram:1", Content: "hi", ObservedAt: 10}

	inserted, err := s.Insert(ctx, o)
	require.NoError(t, err)
	assert.True(t, inserted)

	inserted, err = s.Insert(ctx, o)
	require.NoError(t, err)
	assert.False(t, inserted)

	o.PlatformMessageID = ""
	inserted, err = s.Insert(ctx, o)
	require.NoError(t, err)
	assert.True(t, inserted)
	inserted, err = s.Insert(ctx, o)
	require.NoError(t, err)
	assert.True(t, inserted)

	_, total, err := s.ListFiltered(ctx, ObservationFilter{}, 50, 0)
	require.NoError(t, err)
	assert.Equal(t, 3, total)
}

func TestObservationStoreListFilteredOldestFirst(t *testing.T) {
	s := NewObservationStore(newTestDB(t))
	ctx := context.Background()
	for _, o := range []NewObservation{
		{Platform: "telegram", ChatID: "a", SenderID: "1", SenderName: "Alice", Content: "third", ObservedAt: 300, Context: json.RawMessage(`{"chat_type":"group"}`)},
		{Platform: "telegram", ChatID: "a", SenderID: "2", Content: "first", ObservedAt: 100},
		{Platform: "discord", ChatID: "a", SenderID: "3", Content: "other platform", ObservedAt: 200},
		{Platform: "telegram", ChatID: "b", SenderID: "4", Content: "other chat", ObservedAt: 200},
	} {
		_, err := s.Insert(ctx, o)
		require.NoError(t, err)
	}

	items, total, err := s.ListFiltered(ctx, ObservationFilter{Platform: "telegram", ChatID: "a"}, 50, 0)
	require.NoError(t, err)
	assert.Equal(t, 2, total)
	require.Len(t, items, 2)
	assert.Equal(t, "first", items[0].Content)
	assert.Equal(t, "third", items[1].Content)
	assert.Equal(t, "Alice", items[1].SenderName)
	assert.JSONEq(t, `{"chat_type":"group"}`, string(items[1].Context))
	assert.Nil(t, items[0].Context)

	items, total, err = s.ListFiltered(ctx, ObservationFilter{ObservedAtFrom: 200, ObservedAtTo: 250}, 50, 0)
	require.NoError(t, err)
	assert.Equal(t, 2, total)
	assert.Len(t, items, 2)

	items, total, err = s.ListFiltered(ctx, ObservationFilter{}, 1, 1)
	require.NoError(t, err)
	assert.Equal(t, 4, total)
	require.Len(t, items, 1)
	assert.Equal(t, int64(200), items[0].ObservedAt)
}

func TestObservationStoreListFilteredEmptyIsNotNil(t *testing.T) {
	s := NewObservationStore(newTestDB(t))
	items, total, err := s.ListFiltered(context.Background(), ObservationFilter{}, 50, 0)
	require.NoError(t, err)
	assert.Equal(t, 0, total)
	assert.NotNil(t, items)
}

func TestObservationStoreListChats(t *testing.T) {
	s := NewObservationStore(newTestDB(t))
	ctx := context.Background()
	for _, o := range []NewObservation{
		{Platform: "telegram", ChatID: "a", ChatName: "Old name", SenderID: "1", Content: "x", ObservedAt: 100},
		{Platform: "telegram", ChatID: "a", ChatName: "Team", SenderID: "1", Content: "x", ObservedAt: 200},
		{Platform: "telegram", ChatID: "a", SenderID: "1", Content: "x", ObservedAt: 300},
		{Platform: "discord", ChatID: "b", SenderID: "2", Content: "x", ObservedAt: 400},
	} {
		_, err := s.Insert(ctx, o)
		require.NoError(t, err)
	}

	chats, err := s.ListChats(ctx, ObservationFilter{})
	require.NoError(t, err)
	assert.Equal(t, []ObservedChat{
		{Platform: "discord", ChatID: "b", Count: 1, LastObservedAt: 400},
		{Platform: "telegram", ChatID: "a", ChatName: "Team", Count: 3, LastObservedAt: 300},
	}, chats)

	chats, err = s.ListChats(ctx, ObservationFilter{ObservedAtFrom: 250, Platform: "telegram"})
	require.NoError(t, err)
	assert.Equal(t, []ObservedChat{{Platform: "telegram", ChatID: "a", ChatName: "Team", Count: 1, LastObservedAt: 300}}, chats)
}

func TestObservationStoreDeleteBefore(t *testing.T) {
	s := NewObservationStore(newTestDB(t))
	ctx := context.Background()
	for _, at := range []int64{100, 200, 300} {
		_, err := s.Insert(ctx, NewObservation{Platform: "p", ChatID: "c", SenderID: "s", Content: "x", ObservedAt: at})
		require.NoError(t, err)
	}
	n, err := s.DeleteBefore(ctx, 250)
	require.NoError(t, err)
	assert.Equal(t, int64(2), n)
	items, _, err := s.ListFiltered(ctx, ObservationFilter{}, 50, 0)
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, int64(300), items[0].ObservedAt)
}
