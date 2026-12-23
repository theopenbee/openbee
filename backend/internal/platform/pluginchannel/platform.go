package pluginchannel

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/theopenbee/openbee/internal/infra/media"
	"github.com/theopenbee/openbee/internal/platform"
	"github.com/theopenbee/openbee/internal/uiblock"
)

const (
	sendTimeout    = 120 * time.Second
	migrateTimeout = 30 * time.Second
	observeTimeout = 10 * time.Second
)

type SessionKeyMigrator interface {
	MigrateSessionKeyPrefix(ctx context.Context, from, to string) (int64, error)
}

type Platform struct {
	id       string
	mediaSvc *media.Service
	migrator SessionKeyMigrator
	actions  UIActions
	observed Observations
	sup      *Supervisor

	mu       sync.RWMutex
	dispatch func(platform.InboundMessage)
}

func New(spec Spec, mediaSvc *media.Service, migrator SessionKeyMigrator, actions UIActions, observed Observations) *Platform {
	p := &Platform{id: spec.ChannelID, mediaSvc: mediaSvc, migrator: migrator, actions: actions, observed: observed}
	spec.OnRequest = p.handleRequest
	p.sup = NewSupervisor(spec, p.handleNotify)
	return p
}

func (p *Platform) ID() string                                 { return p.id }
func (p *Platform) Receiver() platform.PlatformReceiverAdapter { return receiver{p} }
func (p *Platform) Sender() platform.PlatformSenderAdapter     { return sender{p} }
func (p *Platform) Done() <-chan struct{}                      { return p.sup.Done() }

func (p *Platform) handleNotify(method string, params json.RawMessage) {
	switch method {
	case "inbound":
		p.handleInbound(params)
	case "migrate_chat":
		p.handleMigrateChat(params)
	case "observe":
		p.handleObserve(params)
	default:
		p.sup.log.Debug("ignoring plugin notification", zap.String("method", method))
	}
}

func (p *Platform) handleMigrateChat(params json.RawMessage) {
	var in MigrateChatParams
	if err := json.Unmarshal(params, &in); err != nil {
		p.sup.log.Warn("dropping malformed migrate_chat notification", zap.Error(err))
		return
	}
	if err := validateChatID(in.FromChatID); err != nil {
		p.sup.log.Warn("dropping invalid migrate_chat notification", zap.Error(err))
		return
	}
	if err := validateChatID(in.ToChatID); err != nil {
		p.sup.log.Warn("dropping invalid migrate_chat notification", zap.Error(err))
		return
	}
	if p.migrator == nil || in.FromChatID == in.ToChatID {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), migrateTimeout)
	defer cancel()
	from := BuildSessionKey(p.id, in.FromChatID, "")
	to := BuildSessionKey(p.id, in.ToChatID, "")
	n, err := p.migrator.MigrateSessionKeyPrefix(ctx, from, to)
	if err != nil {
		p.sup.log.Error("migrate chat sessions failed", zap.String("from", from), zap.String("to", to), zap.Error(err))
		return
	}
	p.sup.log.Info("migrated chat sessions", zap.String("from", from), zap.String("to", to), zap.Int64("tasks", n))
}

func (p *Platform) handleObserve(params json.RawMessage) {
	if p.observed == nil {
		p.sup.log.Debug("dropping observed message: observations are not stored")
		return
	}
	var in ObserveParams
	if err := json.Unmarshal(params, &in); err != nil {
		p.sup.log.Warn("dropping malformed observe notification", zap.Error(err))
		return
	}
	o, err := ToObservation(p.id, p.mediaSvc, in)
	if err != nil {
		p.sup.log.Warn("dropping invalid observe notification", zap.Error(err))
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), observeTimeout)
	defer cancel()
	if _, err := p.observed.Insert(ctx, o); err != nil {
		p.sup.log.Error("store observed message failed", zap.String("chat_id", o.ChatID), zap.Error(err))
	}
}

func (p *Platform) handleInbound(params json.RawMessage) {
	var in InboundParams
	if err := json.Unmarshal(params, &in); err != nil {
		p.sup.log.Warn("dropping malformed inbound message", zap.Error(err))
		return
	}
	msg, err := ToInbound(p.id, p.mediaSvc, in)
	if err != nil {
		p.sup.log.Warn("dropping invalid inbound message", zap.Error(err))
		return
	}
	p.mu.RLock()
	dispatch := p.dispatch
	p.mu.RUnlock()
	if dispatch == nil {
		p.sup.log.Warn("dropping inbound message before receiver start")
		return
	}
	dispatch(msg)
}

type receiver struct{ p *Platform }

func (p *Platform) Run(ctx context.Context, dispatch func(platform.InboundMessage)) {
	p.mu.Lock()
	p.dispatch = dispatch
	p.mu.Unlock()
	p.sup.Run(ctx)
}

func (r receiver) Start(ctx context.Context, dispatch func(platform.InboundMessage)) error {
	r.p.Run(ctx, dispatch)
	return nil
}

type sender struct{ p *Platform }

func (s sender) SendsTextWithMedia() bool { return true }

func (s sender) SendsButtons() bool { return s.p.sup.Capabilities().Buttons }

func (s sender) SendsUI() bool { return s.p.actions != nil && s.p.sup.Capabilities().UIBlocks }

func (s sender) Send(ctx context.Context, msg platform.OutboundMessage) error {
	key := msg.ReplyTo.SessionKey
	if key == "" {
		key = msg.SessionKey
	}
	chatID, scope, err := SplitSessionKey(s.p.id, key)
	if err != nil {
		return err
	}
	if msg.Content == "" && msg.MediaPath == "" {
		return errors.New("plugin send needs content or media")
	}
	params := SendParams{
		SessionKey:   key,
		ChatID:       chatID,
		SessionScope: scope,
		Proactive:    msg.Proactive,
		Content:      uiblock.Markdown(msg.Content, labels()),
	}
	if msg.Content != "" && s.SendsUI() {
		params.UI = uiMessage(msg.ID, msg.Content, nil)
	}
	params.ReplyTo = replyTo(msg.ReplyTo.Raw)
	if msg.MediaPath != "" {
		params.Media = &Media{Path: msg.MediaPath, Name: filepath.Base(msg.MediaPath)}
	}
	if msg.Content != "" && s.SendsButtons() {
		for _, b := range msg.Buttons {
			params.Buttons = append(params.Buttons, Button{Label: b.Label, Text: b.Text, Style: b.Style})
		}
	}
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	var res SendResult
	return s.p.sup.Call(ctx, "send", params, &res)
}

var (
	_ platform.Platform                = (*Platform)(nil)
	_ platform.PlatformReceiverAdapter = receiver{}
	_ platform.PlatformSenderAdapter   = sender{}
	_ platform.CombinedSender          = sender{}
	_ platform.ButtonSender            = sender{}
	_ platform.UISender                = sender{}
)
