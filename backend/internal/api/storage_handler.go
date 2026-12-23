package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/theopenbee/openbee/internal/apperr"
	"github.com/theopenbee/openbee/internal/domain/storage"
)

type storageService interface {
	Usage(ctx context.Context) (storage.Usage, error)
	Settings(ctx context.Context) (storage.Settings, error)
	SaveSettings(ctx context.Context, settings storage.Settings) error
	Clean(ctx context.Context, retentionDays int) (storage.Result, error)
}

type StorageHandler struct {
	service storageService
}

func NewStorageHandler(service storageService) *StorageHandler {
	return &StorageHandler{service: service}
}

func (h *StorageHandler) Usage(c *gin.Context) {
	usage, err := h.service.Usage(c.Request.Context())
	if err != nil {
		respondError(c, http.StatusInternalServerError, err)
		return
	}
	c.JSON(http.StatusOK, usage)
}

func (h *StorageHandler) GetCleanup(c *gin.Context) {
	settings, err := h.service.Settings(c.Request.Context())
	if err != nil {
		respondError(c, http.StatusInternalServerError, err)
		return
	}
	c.JSON(http.StatusOK, settings)
}

func (h *StorageHandler) SetCleanup(c *gin.Context) {
	var req storage.Settings
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err)
		return
	}
	if err := h.service.SaveSettings(c.Request.Context(), req); err != nil {
		h.respondCleanupError(c, err)
		return
	}
	c.JSON(http.StatusOK, req)
}

type runCleanupRequest struct {
	RetentionDays int `json:"retention_days"`
}

func (h *StorageHandler) RunCleanup(c *gin.Context) {
	var req runCleanupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err)
		return
	}
	res, err := h.service.Clean(c.Request.Context(), req.RetentionDays)
	if err != nil {
		h.respondCleanupError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *StorageHandler) respondCleanupError(c *gin.Context, err error) {
	if errors.Is(err, storage.ErrInvalidRetention) {
		respondError(c, http.StatusBadRequest, apperr.New("invalid_retention_days", err.Error()))
		return
	}
	respondError(c, http.StatusInternalServerError, err)
}
