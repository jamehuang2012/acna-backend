package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"acna-server/internal/middleware"
	"acna-server/internal/models"
	"acna-server/internal/repositories"
	"acna-server/internal/services"
	"acna-server/internal/utils"

	"github.com/gin-gonic/gin"
)

type ChainHandler struct {
	chains *services.ChainService
}

func NewChainHandler(chains *services.ChainService) *ChainHandler {
	return &ChainHandler{chains: chains}
}

// List godoc
// @Summary List Chain Activities
// @Tags chains
// @Produce json
// @Param limit query int false "page size"
// @Param offset query int false "page offset"
// @Success 200 {object} utils.Response
// @Router /chains [get]
func (h *ChainHandler) List(c *gin.Context) {
	limit, offset := parsePagination(c)
	items, err := h.chains.List(c.Request.Context(), "active", limit, offset)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "failed to list activities")
		return
	}
	utils.Success(c, items)
}

// GetByID godoc
// @Summary Get Chain Activity Detail
// @Tags chains
// @Produce json
// @Param id path int true "activity id"
// @Success 200 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /chains/{id} [get]
func (h *ChainHandler) GetByID(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	item, err := h.chains.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusNotFound, "activity not found")
			return
		}
		utils.Error(c, http.StatusInternalServerError, "failed to get activity")
		return
	}
	if item.Status != "active" {
		utils.Error(c, http.StatusNotFound, "activity not found")
		return
	}
	utils.Success(c, item)
}

type chainRequest struct {
	Title       string  `json:"title"`
	Type        string  `json:"type"`
	Description string  `json:"description"`
	MaxCount    int     `json:"max_count"`
	EndTime     *string `json:"end_time"`
	Status      string  `json:"status"`
}

func parseOptionalTime(v *string) (*time.Time, error) {
	if v == nil || *v == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, *v)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// Create godoc
// @Summary Create Chain Activity
// @Tags chains
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body handlers.ChainRequestSwagger true "activity payload"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /chains [post]
func (h *ChainHandler) Create(c *gin.Context) {
	uid := middleware.CurrentUserID(c)
	var req chainRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Status != "" && !isOneOf(req.Status, "active", "completed", "cancelled") {
		utils.Error(c, http.StatusBadRequest, "invalid status")
		return
	}
	endTime, err := parseOptionalTime(req.EndTime)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid end_time, expected RFC3339")
		return
	}
	item := &models.ChainActivity{
		Title:       req.Title,
		Type:        req.Type,
		Description: req.Description,
		MaxCount:    req.MaxCount,
		CreatorID:   uid,
		EndTime:     endTime,
		Status:      req.Status,
	}
	if err := h.chains.Create(c.Request.Context(), item); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.Success(c, item)
}

// Update godoc
// @Summary Update Chain Activity
// @Tags chains
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "activity id"
// @Param request body handlers.ChainRequestSwagger true "activity payload"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Router /chains/{id} [put]
func (h *ChainHandler) Update(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	uid := middleware.CurrentUserID(c)
	role := middleware.CurrentRole(c)

	existing, err := h.chains.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusNotFound, "activity not found")
			return
		}
		utils.Error(c, http.StatusInternalServerError, "failed to get activity")
		return
	}
	if existing.CreatorID != uid && !isOneOf(role, "admin", "president") {
		utils.Error(c, http.StatusForbidden, "permission denied")
		return
	}

	var req chainRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if !isOneOf(req.Status, "active", "completed", "cancelled") {
		utils.Error(c, http.StatusBadRequest, "invalid status")
		return
	}
	endTime, err := parseOptionalTime(req.EndTime)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid end_time, expected RFC3339")
		return
	}
	item := &models.ChainActivity{
		ID:          id,
		Title:       req.Title,
		Type:        req.Type,
		Description: req.Description,
		MaxCount:    req.MaxCount,
		EndTime:     endTime,
		Status:      req.Status,
	}
	if err := h.chains.Update(c.Request.Context(), item); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusNotFound, "activity not found")
			return
		}
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// Delete godoc
// @Summary Delete Chain Activity
// @Tags chains
// @Produce json
// @Security BearerAuth
// @Param id path int true "activity id"
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Router /chains/{id} [delete]
func (h *ChainHandler) Delete(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	uid := middleware.CurrentUserID(c)
	role := middleware.CurrentRole(c)

	existing, err := h.chains.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusNotFound, "activity not found")
			return
		}
		utils.Error(c, http.StatusInternalServerError, "failed to get activity")
		return
	}
	if existing.CreatorID != uid && !isOneOf(role, "admin", "president") {
		utils.Error(c, http.StatusForbidden, "permission denied")
		return
	}

	if err := h.chains.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusNotFound, "activity not found")
			return
		}
		utils.Error(c, http.StatusInternalServerError, "failed to delete activity")
		return
	}
	utils.Success(c, gin.H{"id": id})
}

type joinChainRequest struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// Join godoc
// @Summary Join Chain Activity
// @Tags chains
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "activity id"
// @Param request body handlers.JoinChainRequestSwagger true "join payload"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /chains/{id}/join [post]
func (h *ChainHandler) Join(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	uid := middleware.CurrentUserID(c)
	var req joinChainRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.chains.Join(c.Request.Context(), id, uid, req.Name, req.Count); err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			utils.Error(c, http.StatusNotFound, "activity not found")
		case errors.Is(err, repositories.ErrAlreadyJoined):
			utils.Error(c, http.StatusConflict, "already joined")
		case errors.Is(err, repositories.ErrChainFull):
			utils.Error(c, http.StatusConflict, "activity is full")
		case errors.Is(err, repositories.ErrChainClosed):
			utils.Error(c, http.StatusBadRequest, "activity is not active")
		default:
			utils.Error(c, http.StatusBadRequest, err.Error())
		}
		return
	}
	utils.Success(c, gin.H{"activity_id": id})
}

// Unjoin godoc
// @Summary Cancel Join Chain Activity
// @Tags chains
// @Produce json
// @Security BearerAuth
// @Param id path int true "activity id"
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /chains/{id}/join [delete]
func (h *ChainHandler) Unjoin(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	uid := middleware.CurrentUserID(c)
	if err := h.chains.Unjoin(c.Request.Context(), id, uid); err != nil {
		switch {
		case errors.Is(err, repositories.ErrNotJoined):
			utils.Error(c, http.StatusBadRequest, "not joined")
		default:
			utils.Error(c, http.StatusInternalServerError, "failed to unjoin activity")
		}
		return
	}
	utils.Success(c, gin.H{"activity_id": id})
}
