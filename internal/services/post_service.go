package services

import (
	"context"

	"acna-server/internal/models"
	"acna-server/internal/repositories"
)

type PostService struct {
	repo *repositories.PostRepository
}

func NewPostService(repo *repositories.PostRepository) *PostService {
	return &PostService{repo: repo}
}

func (s *PostService) List(ctx context.Context, limit, offset int) ([]models.Post, error) {
	return s.repo.List(ctx, limit, offset)
}

func (s *PostService) GetByID(ctx context.Context, id int) (*models.Post, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *PostService) Create(ctx context.Context, p *models.Post) error {
	return s.repo.Create(ctx, p)
}

func (s *PostService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}

func (s *PostService) Like(ctx context.Context, postID, userID int) error {
	return s.repo.Like(ctx, postID, userID)
}

func (s *PostService) Unlike(ctx context.Context, postID, userID int) error {
	return s.repo.Unlike(ctx, postID, userID)
}

func (s *PostService) ListComments(ctx context.Context, postID, limit, offset int) ([]models.PostComment, error) {
	return s.repo.ListComments(ctx, postID, limit, offset)
}

func (s *PostService) CreateComment(ctx context.Context, c *models.PostComment) error {
	return s.repo.CreateComment(ctx, c)
}
