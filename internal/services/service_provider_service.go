package services

import (
	"context"
	"errors"

	"acna-server/internal/models"
	"acna-server/internal/repositories"
)

type ServiceProviderService struct {
	repo *repositories.ServiceProviderRepository
}

func NewServiceProviderService(repo *repositories.ServiceProviderRepository) *ServiceProviderService {
	return &ServiceProviderService{repo: repo}
}

func (s *ServiceProviderService) List(ctx context.Context, status, category string, limit, offset int) ([]models.ServiceProvider, error) {
	return s.repo.List(ctx, status, category, limit, offset)
}

func (s *ServiceProviderService) GetByID(ctx context.Context, id int) (*models.ServiceProvider, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *ServiceProviderService) Create(ctx context.Context, item *models.ServiceProvider) error {
	if item.Name == "" || item.Category == "" {
		return errors.New("name and category are required")
	}
	if item.Status == "" {
		item.Status = "active"
	}
	return s.repo.Create(ctx, item)
}

func (s *ServiceProviderService) Update(ctx context.Context, item *models.ServiceProvider) error {
	if item.Name == "" || item.Category == "" {
		return errors.New("name and category are required")
	}
	if item.Status == "" {
		item.Status = "active"
	}
	return s.repo.Update(ctx, item)
}

func (s *ServiceProviderService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}
