package pluginchannel

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/theopenbee/openbee/internal/platform"
	"github.com/theopenbee/openbee/internal/uiblock"
)

type fakeActions struct {
	mu      sync.Mutex
	content string
	state   map[string]uiblock.State
	keys    []string
}

func (f *fakeActions) CheckItem(_ context.Context, key, mid, bid string, item int, checked bool) (UIResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.keys = append(f.keys, key)
	if mid != "m1" {
		return UIResult{}, sql.ErrNoRows
	}
	st, err := uiblock.Check(f.content, f.state, bid, item, checked)
	if err != nil {
		return UIResult{}, err
	}
	f.state = st
	return UIResult{Content: f.content, State: st}, nil
}

func (f *fakeActions) SubmitForm(_ context.Context, key, mid, bid string, values map[string]string) (UIResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.keys = append(f.keys, key)
	if mid != "m1" {
		return UIResult{}, sql.ErrNoRows
	}
	st, b, v, err := uiblock.Submit(f.content, f.state, bid, values)
	if err != nil {
		return UIResult{}, err
	}
	f.state = st
	return UIResult{Content: f.content, State: st, Reply: uiblock.SubmitText(b, v, labels())}, nil
}

func uiContent(t *testing.T) string {
	t.Helper()
	out, err := uiblock.Normalize("Plan\n```openbee-ui\n" + `{"type":"checklist","items":["Passport","Charger"]}` +
		"\n```\n```openbee-ui\n" + `{"type":"form","title":"Trip","fields":[{"name":"city","label":"City","required":true}]}` + "\n```\nThanks")
	require.NoError(t, err)
	return out
}

func newUIPlatform(t *testing.T, mode string, actions UIActions, action string) *Platform {
	t.Helper()
	env := fakePluginEnv(mode)
	if action != "" {
		env = append(env, "FAKE_PLUGIN_UI_ACTION="+action)
	}
	p := New(Spec{
		ChannelID: "good",
		Dir:       t.TempDir(),
		Command:   fakePluginCommand(),
		Env:       env,
		Init:      InitializeParams{ProtocolVersion: 1, ChannelID: "good"},
	}, newTestMedia(t), nil, actions, nil)
	p.sup.initialBackoff = 10 * time.Millisecond
	return p
}

func sentParams(t *testing.T, rec *inboundRecorder, key string, n int) []SendParams {
	t.Helper()
	var echoes []platform.InboundMessage
	require.Eventually(t, func() bool {
		echoes = rec.matching(`"session_key":"` + key + `"`)
		return len(echoes) >= n
	}, 5*time.Second, 10*time.Millisecond)
	out := make([]SendParams, len(echoes))
	for i, e := range echoes {
		require.NoError(t, json.Unmarshal([]byte(e.RawContent), &out[i]))
	}
	return out
}

type uiResponse struct {
	Result *UIMessage `json:"result"`
	Error  *RPCError  `json:"error"`
}

func uiResponses(t *testing.T, rec *inboundRecorder, n int) []uiResponse {
	t.Helper()
	var msgs []platform.InboundMessage
	require.Eventually(t, func() bool {
		msgs = rec.matching(`"id":"ui1"`)
		return len(msgs) >= n
	}, 5*time.Second, 10*time.Millisecond)
	out := make([]uiResponse, len(msgs))
	for i, m := range msgs {
		require.NoError(t, json.Unmarshal([]byte(m.RawContent), &out[i]))
	}
	return out
}

