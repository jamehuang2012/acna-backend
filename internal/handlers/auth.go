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

type AuthHandler struct {
	auth  *services.AuthService
	users *services.UserService
}

func NewAuthHandler(auth *services.AuthService, users *services.UserService) *AuthHandler {
	return &AuthHandler{auth: auth, users: users}
}

type loginRequest struct {
	OpenID   string `json:"openid"`
	Code     string `json:"code"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar_url"`
}

// Login godoc
// @Summary WeChat Login
// @Description Login with openid or mini-program code
// @Tags auth
// @Accept json
// @Produce json
// @Param request body handlers.LoginRequestSwagger true "login payload"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}
	openid := req.OpenID
	if openid == "" && req.Code != "" {
		openid = "code:" + req.Code
	}
	res, err := h.auth.Login(c.Request.Context(), openid, req.Nickname, req.Avatar)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.Success(c, res)
}

type registerRequest struct {
	OpenID    string `json:"openid"`
	UnionID   string `json:"unionid"`
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url"`
	Phone     string `json:"phone"`
}

// Register godoc
// @Summary Register User
// @Description Create a user account with openid
// @Tags auth
// @Accept json
// @Produce json
// @Param request body handlers.RegisterRequestSwagger true "register payload"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Router /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}

	u := &models.User{
		OpenID:    req.OpenID,
		UnionID:   req.UnionID,
		Nickname:  req.Nickname,
		AvatarURL: req.AvatarURL,
		Phone:     req.Phone,
	}
	if err := h.auth.Register(c.Request.Context(), u); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.Success(c, u)
}

// Profile godoc
// @Summary Get My Profile
// @Description Get current authenticated user profile
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /auth/profile [get]
func (h *AuthHandler) Profile(c *gin.Context) {
	uid := middleware.CurrentUserID(c)
	user, err := h.users.GetByID(c.Request.Context(), uid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusNotFound, "user not found")
			return
		}
		utils.Error(c, http.StatusInternalServerError, "failed to fetch user")
		return
	}
	utils.Success(c, user)
}

type updateProfileRequest struct {
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url"`
	Phone     string `json:"phone"`
}

// UpdateProfile godoc
// @Summary Update My Profile
// @Description Update current authenticated user profile
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body handlers.UpdateProfileRequestSwagger true "profile payload"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /auth/profile [put]
func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	uid := middleware.CurrentUserID(c)
	var req updateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}
	user, err := h.users.UpdateProfile(c.Request.Context(), uid, req.Nickname, req.AvatarURL, req.Phone)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.Error(c, http.StatusNotFound, "user not found")
			return
		}
		utils.Error(c, http.StatusInternalServerError, "failed to update profile")
		return
	}
	utils.Success(c, user)
}
