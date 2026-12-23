package uiaction

import (
	"context"
	"strings"

	"github.com/theopenbee/openbee/internal/infra/i18n"
	"github.com/theopenbee/openbee/internal/infra/model"
	"github.com/theopenbee/openbee/internal/infra/store"
	"github.com/theopenbee/openbee/internal/platform/pluginchannel"
	"github.com/theopenbee/openbee/internal/uiblock"
)

type Messages interface {
	UpdateUIState(ctx context.Context, sessionKey, id string, update func(store.OutboundMessage) (map[string]uiblock.State, error)) (store.OutboundMessage, error)
}

type Workers interface {
	GetByID(id string) (model.Worker, error)
}

type Service struct {
	messages Messages
	workers  Workers
}

func New(messages Messages, workers Workers) *Service {
	return &Service{messages: messages, workers: workers}
}

func (s *Service) CheckItem(ctx context.Context, sessionKey, messageID, blockID string, item int, checked bool) (pluginchannel.UIResult, error) {
	msg, err := s.messages.UpdateUIState(ctx, sessionKey, messageID, func(m store.OutboundMessage) (map[string]uiblock.State, error) {
		return uiblock.Check(m.Content, m.UIState, blockID, item, checked)
	})
	if err != nil {
		return pluginchannel.UIResult{}, err
	}
	return pluginchannel.UIResult{Content: msg.Content, State: msg.UIState}, nil
}

func (s *Service) SubmitForm(ctx context.Context, sessionKey, messageID, blockID string, in map[string]string) (pluginchannel.UIResult, error) {
	var block uiblock.Block
	var values map[string]string
	msg, err := s.messages.UpdateUIState(ctx, sessionKey, messageID, func(m store.OutboundMessage) (map[string]uiblock.State, error) {
		state, b, v, err := uiblock.Submit(m.Content, m.UIState, blockID, in)
		block, values = b, v
		return state, err
	})
	if err != nil {
		return pluginchannel.UIResult{}, err
	}
	reply := s.prefix(msg) + uiblock.SubmitText(block, values, i18n.M.Runtime.UIBlock.Labels())
	return pluginchannel.UIResult{Content: msg.Content, State: msg.UIState, Reply: reply}, nil
}

func (s *Service) prefix(msg store.OutboundMessage) string {
	if msg.SourceType != store.SourceTypeWorker || msg.SourceID == "" || s.workers == nil {
		return ""
	}
	w, err := s.workers.GetByID(msg.SourceID)
	if err != nil || w.Name == "" || strings.ContainsAny(w.Name, " \t\r\n") {
		return ""
	}
	return "@" + w.Name + " "
}

var _ pluginchannel.UIActions = (*Service)(nil)
