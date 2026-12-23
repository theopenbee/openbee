package pluginchannel

import (
	"context"
	"encoding/json"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/theopenbee/openbee/internal/infra/store"
	"github.com/theopenbee/openbee/internal/platform"
)

type observationRecorder struct {
	mu    sync.Mutex
	items []store.NewObservation
}

func (r *observationRecorder) Insert(_ context.Context, o store.NewObservation) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items = append(r.items, o)
	return true, nil
}

func TestToObservation_Basic(t *testing.T) {
	svc := newTestMedia(t)
	o, err := ToObservation("telegram", svc, ObserveParams{
		ChatID: "-100", ChatName: " Team ", SenderID: "7", SenderName: "Alice", MessageID: "5:9",
		Text: "ship friday", Time: 42, Context: json.RawMessage(`{"chat_type":"supergroup"}`),
	})
	require.NoError(t, err)
	assert.Equal(t, store.NewObservation{
		Platform: "telegram", ChatID: "-100", ChatName: "Team", SenderID: "7", SenderName: "Alice",
		PlatformMessageID: "telegram:5:9", Content: "ship friday", ObservedAt: 42,
		Context: json.RawMessage(`{"chat_type":"supergroup"}`),
	}, o)
}

func TestToObservation_AttachmentsAndContext(t *testing.T) {
	svc := newTestMedia(t)
	o, err := ToObservation("discord", svc, ObserveParams{
		ChatID: "1", SenderID: "2",
		Attachments: []Attachment{{Type: "image", Name: "photo.jpg"}, {Type: "weird", Path: filepath.Join(svc.InboundDir(), "a.pdf"), Name: "a.pdf"}},
		Context:     json.RawMessage(`["not","an","object"]`),
	})
	require.NoError(t, err)
	assert.Contains(t, o.Content, "photo.jpg")
	assert.Contains(t, o.Content, "a.pdf")
	assert.Nil(t, o.Context)
	assert.Empty(t, o.PlatformMessageID)
}

func TestToObservation_Invalid(t *testing.T) {
	svc := newTestMedia(t)
	for name, p := range map[string]ObserveParams{
		"no chat":    {SenderID: "1", Text: "x"},
		"colon chat": {ChatID: "a:b", SenderID: "1", Text: "x"},
		"no sender":  {ChatID: "1", Text: "x"},
		"empty":      {ChatID: "1", SenderID: "1"},
	} {
		_, err := ToObservation("p", svc, p)
		assert.Error(t, err, name)
	}
}

func TestPlatform_ObserveStoresWithoutDispatch(t *testing.T) {
	obs := &observationRecorder{}
	p := New(Spec{ChannelID: "good"}, newTestMedia(t), nil, nil, obs)
	dispatched := 0
	p.dispatch = func(platform.InboundMessage) { dispatched++ }

	p.handleNotify("observe", json.RawMessage(`{"chat_id":"-1","chat_name":"Team","sender_id":"7","sender_name":"Alice","message_id":"m1","text":"hello","time":5}`))
	p.handleNotify("observe", json.RawMessage(`{"chat_id":"-1","text":"no sender"}`))
	p.handleNotify("observe", json.RawMessage(`not json`))

	assert.Zero(t, dispatched)
	require.Len(t, obs.items, 1)
	assert.Equal(t, "good:m1", obs.items[0].PlatformMessageID)
	assert.Equal(t, "hello", obs.items[0].Content)
	assert.Equal(t, int64(5), obs.items[0].ObservedAt)
}

func TestPlatform_ObserveWithoutStoreIsDropped(t *testing.T) {
	p := New(Spec{ChannelID: "good"}, newTestMedia(t), nil, nil, nil)
	p.handleNotify("observe", json.RawMessage(`{"chat_id":"-1","sender_id":"7","text":"hello"}`))
}

func TestPlatform_ObserveFromPluginProcess(t *testing.T) {
	obs := &observationRecorder{}
	p := New(Spec{
		ChannelID: "good",
		Dir:       t.TempDir(),
		Command:   fakePluginCommand(),
		Env:       fakePluginEnv("emit_observe"),
		Init:      InitializeParams{ProtocolVersion: 1, ChannelID: "good"},
	}, newTestMedia(t), nil, nil, obs)
	rec := &inboundRecorder{}
	startPlatform(t, p, rec)

	require.Eventually(t, func() bool {
		obs.mu.Lock()
		defer obs.mu.Unlock()
		return len(obs.items) == 1
	}, 5*time.Second, 10*time.Millisecond)
	obs.mu.Lock()
	got := obs.items[0]
	obs.mu.Unlock()
	assert.Equal(t, "g1", got.ChatID)
	assert.Equal(t, "Team", got.ChatName)
	assert.Equal(t, "Bob", got.SenderName)
	assert.Equal(t, "good:m10", got.PlatformMessageID)
	assert.Empty(t, rec.matching("lunch?"))
}
