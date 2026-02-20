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

type CommunityHandler struct {
	posts *services.PostService
}

func NewCommunityHandler(posts *services.PostService) *CommunityHandler {
	return &CommunityHandler{posts: posts}
}

// List godoc
// @Summary List Posts
// @Tags posts
// @Produce json
// @Param limit query int false "page size"
// @Param offset query int false "page offset"
// @Success 200 {object} utils.Response
// @Router /posts [get]
func (h *CommunityHandler) List(c *gin.Context) {
	limit, offset := parsePagination(c)
	items, err := h.posts.List(c.Request.Context(), limit, offset)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "failed to list posts")
		return
	}
	utils.Success(c, items)
}

// GetByID godoc
// @Summary Get Post Detail
// @Tags posts
// @Produce json
// @Param id path int true "post id"
// @Success 200 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /posts/{id} [get]
func (h *CommunityHandler) GetByID(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	post, err := h.posts.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusNotFound, "post not found")
			return
		}
		utils.Error(c, http.StatusInternalServerError, "failed to get post")
		return
	}
	if post.Status != "active" {
		utils.Error(c, http.StatusNotFound, "post not found")
		return
	}
	utils.Success(c, post)
}

type createPostRequest struct {
	Content string          `json:"content"`
	Images  json.RawMessage `json:"images"`
}

// Create godoc
// @Summary Create Post
// @Tags posts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body handlers.CreatePostRequestSwagger true "post payload"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /posts [post]
func (h *CommunityHandler) Create(c *gin.Context) {
	uid := middleware.CurrentUserID(c)
	var req createPostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Content == "" {
		utils.Error(c, http.StatusBadRequest, "content is required")
		return
	}
	if len(req.Images) == 0 {
		req.Images = json.RawMessage("[]")
	}
	p := &models.Post{UserID: uid, Content: req.Content, Images: req.Images}
	if err := h.posts.Create(c.Request.Context(), p); err != nil {
		utils.Error(c, http.StatusInternalServerError, "failed to create post")
		return
	}
	utils.Success(c, p)
}

// Delete godoc
// @Summary Delete Post
// @Tags posts
// @Produce json
// @Security BearerAuth
// @Param id path int true "post id"
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Router /posts/{id} [delete]
func (h *CommunityHandler) Delete(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	uid := middleware.CurrentUserID(c)
	role := middleware.CurrentRole(c)

	post, err := h.posts.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusNotFound, "post not found")
			return
		}
		utils.Error(c, http.StatusInternalServerError, "failed to get post")
		return
	}
	if post.UserID != uid && !isOneOf(role, "admin", "president") {
		utils.Error(c, http.StatusForbidden, "permission denied")
		return
	}
	if err := h.posts.Delete(c.Request.Context(), id); err != nil {
		utils.Error(c, http.StatusInternalServerError, "failed to delete post")
		return
	}
	utils.Success(c, gin.H{"id": id})
}

// Like godoc
// @Summary Like Post
// @Tags posts
// @Produce json
// @Security BearerAuth
// @Param id path int true "post id"
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /posts/{id}/like [post]
func (h *CommunityHandler) Like(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	uid := middleware.CurrentUserID(c)
	if err := h.posts.Like(c.Request.Context(), id, uid); err != nil {
		utils.Error(c, http.StatusInternalServerError, "failed to like post")
		return
	}
	utils.Success(c, gin.H{"post_id": id})
}

// Unlike godoc
// @Summary Unlike Post
// @Tags posts
// @Produce json
// @Security BearerAuth
// @Param id path int true "post id"
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /posts/{id}/like [delete]
func (h *CommunityHandler) Unlike(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	uid := middleware.CurrentUserID(c)
	if err := h.posts.Unlike(c.Request.Context(), id, uid); err != nil {
		utils.Error(c, http.StatusInternalServerError, "failed to unlike post")
		return
	}
	utils.Success(c, gin.H{"post_id": id})
}

// ListComments godoc
// @Summary List Post Comments
// @Tags posts
// @Produce json
// @Param id path int true "post id"
// @Param limit query int false "page size"
// @Param offset query int false "page offset"
// @Success 200 {object} utils.Response
// @Router /posts/{id}/comments [get]
func (h *CommunityHandler) ListComments(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	limit, offset := parsePagination(c)
	items, err := h.posts.ListComments(c.Request.Context(), id, limit, offset)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "failed to list comments")
		return
	}
	utils.Success(c, items)
}

type createCommentRequest struct {
	ParentID *int   `json:"parent_id"`
	Content  string `json:"content"`
}

// CreateComment godoc
// @Summary Create Comment
// @Tags posts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "post id"
// @Param request body handlers.CreateCommentRequestSwagger true "comment payload"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /posts/{id}/comments [post]
func (h *CommunityHandler) CreateComment(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	uid := middleware.CurrentUserID(c)
	var req createCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Content == "" {
		utils.Error(c, http.StatusBadRequest, "content is required")
		return
	}
	comment := &models.PostComment{
		PostID:   id,
		UserID:   uid,
		ParentID: req.ParentID,
		Content:  req.Content,
	}
	if err := h.posts.CreateComment(c.Request.Context(), comment); err != nil {
		utils.Error(c, http.StatusInternalServerError, "failed to create comment")
		return
	}
	utils.Success(c, comment)
}