func TestPlatform_SendsUIBlocksWhenDeclared(t *testing.T) {
	rec := &inboundRecorder{}
	content := uiContent(t)
	p := newUIPlatform(t, "ui_blocks", &fakeActions{content: content}, "")
	startPlatform(t, p, rec)
	assert.True(t, platform.SendsUI(p.Sender()))

	require.NoError(t, p.Sender().Send(context.Background(), platform.OutboundMessage{ID: "m1", SessionKey: "good:c1:u1", Content: content}))
	got := sentParams(t, rec, "good:c1:u1", 1)[0]
	assert.Equal(t, uiblock.Markdown(content, labels()), got.Content)
	assert.NotContains(t, got.Content, uiblock.Lang)
	require.NotNil(t, got.UI)
	assert.Equal(t, "m1", got.UI.MessageID)
	require.Len(t, got.UI.Parts, 4)
	assert.Equal(t, "Plan", got.UI.Parts[0].Text)
	assert.Equal(t, uiblock.TypeChecklist, got.UI.Parts[1].Block.Type)
	assert.Equal(t, "b2", got.UI.Parts[2].Block.ID)
	assert.Equal(t, "Thanks", got.UI.Parts[3].Text)

	require.NoError(t, p.Sender().Send(context.Background(), platform.OutboundMessage{ID: "m2", SessionKey: "good:c2:u2", Content: "plain"}))
	plain := sentParams(t, rec, "good:c2:u2", 1)[0]
	assert.Equal(t, "plain", plain.Content)
	assert.Nil(t, plain.UI)
}

func TestPlatform_UIBlocksNeedCapabilityAndActions(t *testing.T) {
	content := uiContent(t)
	for name, p := range map[string]*Platform{
		"no capability": newUIPlatform(t, "ok", &fakeActions{content: content}, ""),
		"no actions":    newUIPlatform(t, "ui_blocks", nil, ""),
	} {
		t.Run(name, func(t *testing.T) {
			rec := &inboundRecorder{}
			startPlatform(t, p, rec)
			assert.False(t, platform.SendsUI(p.Sender()))
			require.NoError(t, p.Sender().Send(context.Background(), platform.OutboundMessage{ID: "m1", SessionKey: "good:c1:u1", Content: content}))
			got := sentParams(t, rec, "good:c1:u1", 1)[0]
			assert.Nil(t, got.UI)
			assert.Equal(t, uiblock.Markdown(content, labels()), got.Content)
		})
	}
}

func TestPlatform_UISubmitDispatchesReply(t *testing.T) {
	rec := &inboundRecorder{}
	content := uiContent(t)
	actions := &fakeActions{content: content}
	action := `{"message_id":"m1","block_id":"b2","action":"submit","values":{"city":" Paris "},"inbound":{"chat_id":"c1","sender_id":"u1","message_id":"card1","raw":"r1","text":"ignored"}}`
	p := newUIPlatform(t, "ui_blocks", actions, action)
	startPlatform(t, p, rec)

	require.NoError(t, p.Sender().Send(context.Background(), platform.OutboundMessage{ID: "m1", SessionKey: "good:c1:u1", Content: content}))
	res := uiResponses(t, rec, 1)[0]
	require.Nil(t, res.Error)
	require.NotNil(t, res.Result)
	assert.Equal(t, "m1", res.Result.MessageID)
	require.Len(t, res.Result.Parts, 4)
	assert.Equal(t, &uiblock.State{Values: map[string]string{"city": "Paris"}}, res.Result.Parts[2].State)

	var replies []platform.InboundMessage
	require.Eventually(t, func() bool {
		replies = rec.matching("- City: Paris")
		return len(replies) == 1
	}, 5*time.Second, 10*time.Millisecond)
	assert.Equal(t, "Trip\n- City: Paris", replies[0].Content)
	assert.Equal(t, "good:c1:u1", replies[0].SessionKey)
	assert.Equal(t, "u1", replies[0].SenderID)
	assert.Equal(t, "good:card1", replies[0].PlatformMessageID)
	raw, mid, _ := DecodeEnvelope(replies[0].Raw)
	assert.Equal(t, "r1", raw)
	assert.Equal(t, "card1", mid)

	require.NoError(t, p.Sender().Send(context.Background(), platform.OutboundMessage{ID: "m1", SessionKey: "good:c1:u1", Content: content}))
	again := uiResponses(t, rec, 2)[1]
	require.NotNil(t, again.Error)
	assert.Equal(t, CodeUISubmitted, again.Error.Code)
	assert.Len(t, rec.matching("- City: Paris"), 1)
}

