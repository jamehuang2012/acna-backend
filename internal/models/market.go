package models

import (
	"encoding/json"
	"time"
)

type MarketItem struct {
	ID           int             `json:"id"`
	UserID       int             `json:"user_id"`
	Title        string          `json:"title"`
	Price        *float64        `json:"price,omitempty"`
	Currency     string          `json:"currency"`
	Category     string          `json:"category"`
	Description  string          `json:"description"`
	Images       json.RawMessage `json:"images,omitempty"`
	Location     string          `json:"location"`
	ContactPhone string          `json:"contact_phone"`
	Status       string          `json:"status"`
	ViewCount    int             `json:"view_count"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}
