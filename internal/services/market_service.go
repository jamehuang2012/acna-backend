package services

import (
	"context"
	"errors"

	"acna-server/internal/models"
	"acna-server/internal/repositories"
)

type MarketService struct {
	repo *repositories.MarketRepository
}

func NewMarketService(repo *repositories.MarketRepository) *MarketService {
	return &MarketService{repo: repo}
}

func (s *MarketService) List(ctx context.Context, status, category string, limit, offset int) ([]models.MarketItem, error) {
	return s.repo.List(ctx, status, category, limit, offset)
}

func (s *MarketService) GetByID(ctx context.Context, id int) (*models.MarketItem, error) {
	item, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	_ = s.repo.IncrementView(ctx, id)
	return item, nil
}

func (s *MarketService) Create(ctx context.Context, item *models.MarketItem) error {
	if item.Title == "" {
		return errors.New("title is required")
	}
	if item.Status == "" {
		item.Status = "active"
	}
	if item.Currency == "" {
		item.Currency = "CAD"
	}
	return s.repo.Create(ctx, item)
}

func (s *MarketService) Update(ctx context.Context, item *models.MarketItem) error {
	if item.Title == "" {
		return errors.New("title is required")
	}
	if item.Currency == "" {
		item.Currency = "CAD"
	}
	if item.Status == "" {
		item.Status = "active"
	}
	return s.repo.Update(ctx, item)
}

func (s *MarketService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}

func (s *MarketService) Favorite(ctx context.Context, itemID, userID int) error {
	return s.repo.Favorite(ctx, itemID, userID)
}

func (s *MarketService) Unfavorite(ctx context.Context, itemID, userID int) error {
	return s.repo.Unfavorite(ctx, itemID, userID)
}
