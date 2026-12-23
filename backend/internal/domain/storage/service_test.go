package storage

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/theopenbee/openbee/internal/infra/model"
)

type memConfigs struct {
	mu   sync.Mutex
	vals map[string]string
}

func (m *memConfigs) Get(_ context.Context, key string) (model.SystemConfig, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.vals[key]
	return model.SystemConfig{Key: key, Value: v}, ok, nil
}

func (m *memConfigs) Set(_ context.Context, key, value string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.vals == nil {
		m.vals = map[string]string{}
	}
	m.vals[key] = value
	return nil
}

var testNow = time.Date(2026, 12, 23, 12, 0, 0, 0, time.Local)

func newTestService(t *testing.T) (*Service, Paths, *memConfigs) {
	t.Helper()
	home := t.TempDir()
	paths := Paths{
		Home:          home,
		ExecutionLogs: filepath.Join(home, "logs"),
		ChannelMedia:  filepath.Join(home, "media", "inbound"),
		ChatUploads:   filepath.Join(home, "local-uploads"),
		Workers:       filepath.Join(home, "worker"),
		Plugins:       filepath.Join(home, "plugins"),
		Database:      filepath.Join(home, "data", "openbee.db"),
	}
	configs := &memConfigs{}
	svc := New(paths, configs)
	svc.now = func() time.Time { return testNow }
	return svc, paths, configs
}

func writeFile(t *testing.T, path string, size int, age time.Duration) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, make([]byte, size), 0o644))
	mtime := testNow.Add(-age)
	require.NoError(t, os.Chtimes(path, mtime, mtime))
}

const day = 24 * time.Hour

func TestSettingsDefaultToDisabledWithNinetyDays(t *testing.T) {
	svc, _, _ := newTestService(t)
	got, err := svc.Settings(context.Background())
	require.NoError(t, err)
	assert.Equal(t, Settings{Enabled: false, RetentionDays: 90}, got)
}

func TestSaveSettingsRoundTripsAndRejectsOutOfRange(t *testing.T) {
	svc, _, _ := newTestService(t)
	ctx := context.Background()
	require.NoError(t, svc.SaveSettings(ctx, Settings{Enabled: true, RetentionDays: 30}))
	got, err := svc.Settings(ctx)
	require.NoError(t, err)
	assert.Equal(t, Settings{Enabled: true, RetentionDays: 30}, got)

	assert.ErrorIs(t, svc.SaveSettings(ctx, Settings{Enabled: true, RetentionDays: 0}), ErrInvalidRetention)
	assert.ErrorIs(t, svc.SaveSettings(ctx, Settings{Enabled: true, RetentionDays: MaxRetentionDays + 1}), ErrInvalidRetention)
}

func TestCleanRemovesOnlyFilesOlderThanRetentionInCleanableDirs(t *testing.T) {
	svc, p, _ := newTestService(t)
	oldLog := filepath.Join(p.ExecutionLogs, "2026-08-01", "a.log")
	newLog := filepath.Join(p.ExecutionLogs, "2026-12-20", "b.log")
	oldMedia := filepath.Join(p.ChannelMedia, "1.jpg")
	newMedia := filepath.Join(p.ChannelMedia, "2.jpg")
	oldUpload := filepath.Join(p.ChatUploads, "user", "x.png")
	oldWorkerFile := filepath.Join(p.Workers, "w1", "main.go")
	oldPlugin := filepath.Join(p.Plugins, "p", "index.js")
	writeFile(t, oldLog, 100, 120*day)
	writeFile(t, newLog, 10, 3*day)
	writeFile(t, oldMedia, 20, 91*day)
	writeFile(t, newMedia, 5, 89*day)
	writeFile(t, oldUpload, 30, 200*day)
	writeFile(t, oldWorkerFile, 1000, 300*day)
	writeFile(t, oldPlugin, 1000, 300*day)

	res, err := svc.Clean(context.Background(), 90)
	require.NoError(t, err)

	assert.Equal(t, Result{Files: 3, Bytes: 150}, res)
	assert.NoFileExists(t, oldLog)
	assert.NoFileExists(t, oldMedia)
	assert.NoFileExists(t, oldUpload)
	assert.FileExists(t, newLog)
	assert.FileExists(t, newMedia)
	assert.FileExists(t, oldWorkerFile)
	assert.FileExists(t, oldPlugin)
	assert.NoDirExists(t, filepath.Dir(oldLog))
	assert.DirExists(t, p.ExecutionLogs)
	assert.DirExists(t, p.ChannelMedia)
	assert.DirExists(t, filepath.Join(p.ChatUploads, "user"))
}

