package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	ai "github.com/theopenbee/openbee/internal/ai"
	"github.com/theopenbee/openbee/internal/apperr"
	"github.com/theopenbee/openbee/internal/domain/worker"
	"github.com/theopenbee/openbee/internal/infra/auth"
	"github.com/theopenbee/openbee/internal/infra/model"
	"github.com/theopenbee/openbee/internal/infra/store"
)

func respondWorkerError(c *gin.Context, err error) {
	respondDomainError(c, err, worker.ErrNotFound, worker.ErrValidation, "worker_not_found", "worker_validation")
}

type createWorkerRequest struct {
	Name             string            `json:"name" binding:"required"`
	Engine           string            `json:"engine"`
	Description      string            `json:"description"`
	Constraints      string            `json:"constraints"`
	WorkDir          string            `json:"work_dir"`
	PermissionScopes string            `json:"permission_scopes"`
	EngineArgs       map[string]string `json:"engine_args"`
	EngineModels     map[string]string `json:"engine_models"`
	EngineEfforts    map[string]string `json:"engine_efforts"`
	Avatar           string            `json:"avatar"`
}

type workerResponse struct {
	ID               string             `json:"id"`
	Name             string             `json:"name"`
	Description      string             `json:"description"`
	Constraints      string             `json:"constraints"`
	WorkDir          string             `json:"work_dir"`
	Engine           string             `json:"engine"`
	EngineArgs       map[string]string  `json:"engine_args"`
	EngineModels     map[string]string  `json:"engine_models"`
	EngineEfforts    map[string]string  `json:"engine_efforts"`
	Status           model.WorkerStatus `json:"status"`
	PermissionScopes string             `json:"permission_scopes"`
	Avatar           string             `json:"avatar"`
	CreatedAt        int64              `json:"created_at"`
	UpdatedAt        int64              `json:"updated_at"`
}

func parseWorkerEngineMap(raw string) (map[string]string, error) {
	if raw == "" || raw == "{}" {
		return map[string]string{}, nil
	}
	var parsed map[string]string
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return nil, err
	}
	return parsed, nil
}

func toWorkerResponse(w model.Worker) (workerResponse, error) {
	engineArgs, err := parseWorkerEngineMap(w.EngineArgs)
	if err != nil {
		return workerResponse{}, fmt.Errorf("parse worker %s engine_args: %w", w.ID, err)
	}
	engineModels, err := parseWorkerEngineMap(w.EngineModels)
	if err != nil {
		return workerResponse{}, fmt.Errorf("parse worker %s engine_models: %w", w.ID, err)
	}
	engineEfforts, err := parseWorkerEngineMap(w.EngineEfforts)
	if err != nil {
		return workerResponse{}, fmt.Errorf("parse worker %s engine_efforts: %w", w.ID, err)
	}
	return workerResponse{
		ID:               w.ID,
		Name:             w.Name,
		Description:      w.Description,
		Constraints:      w.Constraints,
		WorkDir:          w.WorkDir,
		Engine:           w.Engine,
		EngineArgs:       engineArgs,
		EngineModels:     engineModels,
		EngineEfforts:    engineEfforts,
		Status:           w.Status,
		PermissionScopes: w.PermissionScopes,
		Avatar:           w.Avatar,
		CreatedAt:        w.CreatedAt,
		UpdatedAt:        w.UpdatedAt,
	}, nil
}

func (h *WorkerHandler) response(w model.Worker) (workerResponse, error) {
	resp, err := toWorkerResponse(w)
	if err != nil {
		return workerResponse{}, err
	}
	if !h.manager.HasAvatar(resp.Avatar) {
		resp.Avatar = ""
	}
	return resp, nil
}

type WorkerChatCleaner interface {
	DeleteWorkerChats(ctx context.Context, w model.Worker) error
}

type WorkerHandler struct {
	workers  *store.WorkerStore
	manager  *worker.Manager
	chats    WorkerChatCleaner
	language string
}

func NewWorkerHandler(ws *store.WorkerStore, mgr *worker.Manager, chats WorkerChatCleaner, lang string) *WorkerHandler {
	return &WorkerHandler{workers: ws, manager: mgr, chats: chats, language: lang}
}

