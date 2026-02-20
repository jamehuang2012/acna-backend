package services

import (
	"context"
	"database/sql"
	"errors"

	"acna-server/internal/models"
	"acna-server/internal/repositories"
)

type AuthService struct {
	users *repositories.UserRepository
	jwt   *JWTService
}

type LoginResult struct {
	Token string       `json:"token"`
	User  *models.User `json:"user"`
}

func NewAuthService(users *repositories.UserRepository, jwt *JWTService) *AuthService {
	return &AuthService{users: users, jwt: jwt}
}

func (s *AuthService) Login(ctx context.Context, openid, nickname, avatar string) (*LoginResult, error) {
	if openid == "" {
		return nil, errors.New("openid is required")
	}
	user, err := s.users.LoginByOpenID(ctx, openid, nickname, avatar)
	if err != nil {
		return nil, err
	}
	if user.Status == "banned" {
		return nil, errors.New("user is banned")
	}
	token, err := s.jwt.Generate(user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	return &LoginResult{Token: token, User: user}, nil
}

func (s *AuthService) Register(ctx context.Context, user *models.User) error {
	if user.OpenID == "" {
		return errors.New("openid is required")
	}
	_, err := s.users.GetByOpenID(ctx, user.OpenID)
	if err == nil {
		return errors.New("user already exists")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	return s.users.Create(ctx, user)
}
