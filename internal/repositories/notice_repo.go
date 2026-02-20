package repositories

import (
	"context"
	"database/sql"

	"acna-server/internal/models"
)

type NoticeRepository struct {
	db *sql.DB
}

func NewNoticeRepository(db *sql.DB) *NoticeRepository {
	return &NoticeRepository{db: db}
}

func (r *NoticeRepository) List(ctx context.Context, status string, limit, offset int) ([]models.Notice, error) {
	q := `
SELECT id, title, content, cover_image, author_id, status, view_count, created_at, updated_at, published_at
FROM notices`
	args := []interface{}{}
	if status != "" {
		q += ` WHERE status = $1`
		args = append(args, status)
	}
	q += ` ORDER BY created_at DESC LIMIT $` + itoa(len(args)+1) + ` OFFSET $` + itoa(len(args)+2)
	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.Notice, 0)
	for rows.Next() {
		n, err := scanNotice(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *n)
	}
	return items, rows.Err()
}

func (r *NoticeRepository) GetByID(ctx context.Context, id int) (*models.Notice, error) {
	q := `
SELECT id, title, content, cover_image, author_id, status, view_count, created_at, updated_at, published_at
FROM notices WHERE id = $1`
	return scanNotice(r.db.QueryRowContext(ctx, q, id))
}

func (r *NoticeRepository) Create(ctx context.Context, n *models.Notice) error {
	q := `
INSERT INTO notices (title, content, cover_image, author_id, status, published_at)
VALUES ($1,$2,$3,$4,COALESCE(NULLIF($5,''),'draft'), CASE WHEN $5 = 'published' THEN NOW() ELSE NULL END)
RETURNING id, view_count, created_at, updated_at, published_at`
	return r.db.QueryRowContext(ctx, q, n.Title, n.Content, n.CoverImage, n.AuthorID, n.Status).
		Scan(&n.ID, &n.ViewCount, &n.CreatedAt, &n.UpdatedAt, &n.PublishedAt)
}

func (r *NoticeRepository) Update(ctx context.Context, n *models.Notice) error {
	q := `
UPDATE notices
SET title = $2,
    content = $3,
    cover_image = $4,
    status = $5,
    published_at = CASE WHEN $5 = 'published' AND published_at IS NULL THEN NOW() ELSE published_at END,
    updated_at = NOW()
WHERE id = $1`
	res, err := r.db.ExecContext(ctx, q, n.ID, n.Title, n.Content, n.CoverImage, n.Status)
	if err != nil {
		return err
	}
	nRows, _ := res.RowsAffected()
	if nRows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *NoticeRepository) Delete(ctx context.Context, id int) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM notices WHERE id = $1`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *NoticeRepository) IncrementView(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, `UPDATE notices SET view_count = view_count + 1 WHERE id = $1`, id)
	return err
}

type noticeScanner interface {
	Scan(dest ...interface{}) error
}

func scanNotice(s noticeScanner) (*models.Notice, error) {
	var n models.Notice
	var cover sql.NullString
	var published sql.NullTime
	err := s.Scan(&n.ID, &n.Title, &n.Content, &cover, &n.AuthorID, &n.Status, &n.ViewCount, &n.CreatedAt, &n.UpdatedAt, &published)
	if err != nil {
		return nil, err
	}
	n.CoverImage = cover.String
	if published.Valid {
		t := published.Time
		n.PublishedAt = &t
	}
	return &n, nil
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	buf := [20]byte{}
	pos := len(buf)
	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}
	return string(buf[pos:])
}