func (h *WorkerHandler) Create(c *gin.Context) {
	var req createWorkerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := auth.ValidatePermissionScopes(req.PermissionScopes); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.manager.ValidateEngine(req.Engine); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.manager.ValidateEngineArgs(req.EngineArgs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var engineArgsJSON string
	if len(req.EngineArgs) > 0 {
		b, _ := json.Marshal(req.EngineArgs)
		engineArgsJSON = string(b)
	} else {
		engineArgsJSON = "{}"
	}

	w, err := h.manager.CreateWorker(worker.CreateWorkerParams{
		Name:             req.Name,
		Engine:           req.Engine,
		Description:      req.Description,
		Constraints:      req.Constraints,
		WorkDir:          req.WorkDir,
		PermissionScopes: req.PermissionScopes,
		EngineArgs:       engineArgsJSON,
		EngineModels:     req.EngineModels,
		EngineEfforts:    req.EngineEfforts,
		Avatar:           req.Avatar,
	})
	if err != nil {
		respondWorkerError(c, err)
		return
	}
	resp, err := h.response(w)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, resp)
}

func (h *WorkerHandler) List(c *gin.Context) {
	workers, err := h.workers.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resp := make([]workerResponse, 0, len(workers))
	for _, w := range workers {
		item, convErr := h.response(w)
		if convErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": convErr.Error()})
			return
		}
		resp = append(resp, item)
	}
	c.JSON(http.StatusOK, resp)
}

func (h *WorkerHandler) Get(c *gin.Context) {
	w, err := h.workers.GetByID(c.Param("id"))
	if err != nil {
		respondError(c, http.StatusNotFound, apperr.New("worker_not_found", "worker not found"))
		return
	}
	resp, convErr := h.response(w)
	if convErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": convErr.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *WorkerHandler) Update(c *gin.Context) {
	var req worker.UpdateWorkerParams
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	w, err := h.manager.UpdateWorker(c.Param("id"), req)
	if err != nil {
		respondWorkerError(c, err)
		return
	}
	resp, convErr := h.response(w)
	if convErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": convErr.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *WorkerHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	deleteWorkDir := c.Query("delete_work_dir") == "true"
	w, err := h.workers.GetByID(id)
	if err != nil {
		respondError(c, http.StatusNotFound, apperr.New("worker_not_found", "worker not found"))
		return
	}
	if err := h.chats.DeleteWorkerChats(c.Request.Context(), w); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if err := h.manager.DeleteWorker(id, deleteWorkDir); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

func (h *WorkerHandler) RandomName(c *gin.Context) {
	pool := worker.NamePool(h.language)
	names, err := h.workers.ListNames()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	used := make(map[string]struct{}, len(names))
	for _, n := range names {
		used[n] = struct{}{}
	}
	name, ok := worker.PickRandomName(pool, used)
	if !ok {
		c.JSON(http.StatusOK, gin.H{"exhausted": true})
		return
	}
	c.JSON(http.StatusOK, gin.H{"name": name})
}

func (h *WorkerHandler) EngineModels(c *gin.Context) {
	var list ai.ModelList
	var err error
	if beeID := c.Query("bee_id"); beeID != "" {
		list, err = h.manager.BeeEngineModels(c.Request.Context(), c.Param("id"), beeID)
	} else {
		list, err = h.manager.EngineModels(c.Request.Context(), c.Param("id"), c.Query("worker_id"))
	}
	var modelsErr *worker.EngineModelsError
	switch {
	case err == nil:
		c.JSON(http.StatusOK, list)
	case ai.IsEngineMissing(err):
		respondError(c, http.StatusNotFound, apperr.New("engine_not_found", err.Error()))
	case errors.Is(err, worker.ErrNotFound):
		respondError(c, http.StatusNotFound, apperr.New("worker_not_found", "worker not found"))
	case errors.As(err, &modelsErr):
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
	default:
		respondError(c, http.StatusInternalServerError, err)
	}
}