func TestPlatform_UICheckUsesSenderSession(t *testing.T) {
	rec := &inboundRecorder{}
	content := uiContent(t)
	actions := &fakeActions{content: content}
	action := `{"message_id":"m1","block_id":"b1","action":"check","item":1,"checked":true,"inbound":{"chat_id":"g1","sender_id":"u1","session_scope":"s1"}}`
	p := newUIPlatform(t, "ui_blocks", actions, action)
	startPlatform(t, p, rec)

	require.NoError(t, p.Sender().Send(context.Background(), platform.OutboundMessage{ID: "m1", SessionKey: "good:g1:s1", Content: content}))
	res := uiResponses(t, rec, 1)[0]
	require.Nil(t, res.Error)
	assert.Equal(t, &uiblock.State{Checked: []bool{false, true}}, res.Result.Parts[1].State)
	actions.mu.Lock()
	assert.Equal(t, []string{"good:g1:s1"}, actions.keys)
	actions.mu.Unlock()
}

func TestPlatform_UIActionErrors(t *testing.T) {
	content := uiContent(t)
	cases := map[string]struct {
		action string
		code   int
	}{
		"unknown message": {`{"message_id":"other","block_id":"b1","action":"check","item":0,"inbound":{"chat_id":"c1","sender_id":"u1"}}`, CodeUINotFound},
		"unknown block":   {`{"message_id":"m1","block_id":"b9","action":"check","item":0,"inbound":{"chat_id":"c1","sender_id":"u1"}}`, CodeUINotFound},
		"bad item":        {`{"message_id":"m1","block_id":"b1","action":"check","item":5,"inbound":{"chat_id":"c1","sender_id":"u1"}}`, CodeInvalidParams},
		"bad values":      {`{"message_id":"m1","block_id":"b2","action":"submit","values":{},"inbound":{"chat_id":"c1","sender_id":"u1"}}`, CodeInvalidParams},
		"no sender":       {`{"message_id":"m1","block_id":"b1","action":"check","item":0,"inbound":{"chat_id":"c1"}}`, CodeInvalidParams},
		"bad chat":        {`{"message_id":"m1","block_id":"b1","action":"check","item":0,"inbound":{"chat_id":"a:b","sender_id":"u1"}}`, CodeInvalidParams},
		"unknown action":  {`{"message_id":"m1","block_id":"b1","action":"tap","inbound":{"chat_id":"c1","sender_id":"u1"}}`, CodeInvalidParams},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			rec := &inboundRecorder{}
			p := newUIPlatform(t, "ui_blocks", &fakeActions{content: content}, tc.action)
			startPlatform(t, p, rec)
			require.NoError(t, p.Sender().Send(context.Background(), platform.OutboundMessage{ID: "m1", SessionKey: "good:c1:u1", Content: content}))
			res := uiResponses(t, rec, 1)[0]
			require.NotNil(t, res.Error)
			assert.Equal(t, tc.code, res.Error.Code, res.Error.Message)
			assert.Empty(t, rec.matching("City:"))
		})
	}
}

func TestPlatform_UIActionsUnavailable(t *testing.T) {
	rec := &inboundRecorder{}
	p := newUIPlatform(t, "ui_blocks", nil, "")
	startPlatform(t, p, rec)
	res, rpcErr := p.handleRequest(context.Background(), "ui_action", json.RawMessage(`{}`))
	assert.Nil(t, res)
	require.NotNil(t, rpcErr)
	assert.Equal(t, CodeRequestFailed, rpcErr.Code)
	_, rpcErr = p.handleRequest(context.Background(), "other", nil)
	assert.Equal(t, CodeMethodNotFound, rpcErr.Code)
	assert.True(t, strings.Contains(rpcErr.Message, "other"))
}

func TestPlatform_UIFormErrorsNameTheField(t *testing.T) {
	rec := &inboundRecorder{}
	content := uiContent(t)
	action := `{"message_id":"m1","block_id":"b2","action":"submit","values":{},"inbound":{"chat_id":"c1","sender_id":"u1"}}`
	p := newUIPlatform(t, "ui_blocks", &fakeActions{content: content}, action)
	startPlatform(t, p, rec)
	require.NoError(t, p.Sender().Send(context.Background(), platform.OutboundMessage{ID: "m1", SessionKey: "good:c1:u1", Content: content}))
	res := uiResponses(t, rec, 1)[0]
	require.NotNil(t, res.Error)
	assert.Equal(t, CodeInvalidParams, res.Error.Code)
	assert.Equal(t, fmt.Sprintf(labels().Required, "City"), res.Error.Message)
}
