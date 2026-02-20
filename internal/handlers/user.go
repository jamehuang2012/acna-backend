package handlers

import (
	"database/sql"
	"errors"
	"net/http"

	"acna-server/internal/middleware"
	"acna-server/internal/services"
	"acna-server/internal/utils"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	users *services.UserService
}

func NewUserHandler(users *services.UserService) *UserHandler {
	return &UserHandler{users: users}
}

// List godoc
// @Summary List Users
// @Description List users (admin only)
// @Tags users
// @Produce json
// @Security BearerAuth
// @Param limit query int false "page size"
// @Param offset query int false "page offset"
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Router /users [get]
func (h *UserHandler) List(c *gin.Context) {
	if !middleware.RequireRoles(c, "admin") {
		c.Abort()
		return
	}
	limit, offset := parsePagination(c)
	items, err := h.users.List(c.Request.Context(), limit, offset)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "failed to list users")
		return
	}
	utils.Success(c, items)
}

// GetByID godoc
// @Summary Get User By ID
// @Tags users
// @Produce json
// @Security BearerAuth
// @Param id path int true "user id"
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /users/{id} [get]
func (h *UserHandler) GetByID(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	user, err := h.users.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusNotFound, "user not found")
			return
		}
		utils.Error(c, http.StatusInternalServerError, "failed to get user")
		return
	}
	utils.Success(c, user)
}

type updateRoleRequest struct {
	Role string `json:"role"`
}

// UpdateRole godoc
// @Summary Update User Role
// @Description Update role by user id (admin only)
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "user id"
// @Param request body handlers.UpdateUserRoleRequestSwagger true "role payload"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Router /users/{id}/role [put]
func (h *UserHandler) UpdateRole(c *gin.Context) {
	if !middleware.RequireRoles(c, "admin") {
		c.Abort()
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req updateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if !isOneOf(req.Role, "admin", "president", "committee", "member") {
		utils.Error(c, http.StatusBadRequest, "invalid role")
		return
	}
	if err := h.users.UpdateRole(c.Request.Context(), id, req.Role); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusNotFound, "user not found")
			return
		}
		utils.Error(c, http.StatusInternalServerError, "failed to update role")
		return
	}
	utils.Success(c, gin.H{"id": id, "role": req.Role})
}

type updateStatusRequest struct {
	Status string `json:"status"`
}

// UpdateStatus godoc
// @Summary Update User Status
// @Description Update status by user id (admin only)
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "user id"
// @Param request body handlers.UpdateUserStatusRequestSwagger true "status payload"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Router /users/{id}/status [put]
func (h *UserHandler) UpdateStatus(c *gin.Context) {
	if !middleware.RequireRoles(c, "admin") {
		c.Abort()
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req updateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if !isOneOf(req.Status, "active", "banned") {
		utils.Error(c, http.StatusBadRequest, "invalid status")
		return
	}
	if err := h.users.UpdateStatus(c.Request.Context(), id, req.Status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusNotFound, "user not found")
			return
		}
		utils.Error(c, http.StatusInternalServerError, "failed to update status")
		return
	}
	utils.Success(c, gin.H{"id": id, "status": req.Status})
}
