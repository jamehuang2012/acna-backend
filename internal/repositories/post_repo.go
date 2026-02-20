package repositories

import (
	"context"
	"database/sql"
	"encoding/json"

	"acna-server/internal/models"
)

type PostRepository struct {
	db *sql.DB
}

func NewPostRepository(db *sql.DB) *PostRepository {
	return &PostRepository{db: db}
}

func (r *PostRepository) List(ctx context.Context, limit, offset int) ([]models.Post, error) {
	q := `
SELECT id, user_id, content, images, likes_count, comments_count, status, created_at, updated_at
FROM community_posts
WHERE status = 'active'
ORDER BY created_at DESC
LIMIT $1 OFFSET $2`
	rows, err := r.db.QueryContext(ctx, q, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.Post, 0)
	for rows.Next() {
		p, err := scanPost(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *p)
	}
	return items, rows.Err()
}

func (r *PostRepository) GetByID(ctx context.Context, id int) (*models.Post, error) {
	q := `
SELECT id, user_id, content, images, likes_count, comments_count, status, created_at, updated_at
FROM community_posts WHERE id = $1`
	return scanPost(r.db.QueryRowContext(ctx, q, id))
}

func (r *PostRepository) Create(ctx context.Context, p *models.Post) error {
	q := `
INSERT INTO community_posts (user_id, content, images, status)
VALUES ($1,$2,COALESCE($3::jsonb, '[]'::jsonb),'active')
RETURNING id, likes_count, comments_count, created_at, updated_at`
	return r.db.QueryRowContext(ctx, q, p.UserID, p.Content, json.RawMessage(p.Images)).
		Scan(&p.ID, &p.LikesCount, &p.CommentsCount, &p.CreatedAt, &p.UpdatedAt)
}

func (r *PostRepository) Delete(ctx context.Context, id int) error {
	res, err := r.db.ExecContext(ctx, `UPDATE community_posts SET status = 'deleted', updated_at = NOW() WHERE id = $1`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *PostRepository) Like(ctx context.Context, postID, userID int) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	q := `
WITH ins AS (
  INSERT INTO post_likes (post_id, user_id) VALUES ($1, $2)
  ON CONFLICT (post_id, user_id) DO NOTHING
  RETURNING 1
)
UPDATE community_posts
SET likes_count = likes_count + (SELECT COUNT(*) FROM ins), updated_at = NOW()
WHERE id = $1`
	if _, err = tx.ExecContext(ctx, q, postID, userID); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *PostRepository) Unlike(ctx context.Context, postID, userID int) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	q := `
WITH del AS (
  DELETE FROM post_likes WHERE post_id = $1 AND user_id = $2
  RETURNING 1
)
UPDATE community_posts
SET likes_count = GREATEST(0, likes_count - (SELECT COUNT(*) FROM del)), updated_at = NOW()
WHERE id = $1`
	if _, err = tx.ExecContext(ctx, q, postID, userID); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *PostRepository) ListComments(ctx context.Context, postID, limit, offset int) ([]models.PostComment, error) {
	q := `
SELECT id, post_id, user_id, parent_id, content, created_at
FROM post_comments
WHERE post_id = $1
ORDER BY created_at ASC
LIMIT $2 OFFSET $3`
	rows, err := r.db.QueryContext(ctx, q, postID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.PostComment, 0)
	for rows.Next() {
		c, err := scanComment(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *c)
	}
	return items, rows.Err()
}

func (r *PostRepository) CreateComment(ctx context.Context, c *models.PostComment) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	q := `
INSERT INTO post_comments (post_id, user_id, parent_id, content)
VALUES ($1,$2,$3,$4)
RETURNING id, created_at`
	if err := tx.QueryRowContext(ctx, q, c.PostID, c.UserID, c.ParentID, c.Content).Scan(&c.ID, &c.CreatedAt); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `UPDATE community_posts SET comments_count = comments_count + 1, updated_at = NOW() WHERE id = $1`, c.PostID); err != nil {
		return err
	}

	return tx.Commit()
}

type postScanner interface {
	Scan(dest ...interface{}) error
}

func scanPost(s postScanner) (*models.Post, error) {
	var p models.Post
	var images json.RawMessage
	err := s.Scan(&p.ID, &p.UserID, &p.Content, &images, &p.LikesCount, &p.CommentsCount, &p.Status, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if len(images) > 0 {
		p.Images = images
	}
	return &p, nil
}

type commentScanner interface {
	Scan(dest ...interface{}) error
}

func scanComment(s commentScanner) (*models.PostComment, error) {
	var c models.PostComment
	var parent sql.NullInt64
	err := s.Scan(&c.ID, &c.PostID, &c.UserID, &parent, &c.Content, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	if parent.Valid {
		v := int(parent.Int64)
		c.ParentID = &v
	}
	return &c, nil
}
