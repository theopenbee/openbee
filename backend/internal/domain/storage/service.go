package storage

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/theopenbee/openbee/internal/infra/logger"
	"github.com/theopenbee/openbee/internal/infra/model"
)

const (
	DefaultRetentionDays = 90
	MaxRetentionDays     = 3650
	cleanInterval        = time.Hour
)

var (
	log = logger.With(zap.String("component", "storage"))

	ErrInvalidRetention = errors.New("retention days out of range")
)

type configStore interface {
	Get(ctx context.Context, key string) (model.SystemConfig, bool, error)
	Set(ctx context.Context, key, value string) error
}

type Paths struct {
	Home          string
	ExecutionLogs string
	ChannelMedia  string
	ChatUploads   string
	Workers       string
	Plugins       string
	Database      string
}

type Settings struct {
	Enabled       bool `json:"enabled"`
	RetentionDays int  `json:"retention_days"`
}

type Result struct {
	Files int   `json:"files"`
	Bytes int64 `json:"bytes"`
}

type Service struct {
	paths    Paths
	configs  configStore
	interval time.Duration
	now      func() time.Time
	mu       sync.Mutex
}

func New(paths Paths, configs configStore) *Service {
	return &Service{paths: paths, configs: configs, interval: cleanInterval, now: time.Now}
}

func ValidRetention(days int) bool {
	return days >= 1 && days <= MaxRetentionDays
}

func (s *Service) Settings(ctx context.Context) (Settings, error) {
	settings := Settings{RetentionDays: DefaultRetentionDays}
	enabled, found, err := s.configs.Get(ctx, model.SystemConfigKeyDataCleanupEnabled)
	if err != nil {
		return Settings{}, err
	}
	if found {
		settings.Enabled = enabled.Value == "true"
	}
	days, found, err := s.configs.Get(ctx, model.SystemConfigKeyDataCleanupRetentionDays)
	if err != nil {
		return Settings{}, err
	}
	if found {
		if n, err := strconv.Atoi(days.Value); err == nil && ValidRetention(n) {
			settings.RetentionDays = n
		}
	}
	return settings, nil
}

func (s *Service) SaveSettings(ctx context.Context, settings Settings) error {
	if !ValidRetention(settings.RetentionDays) {
		return fmt.Errorf("%w: %d", ErrInvalidRetention, settings.RetentionDays)
	}
	if err := s.configs.Set(ctx, model.SystemConfigKeyDataCleanupRetentionDays, strconv.Itoa(settings.RetentionDays)); err != nil {
		return err
	}
	return s.configs.Set(ctx, model.SystemConfigKeyDataCleanupEnabled, strconv.FormatBool(settings.Enabled))
}

func (s *Service) Run(ctx context.Context) {
	s.autoClean(ctx)
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.autoClean(ctx)
		case <-ctx.Done():
			return
		}
	}
}

func (s *Service) autoClean(ctx context.Context) {
	settings, err := s.Settings(ctx)
	if err != nil {
		if ctx.Err() == nil {
			log.Error("load data cleanup settings failed", zap.Error(err))
		}
		return
	}
	if !settings.Enabled {
		return
	}
	res, err := s.Clean(ctx, settings.RetentionDays)
	if err != nil {
		if ctx.Err() == nil {
			log.Error("data cleanup failed", zap.Error(err))
		}
		return
	}
	if res.Files > 0 {
		log.Info("cleaned old data", zap.Int("files", res.Files), zap.Int64("bytes", res.Bytes), zap.Int("retentionDays", settings.RetentionDays))
	}
}
