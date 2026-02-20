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

type NoticeHandler struct {
	notices *services.NoticeService
}

func NewNoticeHandler(notices *services.NoticeService) *NoticeHandler {
	return &NoticeHandler{notices: notices}
}

// List godoc
// @Summary List Published Notices
// @Tags notices
// @Produce json
// @Param limit query int false "page size"
// @Param offset query int false "page offset"
// @Success 200 {object} utils.Response
// @Router /notices [get]
func (h *NoticeHandler) List(c *gin.Context) {
	limit, offset := parsePagination(c)
	items, err := h.notices.List(c.Request.Context(), "published", limit, offset)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "failed to list notices")
		return
	}
	utils.Success(c, items)
}

// GetByID godoc
// @Summary Get Notice Detail
// @Tags notices
// @Produce json
// @Param id path int true "notice id"
// @Success 200 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /notices/{id} [get]
func (h *NoticeHandler) GetByID(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	n, err := h.notices.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusNotFound, "notice not found")
			return
		}
		utils.Error(c, http.StatusInternalServerError, "failed to get notice")
		return
	}
	if n.Status != "published" {
		utils.Error(c, http.StatusNotFound, "notice not found")
		return
	}
	utils.Success(c, n)
}

type noticeRequest struct {
	Title      string `json:"title"`
	Content    string `json:"content"`
	CoverImage string `json:"cover_image"`
	Status     string `json:"status"`
}

// Create godoc
// @Summary Create Notice
// @Tags notices
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body handlers.NoticeRequestSwagger true "notice payload"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Router /notices [post]
func (h *NoticeHandler) Create(c *gin.Context) {
	if !middleware.RequireRoles(c, "admin", "president", "committee") {
		c.Abort()
		return
	}
	uid := middleware.CurrentUserID(c)
	var req noticeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Title == "" || req.Content == "" {
		utils.Error(c, http.StatusBadRequest, "title and content are required")
		return
	}
	if req.Status == "" {
		req.Status = "draft"
	}
	if !isOneOf(req.Status, "draft", "published") {
		utils.Error(c, http.StatusBadRequest, "invalid status")
		return
	}
	n := &models.Notice{
		Title:      req.Title,
		Content:    req.Content,
		CoverImage: req.CoverImage,
		AuthorID:   uid,
		Status:     req.Status,
	}
	if err := h.notices.Create(c.Request.Context(), n); err != nil {
		utils.Error(c, http.StatusInternalServerError, "failed to create notice")
		return
	}
	utils.Success(c, n)
}

// Update godoc
// @Summary Update Notice
// @Tags notices
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "notice id"
// @Param request body handlers.NoticeRequestSwagger true "notice payload"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Router /notices/{id} [put]
func (h *NoticeHandler) Update(c *gin.Context) {
	if !middleware.RequireRoles(c, "admin", "president", "committee") {
		c.Abort()
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req noticeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Title == "" || req.Content == "" || !isOneOf(req.Status, "draft", "published") {
		utils.Error(c, http.StatusBadRequest, "invalid request fields")
		return
	}
	n := &models.Notice{ID: id, Title: req.Title, Content: req.Content, CoverImage: req.CoverImage, Status: req.Status}
	if err := h.notices.Update(c.Request.Context(), n); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusNotFound, "notice not found")
			return
		}
		utils.Error(c, http.StatusInternalServerError, "failed to update notice")
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// Delete godoc
// @Summary Delete Notice
// @Tags notices
// @Produce json
// @Security BearerAuth
// @Param id path int true "notice id"
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Router /notices/{id} [delete]
func (h *NoticeHandler) Delete(c *gin.Context) {
	if !middleware.RequireRoles(c, "admin", "president", "committee") {
		c.Abort()
		return
	}
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.notices.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusNotFound, "notice not found")
			return
		}
		utils.Error(c, http.StatusInternalServerError, "failed to delete notice")
		return
	}
	utils.Success(c, gin.H{"id": id})
}
