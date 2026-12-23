package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/theopenbee/openbee/internal/domain/storage"
)

func newStorageRouter(t *testing.T) (*gin.Engine, storage.Paths) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	home := t.TempDir()
	paths := storage.Paths{
		Home:          home,
		ExecutionLogs: filepath.Join(home, "logs"),
		ChannelMedia:  filepath.Join(home, "media", "inbound"),
		ChatUploads:   filepath.Join(home, "local-uploads"),
		Workers:       filepath.Join(home, "worker"),
		Plugins:       filepath.Join(home, "plugins"),
		Database:      filepath.Join(home, "data", "openbee.db"),
	}
	h := NewStorageHandler(storage.New(paths, &fakeSysConfigStore{vals: map[string]string{}}))
	r := gin.New()
	api := r.Group("/api")
	api.GET("/storage/usage", h.Usage)
	api.GET("/storage/cleanup", h.GetCleanup)
	api.PUT("/storage/cleanup", h.SetCleanup)
	api.POST("/storage/cleanup/run", h.RunCleanup)
	return r, paths
}

func storageRequest(t *testing.T, r *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	return w
}

func writeAged(t *testing.T, path string, size int, age time.Duration) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, make([]byte, size), 0o644))
	mtime := time.Now().Add(-age)
	require.NoError(t, os.Chtimes(path, mtime, mtime))
}

func TestStorageHandler_CleanupSettingsDefaultAndUpdate(t *testing.T) {
	r, _ := newStorageRouter(t)

	w := storageRequest(t, r, http.MethodGet, "/api/storage/cleanup", "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.JSONEq(t, `{"enabled":false,"retention_days":90}`, w.Body.String())

	w = storageRequest(t, r, http.MethodPut, "/api/storage/cleanup", `{"enabled":true,"retention_days":30}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	w = storageRequest(t, r, http.MethodGet, "/api/storage/cleanup", "")
	assert.JSONEq(t, `{"enabled":true,"retention_days":30}`, w.Body.String())
}

func TestStorageHandler_RejectsInvalidRetention(t *testing.T) {
	r, _ := newStorageRouter(t)
	for _, tc := range []struct{ method, path, body string }{
		{http.MethodPut, "/api/storage/cleanup", `{"enabled":true,"retention_days":0}`},
		{http.MethodPost, "/api/storage/cleanup/run", `{"retention_days":-1}`},
		{http.MethodPost, "/api/storage/cleanup/run", `{}`},
	} {
		w := storageRequest(t, r, tc.method, tc.path, tc.body)
		require.Equal(t, http.StatusBadRequest, w.Code, tc.body)
		var resp map[string]any
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "invalid_retention_days", resp["code"], tc.body)
	}
}

func TestStorageHandler_RunCleanupAndUsage(t *testing.T) {
	r, p := newStorageRouter(t)
	old := filepath.Join(p.ExecutionLogs, "2026-01-01", "a.log")
	writeAged(t, old, 64, 100*24*time.Hour)
	writeAged(t, filepath.Join(p.ChatUploads, "u", "b.png"), 16, time.Hour)

	w := storageRequest(t, r, http.MethodGet, "/api/storage/usage", "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var usage storage.Usage
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &usage))
	assert.Equal(t, int64(80), usage.TotalBytes)
	assert.Equal(t, storage.Item{Key: storage.KeyExecutionLogs, Bytes: 64, Cleanable: true}, usage.Items[0])

	w = storageRequest(t, r, http.MethodPost, "/api/storage/cleanup/run", `{"retention_days":90}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.JSONEq(t, `{"files":1,"bytes":64}`, w.Body.String())
	assert.NoFileExists(t, old)
}
