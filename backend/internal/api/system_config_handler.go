package api

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	ai "github.com/theopenbee/openbee/internal/ai"
	"github.com/theopenbee/openbee/internal/domain/enginecfg"
	"github.com/theopenbee/openbee/internal/domain/worker"
	"github.com/theopenbee/openbee/internal/infra/model"
)

type sysConfigStore interface {
	Get(ctx context.Context, key string) (model.SystemConfig, bool, error)
	Set(ctx context.Context, key, value string) error
}

type engineValidatorForSys interface {
	ValidateEngine(name string) error
	ValidateEngineArgs(raw map[string]string) error
	ValidateEngineModels(raw map[string]string) error
	ValidateEngineEfforts(raw map[string]string) error
}

// SystemConfigHandler serves GET /system-configs and PUT /system-configs/:key.
type SystemConfigHandler struct {
	store     sysConfigStore
	validator engineValidatorForSys
	engineCfg *enginecfg.Store
}

func NewSystemConfigHandler(store sysConfigStore, validator engineValidatorForSys, engineCfg *enginecfg.Store) *SystemConfigHandler {
	return &SystemConfigHandler{
		store:     store,
		validator: validator,
		engineCfg: engineCfg,
	}
}

// Get returns all known system config keys as a JSON object.
func (h *SystemConfigHandler) Get(c *gin.Context) {
	ctx := c.Request.Context()
	keys := []string{
		model.SystemConfigKeyEngineArgsBee,
		model.SystemConfigKeyEngineModelsBee,
		model.SystemConfigKeyEngineEffortsBee,
	}
	result := make(map[string]string, len(keys)+1)
	result[model.SystemConfigKeyDefaultEngine] = h.engineCfg.Get()
	for _, key := range keys {
		cfg, found, err := h.store.Get(ctx, key)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if found {
			result[key] = cfg.Value
		} else {
			result[key] = ""
		}
	}
	c.JSON(http.StatusOK, result)
}

type setSystemConfigRequest struct {
	Value string `json:"value"`
}

// Set updates a single system config key.
func (h *SystemConfigHandler) Set(c *gin.Context) {
	key := c.Param("key")
	var req setSystemConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	switch key {
	case model.SystemConfigKeyDefaultEngine:
		if err := h.validator.ValidateEngine(req.Value); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := h.store.Set(c.Request.Context(), key, req.Value); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		h.engineCfg.Set(req.Value)

	case model.SystemConfigKeyEngineArgsBee:
		if req.Value != "" && req.Value != "{}" {
			var raw map[string]string
			if err := json.Unmarshal([]byte(req.Value), &raw); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "value must be a JSON object mapping engine to CLI args string"})
				return
			}
			stored, _, err := h.store.Get(c.Request.Context(), key)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			changed, err := worker.ChangedEngineArgs(stored.Value, raw)
			if err != nil {
				changed = raw
			}
			if err := h.validator.ValidateEngineArgs(changed); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
		}
		if err := h.store.Set(c.Request.Context(), key, req.Value); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

	case model.SystemConfigKeyEngineModelsBee:
		if !h.setEngineValues(c, key, req.Value, "model", h.validator.ValidateEngineModels) {
			return
		}

	case model.SystemConfigKeyEngineEffortsBee:
		if !h.setEngineValues(c, key, req.Value, "effort", h.validator.ValidateEngineEfforts) {
			return
		}

	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "unknown config key"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *SystemConfigHandler) setEngineValues(c *gin.Context, key, value, kind string, validate func(map[string]string) error) bool {
	var raw map[string]string
	if value != "" {
		if err := json.Unmarshal([]byte(value), &raw); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "value must be a JSON object mapping engine to " + kind})
			return false
		}
	}
	stored, _, err := h.store.Get(c.Request.Context(), key)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return false
	}
	next := ai.CleanEngineValues(raw)
	if err := validate(changedValues(ai.ParseEngineValuesJSON(stored.Value), next)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return false
	}
	if err := h.store.Set(c.Request.Context(), key, valuesJSON(next)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return false
	}
	return true
}

func changedValues(stored, next map[string]string) map[string]string {
	changed := make(map[string]string)
	for engine, value := range next {
		if stored[engine] != value {
			changed[engine] = value
		}
	}
	return changed
}

func valuesJSON(values map[string]string) string {
	b, _ := json.Marshal(values)
	return string(b)
}
