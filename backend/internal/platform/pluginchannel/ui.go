package pluginchannel

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"go.uber.org/zap"

	"github.com/theopenbee/openbee/internal/infra/i18n"
	"github.com/theopenbee/openbee/internal/uiblock"
)

type UIResult struct {
	Content string
	State   map[string]uiblock.State
	Reply   string
}

type UIActions interface {
	CheckItem(ctx context.Context, sessionKey, messageID, blockID string, item int, checked bool) (UIResult, error)
	SubmitForm(ctx context.Context, sessionKey, messageID, blockID string, values map[string]string) (UIResult, error)
}

func labels() uiblock.Labels {
	return i18n.M.Runtime.UIBlock.Labels()
}

func uiMessage(id, content string, state map[string]uiblock.State) *UIMessage {
	if id == "" {
		return nil
	}
	parts := uiblock.Parts(content, state, labels())
	for _, p := range parts {
		if p.Block != nil {
			return &UIMessage{MessageID: id, Parts: parts}
		}
	}
	return nil
}

func (p *Platform) handleRequest(ctx context.Context, method string, params json.RawMessage) (any, *RPCError) {
	if method == "ui_action" {
		return p.handleUIAction(ctx, params)
	}
	return nil, &RPCError{Code: CodeMethodNotFound, Message: "method not found: " + method}
}

func (p *Platform) handleUIAction(ctx context.Context, params json.RawMessage) (any, *RPCError) {
	if p.actions == nil {
		return nil, &RPCError{Code: CodeRequestFailed, Message: "ui actions are not available"}
	}
	var in UIActionParams
	if err := json.Unmarshal(params, &in); err != nil {
		return nil, invalidParams(err.Error())
	}
	if in.MessageID == "" || in.BlockID == "" {
		return nil, invalidParams("message_id and block_id are required")
	}
	if err := validateChatID(in.Inbound.ChatID); err != nil {
		return nil, invalidParams("inbound " + err.Error())
	}
	if in.Inbound.SenderID == "" {
		return nil, invalidParams("inbound sender_id is required")
	}
	key := BuildSessionKey(p.id, in.Inbound.ChatID, cmp.Or(in.Inbound.SessionScope, in.Inbound.SenderID))

	var res UIResult
	var err error
	switch in.Action {
	case UIActionCheck:
		res, err = p.actions.CheckItem(ctx, key, in.MessageID, in.BlockID, in.Item, in.Checked)
	case UIActionSubmit:
		p.mu.RLock()
		dispatch := p.dispatch
		p.mu.RUnlock()
		if dispatch == nil {
			return nil, &RPCError{Code: CodeRequestFailed, Message: "channel receiver is not running"}
		}
		res, err = p.actions.SubmitForm(ctx, key, in.MessageID, in.BlockID, in.Values)
		if err == nil {
			inbound := in.Inbound
			inbound.Text = res.Reply
			inbound.Attachments = nil
			msg, convErr := ToInbound(p.id, p.mediaSvc, inbound)
			if convErr != nil {
				return nil, invalidParams(convErr.Error())
			}
			dispatch(msg)
		}
	default:
		return nil, invalidParams("unknown action: " + in.Action)
	}
	if err != nil {
		return nil, p.uiError(err)
	}
	ui := uiMessage(in.MessageID, res.Content, res.State)
	if ui == nil {
		ui = &UIMessage{MessageID: in.MessageID}
	}
	return ui, nil
}

func invalidParams(msg string) *RPCError {
	return &RPCError{Code: CodeInvalidParams, Message: msg}
}

func (p *Platform) uiError(err error) *RPCError {
	var invalid uiblock.InvalidValuesError
	var field uiblock.FieldError
	switch {
	case errors.As(err, &field):
		return invalidParams(field.Text(labels()))
	case errors.Is(err, sql.ErrNoRows), errors.Is(err, uiblock.ErrBlockNotFound):
		return &RPCError{Code: CodeUINotFound, Message: "message or block not found"}
	case errors.Is(err, uiblock.ErrFormSubmitted):
		return &RPCError{Code: CodeUISubmitted, Message: err.Error()}
	case errors.Is(err, uiblock.ErrInvalidItem), errors.As(err, &invalid):
		return invalidParams(err.Error())
	}
	p.sup.log.Error("ui action failed", zap.Error(err))
	return &RPCError{Code: CodeRequestFailed, Message: err.Error()}
}
