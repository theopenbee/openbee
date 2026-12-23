package pluginchannel

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/theopenbee/openbee/internal/infra/media"
	"github.com/theopenbee/openbee/internal/infra/store"
)

type Observations interface {
	Insert(ctx context.Context, o store.NewObservation) (bool, error)
}

func ToObservation(channelID string, mediaSvc *media.Service, p ObserveParams) (store.NewObservation, error) {
	if err := validateChatID(p.ChatID); err != nil {
		return store.NewObservation{}, fmt.Errorf("observe %w", err)
	}
	if p.SenderID == "" {
		return store.NewObservation{}, errors.New("observe sender_id is required")
	}
	if p.Text == "" && len(p.Attachments) == 0 {
		return store.NewObservation{}, errors.New("observed message needs text or attachments")
	}
	parts := make([]string, 0, len(p.Attachments)+1)
	if p.Text != "" {
		parts = append(parts, p.Text)
	}
	for _, a := range p.Attachments {
		parts = append(parts, placeholder(channelID, mediaSvc, a))
	}
	msgID := ""
	if p.MessageID != "" {
		msgID = channelID + ":" + p.MessageID
	}
	return store.NewObservation{
		Platform:          channelID,
		ChatID:            p.ChatID,
		ChatName:          strings.TrimSpace(p.ChatName),
		SenderID:          p.SenderID,
		SenderName:        strings.TrimSpace(p.SenderName),
		PlatformMessageID: msgID,
		Content:           strings.Join(parts, "\n"),
		Context:           objectOrNil(p.Context),
		ObservedAt:        p.Time,
	}, nil
}

func objectOrNil(raw json.RawMessage) json.RawMessage {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' || !json.Valid(trimmed) {
		return nil
	}
	return trimmed
}
