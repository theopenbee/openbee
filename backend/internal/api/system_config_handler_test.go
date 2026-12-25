package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	ai "github.com/theopenbee/openbee/internal/ai"
	"github.com/theopenbee/openbee/internal/ai/aitest"
	"github.com/theopenbee/openbee/internal/domain/enginecfg"
	"github.com/theopenbee/openbee/internal/infra/model"
)

// --- fakes ---

type fakeSysConfigStore struct {
	vals map[string]string
	err  error
}

func (f *fakeSysConfigStore) Get(_ context.Context, key string) (model.SystemConfig, bool, error) {
	if f.err != nil {
		return model.SystemConfig{}, false, f.err
	}
	v, ok := f.vals[key]
	if !ok {
		return model.SystemConfig{}, false, nil
	}
	return model.SystemConfig{Key: key, Value: v}, true, nil
}

func (f *fakeSysConfigStore) Set(_ context.Context, key, value string) error {
	if f.err != nil {
		return f.err
	}
	if f.vals == nil {
		f.vals = make(map[string]string)
	}
	f.vals[key] = value
	return nil
}

type fakeEngineValidatorForSys struct {
	valid map[string]bool
}

func (f *fakeEngineValidatorForSys) ValidateEngine(name string) error {
	if name == "" || f.valid[name] {
		return nil
	}
	return fmt.Errorf("engine %q not enabled", name)
}

func (f *fakeEngineValidatorForSys) ValidateEngineArgs(raw map[string]string) error {
	for engine := range raw {
		if err := f.ValidateEngine(engine); err != nil {
			return err
		}
	}
	return nil
}

func (f *fakeEngineValidatorForSys) ValidateEngineModels(raw map[string]string) error {
	for engine, name := range raw {
		if err := f.ValidateEngine(engine); err != nil {
			return err
		}
		if err := ai.ValidateModel(name); err != nil {
			return err
		}
	}
	return nil
}

func (f *fakeEngineValidatorForSys) ValidateEngineEfforts(raw map[string]string) error {
	for engine, level := range raw {
		if err := f.ValidateEngine(engine); err != nil {
			return err
		}
		if err := ai.ValidateEffort(level); err != nil {
			return err
		}
	}
	return nil
}

func newSysConfigRouter(store sysConfigStore, validator engineValidatorForSys, enabled ...string) (*gin.Engine, *enginecfg.Store) {
	gin.SetMode(gin.TestMode)
	cfg := enginecfg.NewStore("", "", aitest.IDs(enabled...))
	h := NewSystemConfigHandler(store, validator, cfg)
	r := gin.New()
	api := r.Group("/api")
	api.GET("/system-configs", h.Get)
	api.PUT("/system-configs/:key", h.Set)
	return r, cfg
}

// --- tests ---

func TestSystemConfigHandler_Get_Empty(t *testing.T) {
	router, _ := newSysConfigRouter(&fakeSysConfigStore{vals: map[string]string{}}, &fakeEngineValidatorForSys{})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/system-configs", nil)
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var resp map[string]string
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Empty(t, resp[model.SystemConfigKeyDefaultEngine])
}

func TestSystemConfigHandler_Get_WithValue(t *testing.T) {
	store := &fakeSysConfigStore{vals: map[string]string{
		model.SystemConfigKeyDefaultEngine: "claude",
		model.SystemConfigKeyEngineArgsBee: `{"pi":"--verbose"}`,
	}}
	router, cfg := newSysConfigRouter(store, &fakeEngineValidatorForSys{}, "claude")
	cfg.Set("claude")

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/system-configs", nil)
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var resp map[string]string
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, "claude", resp[model.SystemConfigKeyDefaultEngine])
	assert.Equal(t, `{"pi":"--verbose"}`, resp[model.SystemConfigKeyEngineArgsBee])
}

