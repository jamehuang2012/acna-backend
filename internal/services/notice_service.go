package services

import (
	"context"

	"acna-server/internal/models"
	"acna-server/internal/repositories"
)

type NoticeService struct {
	repo *repositories.NoticeRepository
}

func NewNoticeService(repo *repositories.NoticeRepository) *NoticeService {
	return &NoticeService{repo: repo}
}

func (s *NoticeService) List(ctx context.Context, status string, limit, offset int) ([]models.Notice, error) {
	return s.repo.List(ctx, status, limit, offset)
}

func (s *NoticeService) GetByID(ctx context.Context, id int) (*models.Notice, error) {
	n, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	_ = s.repo.IncrementView(ctx, id)
	return n, nil
}

func (s *NoticeService) Create(ctx context.Context, n *models.Notice) error {
	return s.repo.Create(ctx, n)
}

func (s *NoticeService) Update(ctx context.Context, n *models.Notice) error {
	return s.repo.Update(ctx, n)
}

func (s *NoticeService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}
