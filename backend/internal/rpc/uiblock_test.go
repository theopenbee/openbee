package rpc_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/theopenbee/openbee/internal/infra/store"
	"github.com/theopenbee/openbee/internal/platform"
	"github.com/theopenbee/openbee/internal/platform/local"
	"github.com/theopenbee/openbee/internal/uiblock"
)

type uiMockSender struct {
	*mockSender
}

func (s *uiMockSender) SendsUI() bool { return true }

const checklistBlock = "Pack\n```openbee-ui\n{\"type\":\"checklist\",\"title\":\"Bag\",\"items\":[\"Passport\"]}\n```"

func sendUI(t *testing.T, platformID string, sender platform.PlatformSenderAdapter, content string) error {
	t.Helper()
	s, db := setupServerWithSender(t, platformID, sender)
	ctx := context.Background()
	_, err := store.NewMessageStore(db).Create(ctx, "msg-ui", platformID+":chat1:userA", platformID, "hi", `{}`, "", 0)
	require.NoError(t, err)
	_, err = s.CallTool(ctx, "send_message", mustMarshal(t, map[string]any{"message_id": "msg-ui", "content": content}))
	return err
}

func TestSendMessageUIBlocksNormalizedForUISenders(t *testing.T) {
	spy := &uiMockSender{mockSender: &mockSender{}}
	require.NoError(t, sendUI(t, local.PlatformID, spy, checklistBlock))

	require.Len(t, spy.sent, 1)
	b, ok := uiblock.Find(spy.sent[0].Content, "b1")
	require.True(t, ok, spy.sent[0].Content)
	assert.Equal(t, []uiblock.Item{{Label: "Passport"}}, b.Items)
}

func TestSendMessageUIBlocksFallBackToMarkdown(t *testing.T) {
	spy := &mockSender{}
	require.NoError(t, sendUI(t, "telegram", spy, checklistBlock))

	require.Len(t, spy.sent, 1)
	assert.Equal(t, "Pack\n**Bag**\n\n- [ ] Passport", spy.sent[0].Content)
}

func TestSendMessageRejectsInvalidUIBlocks(t *testing.T) {
	spy := &uiMockSender{mockSender: &mockSender{}}
	err := sendUI(t, local.PlatformID, spy, "```openbee-ui\n{\"type\":\"chart\",\"chart\":\"bar\"}\n```")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "openbee-ui block 1: labels is required")
	assert.Empty(t, spy.sent)
}