func TestCleanKeepsRecentDateDirsEvenWhenEmpty(t *testing.T) {
	svc, p, _ := newTestService(t)
	recent := filepath.Join(p.ExecutionLogs, "2026-12-23")
	require.NoError(t, os.MkdirAll(recent, 0o755))

	_, err := svc.Clean(context.Background(), 1)
	require.NoError(t, err)
	assert.DirExists(t, recent)
}

func TestCleanToleratesMissingDirs(t *testing.T) {
	svc, _, _ := newTestService(t)
	res, err := svc.Clean(context.Background(), 30)
	require.NoError(t, err)
	assert.Equal(t, Result{}, res)
}

func TestCleanRejectsInvalidRetention(t *testing.T) {
	svc, _, _ := newTestService(t)
	_, err := svc.Clean(context.Background(), 0)
	assert.ErrorIs(t, err, ErrInvalidRetention)
}

func TestAutoCleanRunsOnlyWhenEnabled(t *testing.T) {
	svc, p, configs := newTestService(t)
	oldLog := filepath.Join(p.ExecutionLogs, "2026-01-01", "a.log")
	writeFile(t, oldLog, 1, 300*day)

	svc.autoClean(context.Background())
	assert.FileExists(t, oldLog)

	require.NoError(t, configs.Set(context.Background(), model.SystemConfigKeyDataCleanupEnabled, "true"))
	svc.autoClean(context.Background())
	assert.NoFileExists(t, oldLog)
}

func TestUsageGroupsFilesByCategory(t *testing.T) {
	svc, p, _ := newTestService(t)
	writeFile(t, filepath.Join(p.ExecutionLogs, "2026-12-01", "a.log"), 500, day)
	writeFile(t, filepath.Join(p.ChatUploads, "u", "a.png"), 40, day)
	writeFile(t, filepath.Join(p.ChannelMedia, "a.jpg"), 30, day)
	writeFile(t, filepath.Join(p.Workers, "w", "a.go"), 200, day)
	writeFile(t, filepath.Join(p.Plugins, "x", "a.js"), 20, day)
	writeFile(t, p.Database, 100, day)
	writeFile(t, p.Database+"-wal", 7, day)
	writeFile(t, filepath.Join(p.Home, "data", "notes.txt"), 3, day)
	writeFile(t, filepath.Join(p.Home, "openbee.log"), 5, day)

	usage, err := svc.Usage(context.Background())
	require.NoError(t, err)

	assert.Equal(t, int64(905), usage.TotalBytes)
	assert.Equal(t, []Item{
		{Key: KeyExecutionLogs, Bytes: 500, Cleanable: true},
		{Key: KeyWorkers, Bytes: 200},
		{Key: KeyDatabase, Bytes: 107},
		{Key: KeyChatUploads, Bytes: 40, Cleanable: true},
		{Key: KeyChannelMedia, Bytes: 30, Cleanable: true},
		{Key: KeyPlugins, Bytes: 20},
		{Key: KeyOther, Bytes: 8},
	}, usage.Items)
}

func TestUsageCountsDatabaseOutsideHome(t *testing.T) {
	svc, _, _ := newTestService(t)
	external := filepath.Join(t.TempDir(), "openbee.db")
	writeFile(t, external, 64, day)
	svc.paths.Database = external

	usage, err := svc.Usage(context.Background())
	require.NoError(t, err)
	assert.Equal(t, int64(64), usage.TotalBytes)
	assert.Contains(t, usage.Items, Item{Key: KeyDatabase, Bytes: 64})
}

func TestUsageOfMissingHomeIsZero(t *testing.T) {
	svc, _, _ := newTestService(t)
	svc.paths.Home = filepath.Join(t.TempDir(), "missing")
	usage, err := svc.Usage(context.Background())
	require.NoError(t, err)
	assert.Equal(t, int64(0), usage.TotalBytes)
}
