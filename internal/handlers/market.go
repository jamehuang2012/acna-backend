package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"acna-server/internal/middleware"
	"acna-server/internal/models"
	"acna-server/internal/services"
	"acna-server/internal/utils"

	"github.com/gin-gonic/gin"
)

type MarketHandler struct {
	market *services.MarketService
}

func NewMarketHandler(market *services.MarketService) *MarketHandler {
	return &MarketHandler{market: market}
}

// List godoc
// @Summary List Market Items
// @Tags market
// @Produce json
// @Param category query string false "category"
// @Param limit query int false "page size"
// @Param offset query int false "page offset"
// @Success 200 {object} utils.Response
// @Router /market/items [get]
func (h *MarketHandler) List(c *gin.Context) {
	limit, offset := parsePagination(c)
	category := c.Query("category")
	items, err := h.market.List(c.Request.Context(), "active", category, limit, offset)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "failed to list items")
		return
	}
	utils.Success(c, items)
}

// GetByID godoc
// @Summary Get Market Item Detail
// @Tags market
// @Produce json
// @Param id path int true "item id"
// @Success 200 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /market/items/{id} [get]
func (h *MarketHandler) GetByID(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	item, err := h.market.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusNotFound, "item not found")
			return
		}
		utils.Error(c, http.StatusInternalServerError, "failed to get item")
		return
	}
	if item.Status == "removed" {
		utils.Error(c, http.StatusNotFound, "item not found")
		return
	}
	utils.Success(c, item)
}

type marketRequest struct {
	Title        string          `json:"title"`
	Price        *float64        `json:"price"`
	Currency     string          `json:"currency"`
	Category     string          `json:"category"`
	Description  string          `json:"description"`
	Images       json.RawMessage `json:"images"`
	Location     string          `json:"location"`
	ContactPhone string          `json:"contact_phone"`
	Status       string          `json:"status"`
}

// Create godoc
// @Summary Create Market Item
// @Tags market
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body handlers.MarketRequestSwagger true "market payload"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /market/items [post]
func (h *MarketHandler) Create(c *gin.Context) {
	uid := middleware.CurrentUserID(c)
	var req marketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Status != "" && !isOneOf(req.Status, "active", "sold", "removed") {
		utils.Error(c, http.StatusBadRequest, "invalid status")
		return
	}
	if len(req.Images) == 0 {
		req.Images = json.RawMessage("[]")
	}
	item := &models.MarketItem{
		UserID:       uid,
		Title:        req.Title,
		Price:        req.Price,
		Currency:     req.Currency,
		Category:     req.Category,
		Description:  req.Description,
		Images:       req.Images,
		Location:     req.Location,
		ContactPhone: req.ContactPhone,
		Status:       req.Status,
	}
	if err := h.market.Create(c.Request.Context(), item); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.Success(c, item)
}

// Update godoc
// @Summary Update Market Item
// @Tags market
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "item id"
// @Param request body handlers.MarketRequestSwagger true "market payload"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Router /market/items/{id} [put]
func (h *MarketHandler) Update(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	uid := middleware.CurrentUserID(c)
	role := middleware.CurrentRole(c)

	existing, err := h.market.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusNotFound, "item not found")
			return
		}
		utils.Error(c, http.StatusInternalServerError, "failed to get item")
		return
	}
	if existing.UserID != uid && !isOneOf(role, "admin", "president") {
		utils.Error(c, http.StatusForbidden, "permission denied")
		return
	}

	var req marketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if !isOneOf(req.Status, "active", "sold", "removed") {
		utils.Error(c, http.StatusBadRequest, "invalid status")
		return
	}
	item := &models.MarketItem{
		ID:           id,
		Title:        req.Title,
		Price:        req.Price,
		Currency:     req.Currency,
		Category:     req.Category,
		Description:  req.Description,
		Images:       req.Images,
		Location:     req.Location,
		ContactPhone: req.ContactPhone,
		Status:       req.Status,
	}
	if err := h.market.Update(c.Request.Context(), item); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusNotFound, "item not found")
			return
		}
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// Delete godoc
// @Summary Delete Market Item
// @Tags market
// @Produce json
// @Security BearerAuth
// @Param id path int true "item id"
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Router /market/items/{id} [delete]
func (h *MarketHandler) Delete(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	uid := middleware.CurrentUserID(c)
	role := middleware.CurrentRole(c)

	existing, err := h.market.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusNotFound, "item not found")
			return
		}
		utils.Error(c, http.StatusInternalServerError, "failed to get item")
		return
	}
	if existing.UserID != uid && !isOneOf(role, "admin", "president") {
		utils.Error(c, http.StatusForbidden, "permission denied")
		return
	}

	if err := h.market.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusNotFound, "item not found")
			return
		}
		utils.Error(c, http.StatusInternalServerError, "failed to delete item")
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// Favorite godoc
// @Summary Favorite Market Item
// @Tags market
// @Produce json
// @Security BearerAuth
// @Param id path int true "item id"
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /market/items/{id}/favorite [post]
func (h *MarketHandler) Favorite(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	uid := middleware.CurrentUserID(c)
	if err := h.market.Favorite(c.Request.Context(), id, uid); err != nil {
		utils.Error(c, http.StatusInternalServerError, "failed to favorite item")
		return
	}
	utils.Success(c, gin.H{"item_id": id})
}

// Unfavorite godoc
// @Summary Unfavorite Market Item
// @Tags market
// @Produce json
// @Security BearerAuth
// @Param id path int true "item id"
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /market/items/{id}/favorite [delete]
func (h *MarketHandler) Unfavorite(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	uid := middleware.CurrentUserID(c)
	if err := h.market.Unfavorite(c.Request.Context(), id, uid); err != nil {
		utils.Error(c, http.StatusInternalServerError, "failed to unfavorite item")
		return
	}
	utils.Success(c, gin.H{"item_id": id})
}
