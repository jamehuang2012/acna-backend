package services

import (
	"context"

	"acna-server/internal/models"
	"acna-server/internal/repositories"
)

type UserService struct {
	repo *repositories.UserRepository
}

func NewUserService(repo *repositories.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetByID(ctx context.Context, id int) (*models.User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *UserService) List(ctx context.Context, limit, offset int) ([]models.User, error) {
	return s.repo.List(ctx, limit, offset)
}

func (s *UserService) UpdateProfile(ctx context.Context, id int, nickname, avatar, phone string) (*models.User, error) {
	if err := s.repo.UpdateProfile(ctx, id, nickname, avatar, phone); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

func (s *UserService) UpdateRole(ctx context.Context, id int, role string) error {
	return s.repo.UpdateRole(ctx, id, role)
}

func (s *UserService) UpdateStatus(ctx context.Context, id int, status string) error {
	return s.repo.UpdateStatus(ctx, id, status)
}