func TestSystemConfigHandler_Get_ReturnsOnlyDefaultEngineAndBeeKeys(t *testing.T) {
	store := &fakeSysConfigStore{vals: map[string]string{
		"engine_args_global":    `{"pi":"--verbose"}`,
		"engine_models_global":  `{"pi":"deepseek/deepseek-flash"}`,
		"engine_efforts_global": `{"pi":"high"}`,
	}}
	router, _ := newSysConfigRouter(store, &fakeEngineValidatorForSys{}, "pi")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/system-configs", nil))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var resp map[string]string
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, map[string]string{
		model.SystemConfigKeyDefaultEngine:    "pi",
		model.SystemConfigKeyEngineArgsBee:    "",
		model.SystemConfigKeyEngineModelsBee:  "",
		model.SystemConfigKeyEngineEffortsBee: "",
	}, resp)
}

func TestSystemConfigHandler_Get_ReturnsEffectiveDefaultEngine(t *testing.T) {
	for name, vals := range map[string]map[string]string{
		"no row":       {},
		"disabled row": {model.SystemConfigKeyDefaultEngine: "claude"},
	} {
		t.Run(name, func(t *testing.T) {
			router, cfg := newSysConfigRouter(&fakeSysConfigStore{vals: vals}, &fakeEngineValidatorForSys{}, "pi")
			cfg.Set(vals[model.SystemConfigKeyDefaultEngine])

			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/system-configs", nil))
			require.Equal(t, http.StatusOK, w.Code, w.Body.String())
			var resp map[string]string
			require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
			assert.Equal(t, "pi", resp[model.SystemConfigKeyDefaultEngine])
		})
	}
}

