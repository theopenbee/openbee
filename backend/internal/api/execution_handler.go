package api

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/theopenbee/openbee/internal/apperr"
	"github.com/theopenbee/openbee/internal/domain/execution"
	"github.com/theopenbee/openbee/internal/infra/auth"
)

type ExecutionHandler struct {
	service *execution.Service
}

func NewExecutionHandler(service *execution.Service) *ExecutionHandler {
	return &ExecutionHandler{service: service}
}

func (h *ExecutionHandler) WorkerTasks(c *gin.Context) {
	limit := execution.DefaultTaskLimit
	if raw := c.Query("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 || n > execution.MaxTaskLimit {
			respondError(c, http.StatusBadRequest, apperr.New("invalid_limit", "limit must be between 1 and "+strconv.Itoa(execution.MaxTaskLimit)))
			return
		}
		limit = n
	}
	tasks, err := h.service.WorkerTasks(c.Request.Context(), auth.UserID(c), execution.TaskQuery{
		WorkerID: c.Param("id"), Types: c.Query("type"), Statuses: c.Query("status"), Limit: limit,
	})
	if err != nil {
		respondError(c, http.StatusInternalServerError, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": tasks})
}

func (h *ExecutionHandler) Get(c *gin.Context) {
	detail, err := h.service.Detail(c.Request.Context(), auth.UserID(c), c.Param("id"))
	switch {
	case err == nil:
		c.JSON(http.StatusOK, detail)
	case errors.Is(err, execution.ErrNotFound):
		respondError(c, http.StatusNotFound, apperr.New("execution_not_found", err.Error()))
	default:
		respondError(c, http.StatusInternalServerError, err)
	}
}
