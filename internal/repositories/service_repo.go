package repositories

import (
	"context"
	"database/sql"

	"acna-server/internal/models"
)

type ServiceProviderRepository struct {
	db *sql.DB
}

func NewServiceProviderRepository(db *sql.DB) *ServiceProviderRepository {
	return &ServiceProviderRepository{db: db}
}

func (r *ServiceProviderRepository) List(ctx context.Context, status, category string, limit, offset int) ([]models.ServiceProvider, error) {
	q := `
SELECT id, name, category, phone, address, description, rating, service_time, status, created_at, updated_at
FROM service_providers`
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

	items := make([]models.ServiceProvider, 0)
	for rows.Next() {
		item, err := scanServiceProvider(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *ServiceProviderRepository) GetByID(ctx context.Context, id int) (*models.ServiceProvider, error) {
	q := `
SELECT id, name, category, phone, address, description, rating, service_time, status, created_at, updated_at
FROM service_providers
WHERE id = $1`
	return scanServiceProvider(r.db.QueryRowContext(ctx, q, id))
}

func (r *ServiceProviderRepository) Create(ctx context.Context, item *models.ServiceProvider) error {
	q := `
INSERT INTO service_providers (name, category, phone, address, description, rating, service_time, status)
VALUES ($1,$2,$3,$4,$5,COALESCE($6,0),$7,COALESCE(NULLIF($8,''),'active'))
RETURNING id, rating, status, created_at, updated_at`
	return r.db.QueryRowContext(ctx, q,
		item.Name, item.Category, item.Phone, item.Address, item.Description, item.Rating, item.ServiceTime, item.Status,
	).Scan(&item.ID, &item.Rating, &item.Status, &item.CreatedAt, &item.UpdatedAt)
}

func (r *ServiceProviderRepository) Update(ctx context.Context, item *models.ServiceProvider) error {
	q := `
UPDATE service_providers
SET name = $2,
    category = $3,
    phone = $4,
    address = $5,
    description = $6,
    rating = $7,
    service_time = $8,
    status = $9,
    updated_at = NOW()
WHERE id = $1`
	res, err := r.db.ExecContext(ctx, q,
		item.ID, item.Name, item.Category, item.Phone, item.Address, item.Description, item.Rating, item.ServiceTime, item.Status,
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

func (r *ServiceProviderRepository) Delete(ctx context.Context, id int) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM service_providers WHERE id = $1`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

type serviceProviderScanner interface {
	Scan(dest ...interface{}) error
}

func scanServiceProvider(s serviceProviderScanner) (*models.ServiceProvider, error) {
	var item models.ServiceProvider
	var phone, addr, desc, serviceTime sql.NullString
	if err := s.Scan(
		&item.ID,
		&item.Name,
		&item.Category,
		&phone,
		&addr,
		&desc,
		&item.Rating,
		&serviceTime,
		&item.Status,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		return nil, err
	}
	item.Phone = phone.String
	item.Address = addr.String
	item.Description = desc.String
	item.ServiceTime = serviceTime.String
	return &item, nil
}