func TestSystemConfigHandler_Set_ValidEngine(t *testing.T) {
	store := &fakeSysConfigStore{vals: map[string]string{}}
	validator := &fakeEngineValidatorForSys{valid: map[string]bool{"claude": true}}
	router, cfg := newSysConfigRouter(store, validator, "claude")

	body, _ := json.Marshal(map[string]string{"value": "claude"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/system-configs/"+model.SystemConfigKeyDefaultEngine, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, "claude", store.vals[model.SystemConfigKeyDefaultEngine])
	assert.Equal(t, "claude", cfg.Selected(), "engineCfg not updated")
}

func TestSystemConfigHandler_Set_ClearToDefault(t *testing.T) {
	store := &fakeSysConfigStore{vals: map[string]string{model.SystemConfigKeyDefaultEngine: "claude"}}
	router, _ := newSysConfigRouter(store, &fakeEngineValidatorForSys{})

	body, _ := json.Marshal(map[string]string{"value": ""})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/system-configs/"+model.SystemConfigKeyDefaultEngine, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Empty(t, store.vals[model.SystemConfigKeyDefaultEngine])
}

func TestSystemConfigHandler_Set_InvalidEngine(t *testing.T) {
	store := &fakeSysConfigStore{vals: map[string]string{}}
	validator := &fakeEngineValidatorForSys{valid: map[string]bool{"claude": true}}
	router, _ := newSysConfigRouter(store, validator)

	body, _ := json.Marshal(map[string]string{"value": "unknown-engine"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/system-configs/"+model.SystemConfigKeyDefaultEngine, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
}

func TestSystemConfigHandler_Set_UnknownKey(t *testing.T) {
	for _, key := range []string{"unknown_key", "engine_args_global", "engine_models_global", "engine_efforts_global"} {
		t.Run(key, func(t *testing.T) {
			store := &fakeSysConfigStore{vals: map[string]string{}}
			router, _ := newSysConfigRouter(store, &fakeEngineValidatorForSys{valid: map[string]bool{"pi": true}}, "pi")

			w := putEngineArgs(t, router, key, map[string]string{"pi": "x"})
			require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
			assert.Contains(t, w.Body.String(), "unknown config key")
			assert.Empty(t, store.vals)
		})
	}
}

func TestSystemConfigHandler_Get_StoreError(t *testing.T) {
	store := &fakeSysConfigStore{err: errors.New("db down")}
	router, _ := newSysConfigRouter(store, &fakeEngineValidatorForSys{})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/system-configs", nil)
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestSystemConfigHandler_Set_StoreError(t *testing.T) {
	store := &fakeSysConfigStore{err: errors.New("db down")}
	validator := &fakeEngineValidatorForSys{valid: map[string]bool{"claude": true}}
	router, _ := newSysConfigRouter(store, validator)
	body, _ := json.Marshal(map[string]string{"value": "claude"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/system-configs/"+model.SystemConfigKeyDefaultEngine, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusInternalServerError, w.Code)
}

func putEngineArgs(t *testing.T, router http.Handler, key string, value map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	raw, err := json.Marshal(value)
	require.NoError(t, err)
	body, err := json.Marshal(map[string]string{"value": string(raw)})
	require.NoError(t, err)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/system-configs/"+key, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	return w
}

func TestSystemConfigHandler_Set_EngineArgsKeepsStoredEntryOfMissingEngine(t *testing.T) {
	key := model.SystemConfigKeyEngineArgsBee
	store := &fakeSysConfigStore{vals: map[string]string{key: `{"codex":"--x"}`}}
	validator := &fakeEngineValidatorForSys{valid: map[string]bool{"pi": true}}
	router, _ := newSysConfigRouter(store, validator, "pi")

	w := putEngineArgs(t, router, key, map[string]string{"codex": "--x", "pi": "--y"})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.JSONEq(t, `{"codex":"--x","pi":"--y"}`, store.vals[key])

	w = putEngineArgs(t, router, key, map[string]string{"codex": "--z"})
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
	assert.JSONEq(t, `{"codex":"--x","pi":"--y"}`, store.vals[key])
}

func TestSystemConfigHandler_Set_EngineArgsRemovingMissingEngineIsAllowed(t *testing.T) {
	key := model.SystemConfigKeyEngineArgsBee
	store := &fakeSysConfigStore{vals: map[string]string{key: `{"codex":"--x","pi":"--y"}`}}
	validator := &fakeEngineValidatorForSys{valid: map[string]bool{"pi": true}}
	router, _ := newSysConfigRouter(store, validator, "pi")

	w := putEngineArgs(t, router, key, map[string]string{"pi": "--y"})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.JSONEq(t, `{"pi":"--y"}`, store.vals[key])
}

func TestSystemConfigHandler_Set_EngineArgsNewMissingEngineIsRejected(t *testing.T) {
	key := model.SystemConfigKeyEngineArgsBee
	store := &fakeSysConfigStore{vals: map[string]string{}}
	validator := &fakeEngineValidatorForSys{valid: map[string]bool{"pi": true}}
	router, _ := newSysConfigRouter(store, validator, "pi")

	w := putEngineArgs(t, router, key, map[string]string{"codex": "--x"})
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
	assert.Empty(t, store.vals[key])
}

func TestSystemConfigHandler_Set_EngineArgsReplacesUnreadableStoredValue(t *testing.T) {
	key := model.SystemConfigKeyEngineArgsBee
	store := &fakeSysConfigStore{vals: map[string]string{key: `{`}}
	validator := &fakeEngineValidatorForSys{valid: map[string]bool{"pi": true}}
	router, _ := newSysConfigRouter(store, validator, "pi")

	w := putEngineArgs(t, router, key, map[string]string{"codex": "--x"})
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())

	w = putEngineArgs(t, router, key, map[string]string{"pi": "--y"})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.JSONEq(t, `{"pi":"--y"}`, store.vals[key])
}

func TestSystemConfigHandler_Get_ReturnsEngineModels(t *testing.T) {
	store := &fakeSysConfigStore{vals: map[string]string{model.SystemConfigKeyEngineModelsBee: `{"pi":"deepseek/deepseek-flash"}`}}
	router, _ := newSysConfigRouter(store, &fakeEngineValidatorForSys{})

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/system-configs", nil))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var resp map[string]string
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, `{"pi":"deepseek/deepseek-flash"}`, resp[model.SystemConfigKeyEngineModelsBee])
}

func TestSystemConfigHandler_Set_EngineModels(t *testing.T) {
	key := model.SystemConfigKeyEngineModelsBee
	store := &fakeSysConfigStore{vals: map[string]string{key: `{"codex":"o3"}`}}
	validator := &fakeEngineValidatorForSys{valid: map[string]bool{"pi": true}}
	router, _ := newSysConfigRouter(store, validator, "pi")

	w := putEngineArgs(t, router, key, map[string]string{"codex": "o3", "pi": " deepseek/deepseek-flash ", "claude": ""})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.JSONEq(t, `{"codex":"o3","pi":"deepseek/deepseek-flash"}`, store.vals[key])

	w = putEngineArgs(t, router, key, map[string]string{"codex": "o4"})
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())

	w = putEngineArgs(t, router, key, map[string]string{"pi": "--dangerous"})
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
	assert.JSONEq(t, `{"codex":"o3","pi":"deepseek/deepseek-flash"}`, store.vals[key])

	w = putEngineArgs(t, router, key, map[string]string{})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.JSONEq(t, `{}`, store.vals[key])
}

func TestSystemConfigHandler_Set_EngineModelsRejectsNonObject(t *testing.T) {
	store := &fakeSysConfigStore{vals: map[string]string{}}
	router, _ := newSysConfigRouter(store, &fakeEngineValidatorForSys{})

	body, err := json.Marshal(map[string]string{"value": `["pi"]`})
	require.NoError(t, err)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/system-configs/"+model.SystemConfigKeyEngineModelsBee, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
	assert.Empty(t, store.vals)
}

func TestSystemConfigHandler_Get_ReturnsEngineEfforts(t *testing.T) {
	store := &fakeSysConfigStore{vals: map[string]string{model.SystemConfigKeyEngineEffortsBee: `{"claude":"max"}`}}
	router, _ := newSysConfigRouter(store, &fakeEngineValidatorForSys{})

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/system-configs", nil))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var resp map[string]string
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, `{"claude":"max"}`, resp[model.SystemConfigKeyEngineEffortsBee])
}

func TestSystemConfigHandler_Set_EngineEfforts(t *testing.T) {
	key := model.SystemConfigKeyEngineEffortsBee
	store := &fakeSysConfigStore{vals: map[string]string{key: `{"codex":"low"}`}}
	validator := &fakeEngineValidatorForSys{valid: map[string]bool{"pi": true}}
	router, _ := newSysConfigRouter(store, validator, "pi")

	w := putEngineArgs(t, router, key, map[string]string{"codex": "low", "pi": " high ", "claude": ""})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.JSONEq(t, `{"codex":"low","pi":"high"}`, store.vals[key])

	w = putEngineArgs(t, router, key, map[string]string{"codex": "high"})
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())

	w = putEngineArgs(t, router, key, map[string]string{"pi": "--effort"})
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
	assert.Contains(t, w.Body.String(), `effort must not start with`)

	w = putEngineArgs(t, router, key, map[string]string{"pi": "very high"})
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
	assert.JSONEq(t, `{"codex":"low","pi":"high"}`, store.vals[key])

	w = putEngineArgs(t, router, key, map[string]string{})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.JSONEq(t, `{}`, store.vals[key])
}

func TestSystemConfigHandler_Set_EngineEffortsRejectsNonObject(t *testing.T) {
	store := &fakeSysConfigStore{vals: map[string]string{}}
	router, _ := newSysConfigRouter(store, &fakeEngineValidatorForSys{})

	body, err := json.Marshal(map[string]string{"value": `["high"]`})
	require.NoError(t, err)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/system-configs/"+model.SystemConfigKeyEngineEffortsBee, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
	assert.Contains(t, w.Body.String(), "value must be a JSON object mapping engine to effort")
	assert.Empty(t, store.vals)
}
