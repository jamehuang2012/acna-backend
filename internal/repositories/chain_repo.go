package repositories

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"acna-server/internal/models"
)

var (
	ErrChainClosed   = errors.New("activity is not active")
	ErrChainFull     = errors.New("activity is full")
	ErrAlreadyJoined = errors.New("already joined")
	ErrNotJoined     = errors.New("not joined")
)

type ChainRepository struct {
	db *sql.DB
}

func NewChainRepository(db *sql.DB) *ChainRepository {
	return &ChainRepository{db: db}
}

func (r *ChainRepository) List(ctx context.Context, status string, limit, offset int) ([]models.ChainActivity, error) {
	q := `
SELECT id, title, type, description, max_count, current_count, creator_id, end_time, status, created_at, updated_at
FROM chain_activities`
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

	items := make([]models.ChainActivity, 0)
	for rows.Next() {
		item, err := scanChainActivity(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *ChainRepository) GetByID(ctx context.Context, id int) (*models.ChainActivity, error) {
	q := `
SELECT id, title, type, description, max_count, current_count, creator_id, end_time, status, created_at, updated_at
FROM chain_activities
WHERE id = $1`
	return scanChainActivity(r.db.QueryRowContext(ctx, q, id))
}

func (r *ChainRepository) Create(ctx context.Context, a *models.ChainActivity) error {
	q := `
INSERT INTO chain_activities (title, type, description, max_count, current_count, creator_id, end_time, status)
VALUES ($1,$2,$3,COALESCE(NULLIF($4,0),10),0,$5,$6,COALESCE(NULLIF($7,''),'active'))
RETURNING id, max_count, current_count, created_at, updated_at`
	return r.db.QueryRowContext(ctx, q,
		a.Title, a.Type, a.Description, a.MaxCount, a.CreatorID, a.EndTime, a.Status,
	).Scan(&a.ID, &a.MaxCount, &a.CurrentCount, &a.CreatedAt, &a.UpdatedAt)
}

func (r *ChainRepository) Update(ctx context.Context, a *models.ChainActivity) error {
	q := `
UPDATE chain_activities
SET title = $2,
    type = $3,
    description = $4,
    max_count = $5,
    end_time = $6,
    status = $7,
    updated_at = NOW()
WHERE id = $1`
	res, err := r.db.ExecContext(ctx, q, a.ID, a.Title, a.Type, a.Description, a.MaxCount, a.EndTime, a.Status)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *ChainRepository) Delete(ctx context.Context, id int) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM chain_activities WHERE id = $1`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *ChainRepository) Join(ctx context.Context, activityID, userID int, name string, count int) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var maxCount, currentCount int
	var status string
	var endAt sql.NullTime
	qLock := `SELECT max_count, current_count, status, end_time FROM chain_activities WHERE id = $1 FOR UPDATE`
	if err := tx.QueryRowContext(ctx, qLock, activityID).Scan(&maxCount, &currentCount, &status, &endAt); err != nil {
		return err
	}
	if status != "active" {
		return ErrChainClosed
	}
	if endAt.Valid && endAt.Time.Before(time.Now()) {
		return ErrChainClosed
	}
	if currentCount+count > maxCount {
		return ErrChainFull
	}

	var insertedID int
	qIns := `
INSERT INTO chain_participants (activity_id, user_id, name, count)
VALUES ($1,$2,$3,$4)
ON CONFLICT (activity_id, user_id) DO NOTHING
RETURNING id`
	if err := tx.QueryRowContext(ctx, qIns, activityID, userID, name, count).Scan(&insertedID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrAlreadyJoined
		}
		return err
	}

	if _, err := tx.ExecContext(ctx, `UPDATE chain_activities SET current_count = current_count + $2, updated_at = NOW() WHERE id = $1`, activityID, count); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *ChainRepository) Unjoin(ctx context.Context, activityID, userID int) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var removed int
	if err := tx.QueryRowContext(ctx, `DELETE FROM chain_participants WHERE activity_id = $1 AND user_id = $2 RETURNING count`, activityID, userID).Scan(&removed); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotJoined
		}
		return err
	}

	if _, err := tx.ExecContext(ctx, `UPDATE chain_activities SET current_count = GREATEST(0, current_count - $2), updated_at = NOW() WHERE id = $1`, activityID, removed); err != nil {
		return err
	}

	return tx.Commit()
}

type chainActivityScanner interface {
	Scan(dest ...interface{}) error
}

func scanChainActivity(s chainActivityScanner) (*models.ChainActivity, error) {
	var a models.ChainActivity
	var typ, desc sql.NullString
	var endAt sql.NullTime
	if err := s.Scan(&a.ID, &a.Title, &typ, &desc, &a.MaxCount, &a.CurrentCount, &a.CreatorID, &endAt, &a.Status, &a.CreatedAt, &a.UpdatedAt); err != nil {
		return nil, err
	}
	a.Type = typ.String
	a.Description = desc.String
	if endAt.Valid {
		t := endAt.Time
		a.EndTime = &t
	}
	return &a, nil
}
