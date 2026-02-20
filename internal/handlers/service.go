package handlers

import (
	"database/sql"
	"errors"
	"net/http"

	"acna-server/internal/middleware"
	"acna-server/internal/models"
	"acna-server/internal/services"
	"acna-server/internal/utils"

	"github.com/gin-gonic/gin"
)

type ServiceProviderHandler struct {
	providers *services.ServiceProviderService
}

func NewServiceProviderHandler(providers *services.ServiceProviderService) *ServiceProviderHandler {
	return &ServiceProviderHandler{providers: providers}
}

// List godoc
// @Summary List Service Providers
// @Tags services
// @Produce json
// @Param category query string false "category"
// @Param limit query int false "page size"
// @Param offset query int false "page offset"
// @Success 200 {object} utils.Response
// @Router /services [get]
func (h *ServiceProviderHandler) List(c *gin.Context) {
	limit, offset := parsePagination(c)
	category := c.Query("category")
	items, err := h.providers.List(c.Request.Context(), "active", category, limit, offset)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "failed to list providers")
		return
	}
	utils.Success(c, items)
}

// GetByID godoc
// @Summary Get Service Provider Detail
// @Tags services
// @Produce json
// @Param id path int true "provider id"
// @Success 200 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /services/{id} [get]
func (h *ServiceProviderHandler) GetByID(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	item, err := h.providers.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusNotFound, "provider not found")
			return
		}
		utils.Error(c, http.StatusInternalServerError, "failed to get provider")
		return
	}
	if item.Status != "active" {
		utils.Error(c, http.StatusNotFound, "provider not found")
		return
	}
	utils.Success(c, item)
}

type serviceProviderRequest struct {
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	Phone       string  `json:"phone"`
	Address     string  `json:"address"`
	Description string  `json:"description"`
	Rating      float64 `json:"rating"`
	ServiceTime string  `json:"service_time"`
	Status      string  `json:"status"`
}

// Create godoc
// @Summary Create Service Provider
// @Tags services
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body handlers.ServiceProviderRequestSwagger true "provider payload"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Router /services [post]
func (h *ServiceProviderHandler) Create(c *gin.Context) {
	if !middleware.RequireRoles(c, "admin", "president", "committee") {
		c.Abort()
		return
	}
	var req serviceProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Status != "" && !isOneOf(req.Status, "active", "inactive") {
		utils.Error(c, http.StatusBadRequest, "invalid status")
		return
	}
	item := &models.ServiceProvider{
		Name:        req.Name,
		Category:    req.Category,
		Phone:       req.Phone,
		Address:     req.Address,
		Description: req.Description,
		Rating:      req.Rating,
		ServiceTime: req.ServiceTime,
		Status:      req.Status,
	}
	if err := h.providers.Create(c.Request.Context(), item); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.Success(c, item)
}

// Update godoc
// @Summary Update Service Provider
// @Tags services
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "provider id"
// @Param request body handlers.ServiceProviderRequestSwagger true "provider payload"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Router /services/{id} [put]
func (h *ServiceProviderHandler) Update(c *gin.Context) {
	if !middleware.RequireRoles(c, "admin", "president", "committee") {
		c.Abort()
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req serviceProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if !isOneOf(req.Status, "active", "inactive") {
		utils.Error(c, http.StatusBadRequest, "invalid status")
		return
	}
	item := &models.ServiceProvider{
		ID:          id,
		Name:        req.Name,
		Category:    req.Category,
		Phone:       req.Phone,
		Address:     req.Address,
		Description: req.Description,
		Rating:      req.Rating,
		ServiceTime: req.ServiceTime,
		Status:      req.Status,
	}
	if err := h.providers.Update(c.Request.Context(), item); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusNotFound, "provider not found")
			return
		}
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// Delete godoc
// @Summary Delete Service Provider
// @Tags services
// @Produce json
// @Security BearerAuth
// @Param id path int true "provider id"
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Router /services/{id} [delete]
func (h *ServiceProviderHandler) Delete(c *gin.Context) {
	if !middleware.RequireRoles(c, "admin", "president", "committee") {
		c.Abort()
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.providers.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusNotFound, "provider not found")
			return
		}
		utils.Error(c, http.StatusInternalServerError, "failed to delete provider")
		return
	}
	utils.Success(c, gin.H{"id": id})
}
