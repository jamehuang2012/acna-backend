package repositories

import (
	"context"
	"database/sql"
	"encoding/json"

	"acna-server/internal/models"
)

type MarketRepository struct {
	db *sql.DB
}

func NewMarketRepository(db *sql.DB) *MarketRepository {
	return &MarketRepository{db: db}
}

func (r *MarketRepository) List(ctx context.Context, status, category string, limit, offset int) ([]models.MarketItem, error) {
	q := `
SELECT id, user_id, title, price, currency, category, description, images, location, contact_phone, status, view_count, created_at, updated_at
FROM market_items`
	args := []interface{}{}
	if status != "" {
		q += ` WHERE status = $1`
		args = append(args, status)
	}
	if category != "" {
		if len(args) == 0 {
			q += ` WHERE category = $1`
		} else {
			q += ` AND category = $2`
		}
		args = append(args, category)
	}
	q += ` ORDER BY created_at DESC LIMIT $` + itoa(len(args)+1) + ` OFFSET $` + itoa(len(args)+2)
	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.MarketItem, 0)
	for rows.Next() {
		item, err := scanMarketItem(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *MarketRepository) GetByID(ctx context.Context, id int) (*models.MarketItem, error) {
	q := `
SELECT id, user_id, title, price, currency, category, description, images, location, contact_phone, status, view_count, created_at, updated_at
FROM market_items
WHERE id = $1`
	return scanMarketItem(r.db.QueryRowContext(ctx, q, id))
}

func (r *MarketRepository) Create(ctx context.Context, item *models.MarketItem) error {
	q := `
INSERT INTO market_items (user_id, title, price, currency, category, description, images, location, contact_phone, status)
VALUES ($1,$2,$3,COALESCE(NULLIF($4,''),'CAD'),$5,$6,COALESCE($7::jsonb, '[]'::jsonb),$8,$9,COALESCE(NULLIF($10,''),'active'))
RETURNING id, currency, status, view_count, created_at, updated_at`
	return r.db.QueryRowContext(ctx, q,
		item.UserID, item.Title, item.Price, item.Currency, item.Category, item.Description, json.RawMessage(item.Images), item.Location, item.ContactPhone, item.Status,
	).Scan(&item.ID, &item.Currency, &item.Status, &item.ViewCount, &item.CreatedAt, &item.UpdatedAt)
}

func (r *MarketRepository) Update(ctx context.Context, item *models.MarketItem) error {
	q := `
UPDATE market_items
SET title = $2,
    price = $3,
    currency = $4,
    category = $5,
    description = $6,
    images = COALESCE($7::jsonb, images),
    location = $8,
    contact_phone = $9,
    status = $10,
    updated_at = NOW()
WHERE id = $1`
	res, err := r.db.ExecContext(ctx, q,
		item.ID, item.Title, item.Price, item.Currency, item.Category, item.Description, json.RawMessage(item.Images), item.Location, item.ContactPhone, item.Status,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *MarketRepository) Delete(ctx context.Context, id int) error {
	res, err := r.db.ExecContext(ctx, `UPDATE market_items SET status = 'removed', updated_at = NOW() WHERE id = $1`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *MarketRepository) Favorite(ctx context.Context, itemID, userID int) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO market_favorites (item_id, user_id) VALUES ($1, $2) ON CONFLICT (item_id, user_id) DO NOTHING`, itemID, userID)
	return err
}

func (r *MarketRepository) Unfavorite(ctx context.Context, itemID, userID int) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM market_favorites WHERE item_id = $1 AND user_id = $2`, itemID, userID)
	return err
}

func (r *MarketRepository) IncrementView(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, `UPDATE market_items SET view_count = view_count + 1 WHERE id = $1`, id)
	return err
}

type marketItemScanner interface {
	Scan(dest ...interface{}) error
}

func scanMarketItem(s marketItemScanner) (*models.MarketItem, error) {
	var item models.MarketItem
	var price sql.NullFloat64
	var category, desc, location, phone sql.NullString
	var images json.RawMessage
	if err := s.Scan(
		&item.ID,
		&item.UserID,
		&item.Title,
		&price,
		&item.Currency,
		&category,
		&desc,
		&images,
		&location,
		&phone,
		&item.Status,
		&item.ViewCount,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		return nil, err
	}
	if price.Valid {
		v := price.Float64
		item.Price = &v
	}
	item.Category = category.String
	item.Description = desc.String
	item.Location = location.String
	item.ContactPhone = phone.String
	if len(images) > 0 {
		item.Images = images
	}
	return &item, nil
}
