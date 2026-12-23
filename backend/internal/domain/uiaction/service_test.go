package uiaction

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/theopenbee/openbee/internal/infra/model"
	"github.com/theopenbee/openbee/internal/infra/store"
	"github.com/theopenbee/openbee/internal/uiblock"
)

type memMessages struct {
	msg store.OutboundMessage
}

func (m *memMessages) UpdateUIState(_ context.Context, sessionKey, id string, update func(store.OutboundMessage) (map[string]uiblock.State, error)) (store.OutboundMessage, error) {
	if id != m.msg.ID || sessionKey != m.msg.SessionKey {
		return store.OutboundMessage{}, sql.ErrNoRows
	}
	state, err := update(m.msg)
	if err != nil {
		return m.msg, err
	}
	m.msg.UIState = state
	return m.msg, nil
}

type memWorkers map[string]model.Worker

func (w memWorkers) GetByID(id string) (model.Worker, error) {
	if v, ok := w[id]; ok {
		return v, nil
	}
	return model.Worker{}, errors.New("not found")
}

func message(t *testing.T, sourceType, sourceID string) *memMessages {
	t.Helper()
	content, err := uiblock.Normalize("```openbee-ui\n" + `{"type":"checklist","items":["A","B"]}` + "\n```\n```openbee-ui\n" +
		`{"type":"form","title":"Trip","fields":[{"name":"city","label":"City"}]}` + "\n```")
	require.NoError(t, err)
	return &memMessages{msg: store.OutboundMessage{ID: "m1", SessionKey: "lark:c:u", Content: content, SourceType: sourceType, SourceID: sourceID}}
}

func TestCheckItemStoresState(t *testing.T) {
	msgs := message(t, store.SourceTypeBee, "")
	svc := New(msgs, nil)
	res, err := svc.CheckItem(context.Background(), "lark:c:u", "m1", "b1", 1, true)
	require.NoError(t, err)
	assert.Equal(t, map[string]uiblock.State{"b1": {Checked: []bool{false, true}}}, res.State)
	assert.Equal(t, msgs.msg.Content, res.Content)
	assert.Empty(t, res.Reply)

	_, err = svc.CheckItem(context.Background(), "lark:c:other", "m1", "b1", 1, true)
	assert.ErrorIs(t, err, sql.ErrNoRows)
}

func TestSubmitFormRepliesToTheWorker(t *testing.T) {
	workers := memWorkers{"w1": {ID: "w1", Name: "Ada"}, "w2": {ID: "w2", Name: "Two words"}}
	for name, tc := range map[string]struct {
		sourceType, sourceID, want string
	}{
		"bee":         {store.SourceTypeBee, "", "Trip\n- City: Oslo"},
		"worker":      {store.SourceTypeWorker, "w1", "@Ada Trip\n- City: Oslo"},
		"spaced name": {store.SourceTypeWorker, "w2", "Trip\n- City: Oslo"},
		"missing":     {store.SourceTypeWorker, "w9", "Trip\n- City: Oslo"},
	} {
		t.Run(name, func(t *testing.T) {
			svc := New(message(t, tc.sourceType, tc.sourceID), workers)
			res, err := svc.SubmitForm(context.Background(), "lark:c:u", "m1", "b2", map[string]string{"city": "Oslo"})
			require.NoError(t, err)
			assert.Equal(t, tc.want, res.Reply)
			assert.Equal(t, map[string]string{"city": "Oslo"}, res.State["b2"].Values)

			_, err = svc.SubmitForm(context.Background(), "lark:c:u", "m1", "b2", map[string]string{"city": "Rome"})
			assert.ErrorIs(t, err, uiblock.ErrFormSubmitted)
		})
	}
}
