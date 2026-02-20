package services

import (
	"context"
	"errors"

	"acna-server/internal/models"
	"acna-server/internal/repositories"
)

type ChainService struct {
	repo *repositories.ChainRepository
}

func NewChainService(repo *repositories.ChainRepository) *ChainService {
	return &ChainService{repo: repo}
}

func (s *ChainService) List(ctx context.Context, status string, limit, offset int) ([]models.ChainActivity, error) {
	return s.repo.List(ctx, status, limit, offset)
}

func (s *ChainService) GetByID(ctx context.Context, id int) (*models.ChainActivity, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *ChainService) Create(ctx context.Context, a *models.ChainActivity) error {
	if a.Title == "" {
		return errors.New("title is required")
	}
	if a.MaxCount <= 0 {
		a.MaxCount = 10
	}
	if a.Status == "" {
		a.Status = "active"
	}
	return s.repo.Create(ctx, a)
}

func (s *ChainService) Update(ctx context.Context, a *models.ChainActivity) error {
	if a.Title == "" {
		return errors.New("title is required")
	}
	if a.MaxCount <= 0 {
		return errors.New("max_count must be greater than 0")
	}
	if a.Status == "" {
		a.Status = "active"
	}
	return s.repo.Update(ctx, a)
}

func (s *ChainService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}

func (s *ChainService) Join(ctx context.Context, activityID, userID int, name string, count int) error {
	if name == "" {
		return errors.New("name is required")
	}
	if count <= 0 {
		count = 1
	}
	return s.repo.Join(ctx, activityID, userID, name, count)
}

func (s *ChainService) Unjoin(ctx context.Context, activityID, userID int) error {
	return s.repo.Unjoin(ctx, activityID, userID)
}
