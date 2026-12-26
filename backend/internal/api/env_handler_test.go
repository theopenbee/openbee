package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/theopenbee/openbee/internal/domain/env"
	"github.com/theopenbee/openbee/internal/infra/store"
)

func newEnvRouter(t *testing.T) *gin.Engine {
	t.Helper()
	db, err := store.InitDB(t.TempDir() + "/test.db")
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	svc, err := env.NewService(store.NewEnvConfigStore(db), "0102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f20")
	require.NoError(t, err)
	h := NewEnvHandler(svc)
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/envs", h.List)
	router.POST("/envs", h.Create)
	return router
}

func serveEnv(t *testing.T, router *gin.Engine, method, path, body string) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec.Code, rec.Body.String()
}

func TestEnvHandlerScopes(t *testing.T) {
	router := newEnvRouter(t)

	code, body := serveEnv(t, router, http.MethodPost, "/envs", `{"scope":"bee","scope_id":"default","key":"API_KEY","value":"sk-bee-1234"}`)
	require.Equal(t, http.StatusCreated, code, body)

	code, body = serveEnv(t, router, http.MethodGet, "/envs?scope=bee&scope_id=default", "")
	require.Equal(t, http.StatusOK, code, body)
	var listed []map[string]any
	require.NoError(t, json.Unmarshal([]byte(body), &listed))
	require.Len(t, listed, 1)
	assert.Equal(t, "API_KEY", listed[0]["key"])
	assert.Equal(t, "default", listed[0]["scope_id"])

	for _, req := range []struct{ method, path, body string }{
		{http.MethodPost, "/envs", `{"scope":"global","key":"API_KEY","value":"x"}`},
		{http.MethodPost, "/envs", `{"scope":"worker","key":"API_KEY","value":"x"}`},
		{http.MethodGet, "/envs?scope=global", ""},
		{http.MethodGet, "/envs?scope=bee", ""},
	} {
		code, body = serveEnv(t, router, req.method, req.path, req.body)
		assert.Equal(t, http.StatusBadRequest, code, req.method+" "+req.path+" "+body)
	}
}
