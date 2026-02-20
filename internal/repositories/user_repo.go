package repositories

import (
	"context"
	"database/sql"
	"errors"

	"acna-server/internal/models"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, u *models.User) error {
	q := `
INSERT INTO users (openid, unionid, nickname, avatar_url, phone, role, role_color, status, last_login_at)
VALUES ($1,$2,$3,$4,$5,COALESCE(NULLIF($6,''),'member'),COALESCE(NULLIF($7,''),'#2196F3'),COALESCE(NULLIF($8,''),'active'),NOW())
RETURNING id, created_at, updated_at, last_login_at`
	return r.db.QueryRowContext(ctx, q,
		u.OpenID, u.UnionID, u.Nickname, u.AvatarURL, u.Phone, u.Role, u.RoleColor, u.Status,
	).Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt, &u.LastLoginAt)
}

func (r *UserRepository) LoginByOpenID(ctx context.Context, openid, nickname, avatar string) (*models.User, error) {
	q := `
INSERT INTO users (openid, nickname, avatar_url, last_login_at)
VALUES ($1, NULLIF($2,''), NULLIF($3,''), NOW())
ON CONFLICT (openid) DO UPDATE
SET nickname = COALESCE(EXCLUDED.nickname, users.nickname),
    avatar_url = COALESCE(EXCLUDED.avatar_url, users.avatar_url),
    last_login_at = NOW(),
    updated_at = NOW()
RETURNING id, openid, unionid, nickname, avatar_url, phone, role, role_color, status, created_at, updated_at, last_login_at`

	row := r.db.QueryRowContext(ctx, q, openid, nickname, avatar)
	return scanUser(row)
}

func (r *UserRepository) GetByOpenID(ctx context.Context, openid string) (*models.User, error) {
	q := `
SELECT id, openid, unionid, nickname, avatar_url, phone, role, role_color, status, created_at, updated_at, last_login_at
FROM users WHERE openid = $1`
	row := r.db.QueryRowContext(ctx, q, openid)
	return scanUser(row)
}

func (r *UserRepository) GetByID(ctx context.Context, id int) (*models.User, error) {
	q := `
SELECT id, openid, unionid, nickname, avatar_url, phone, role, role_color, status, created_at, updated_at, last_login_at
FROM users WHERE id = $1`
	row := r.db.QueryRowContext(ctx, q, id)
	return scanUser(row)
}

func (r *UserRepository) UpdateProfile(ctx context.Context, id int, nickname, avatarURL, phone string) error {
	q := `
UPDATE users
SET nickname = COALESCE(NULLIF($2,''), nickname),
    avatar_url = COALESCE(NULLIF($3,''), avatar_url),
    phone = COALESCE(NULLIF($4,''), phone),
    updated_at = NOW()
WHERE id = $1`
	res, err := r.db.ExecContext(ctx, q, id, nickname, avatarURL, phone)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *UserRepository) List(ctx context.Context, limit, offset int) ([]models.User, error) {
	q := `
SELECT id, openid, unionid, nickname, avatar_url, phone, role, role_color, status, created_at, updated_at, last_login_at
FROM users ORDER BY id DESC LIMIT $1 OFFSET $2`
	rows, err := r.db.QueryContext(ctx, q, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]models.User, 0)
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, *u)
	}
	return users, rows.Err()
}

func (r *UserRepository) UpdateRole(ctx context.Context, id int, role string) error {
	q := `UPDATE users SET role = $2, updated_at = NOW() WHERE id = $1`
	res, err := r.db.ExecContext(ctx, q, id, role)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *UserRepository) UpdateStatus(ctx context.Context, id int, status string) error {
	q := `UPDATE users SET status = $2, updated_at = NOW() WHERE id = $1`
	res, err := r.db.ExecContext(ctx, q, id, status)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

type userScanner interface {
	Scan(dest ...interface{}) error
}

func scanUser(s userScanner) (*models.User, error) {
	var u models.User
	var unionID, nickname, avatarURL, phone sql.NullString
	var lastLogin sql.NullTime

	err := s.Scan(
		&u.ID,
		&u.OpenID,
		&unionID,
		&nickname,
		&avatarURL,
		&phone,
		&u.Role,
		&u.RoleColor,
		&u.Status,
		&u.CreatedAt,
		&u.UpdatedAt,
		&lastLogin,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}

	u.UnionID = unionID.String
	u.Nickname = nickname.String
	u.AvatarURL = avatarURL.String
	u.Phone = phone.String
	if lastLogin.Valid {
		u.LastLoginAt = lastLogin.Time
	}
	return &u, nil
}
