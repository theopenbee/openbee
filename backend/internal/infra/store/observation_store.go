package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Observation struct {
	ID         string          `json:"id"`
	Platform   string          `json:"platform"`
	ChatID     string          `json:"chat_id"`
	ChatName   string          `json:"chat_name"`
	SenderID   string          `json:"sender_id"`
	SenderName string          `json:"sender_name"`
	Content    string          `json:"content"`
	Context    json.RawMessage `json:"context,omitempty"`
	ObservedAt int64           `json:"observed_at"`
}

type NewObservation struct {
	Platform          string
	ChatID            string
	ChatName          string
	SenderID          string
	SenderName        string
	PlatformMessageID string
	Content           string
	Context           json.RawMessage
	ObservedAt        int64
}

type ObservationFilter struct {
	Platform       string
	ChatID         string
	ObservedAtFrom int64
	ObservedAtTo   int64
}

type ObservedChat struct {
	Platform       string `json:"platform"`
	ChatID         string `json:"chat_id"`
	ChatName       string `json:"chat_name"`
	Count          int    `json:"count"`
	LastObservedAt int64  `json:"last_observed_at"`
}

type ObservationStore struct {
	db *sql.DB
}

func NewObservationStore(db *sql.DB) *ObservationStore {
	return &ObservationStore{db: db}
}

func (s *ObservationStore) Insert(ctx context.Context, o NewObservation) (bool, error) {
	now := time.Now().UnixMilli()
	if o.ObservedAt <= 0 {
		o.ObservedAt = now
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO bee_observations
		 (id, platform, chat_id, chat_name, sender_id, sender_name, platform_msg_id, content, context, observed_at, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		uuid.New().String(), o.Platform, o.ChatID, o.ChatName, o.SenderID, o.SenderName,
		o.PlatformMessageID, o.Content, string(o.Context), o.ObservedAt, now,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (s *ObservationStore) ListFiltered(ctx context.Context, f ObservationFilter, limit, offset int) ([]Observation, int, error) {
	where, args := observationFilterWhere(f)
	var total int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM bee_observations"+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, platform, chat_id, chat_name, sender_id, sender_name, content, context, observed_at
		 FROM bee_observations`+where+` ORDER BY observed_at ASC, rowid ASC LIMIT ? OFFSET ?`,
		appendPaginationArgs(args, limit, offset)...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := []Observation{}
	for rows.Next() {
		var o Observation
		var raw string
		if err := rows.Scan(&o.ID, &o.Platform, &o.ChatID, &o.ChatName, &o.SenderID, &o.SenderName, &o.Content, &raw, &o.ObservedAt); err != nil {
			return nil, 0, err
		}
		if raw != "" {
			o.Context = json.RawMessage(raw)
		}
		items = append(items, o)
	}
	return items, total, rows.Err()
}

func (s *ObservationStore) ListChats(ctx context.Context, f ObservationFilter) ([]ObservedChat, error) {
	where, args := observationFilterWhere(f)
	rows, err := s.db.QueryContext(ctx,
		`SELECT o.platform, o.chat_id, COUNT(*), MAX(o.observed_at),
		        (SELECT n.chat_name FROM bee_observations n
		         WHERE n.platform = o.platform AND n.chat_id = o.chat_id AND n.chat_name != ''
		         ORDER BY n.observed_at DESC LIMIT 1)
		 FROM bee_observations o`+where+`
		 GROUP BY o.platform, o.chat_id
		 ORDER BY MAX(o.observed_at) DESC`,
		args...,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	chats := []ObservedChat{}
	for rows.Next() {
		var c ObservedChat
		var name sql.NullString
		if err := rows.Scan(&c.Platform, &c.ChatID, &c.Count, &c.LastObservedAt, &name); err != nil {
			return nil, err
		}
		c.ChatName = name.String
		chats = append(chats, c)
	}
	return chats, rows.Err()
}

func (s *ObservationStore) DeleteBefore(ctx context.Context, before int64) (int64, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM bee_observations WHERE observed_at < ?`, before)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func observationFilterWhere(f ObservationFilter) (string, []any) {
	var b whereBuilder
	if f.Platform != "" {
		b.add("platform = ?", f.Platform)
	}
	if f.ChatID != "" {
		b.add("chat_id = ?", f.ChatID)
	}
	if f.ObservedAtFrom > 0 {
		b.add("observed_at >= ?", f.ObservedAtFrom)
	}
	if f.ObservedAtTo > 0 {
		b.add("observed_at <= ?", f.ObservedAtTo)
	}
	return b.build()
}
