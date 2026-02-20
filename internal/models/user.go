package models

import "time"

type User struct {
	ID          int       `json:"id"`
	OpenID      string    `json:"openid,omitempty"`
	UnionID     string    `json:"unionid,omitempty"`
	Nickname    string    `json:"nickname"`
	AvatarURL   string    `json:"avatar_url"`
	Phone       string    `json:"phone"`
	Role        string    `json:"role"`
	RoleColor   string    `json:"role_color"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	LastLoginAt time.Time `json:"last_login_at"`
}
