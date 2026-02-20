package models

import "time"

type ChainActivity struct {
	ID           int        `json:"id"`
	Title        string     `json:"title"`
	Type         string     `json:"type"`
	Description  string     `json:"description"`
	MaxCount     int        `json:"max_count"`
	CurrentCount int        `json:"current_count"`
	CreatorID    int        `json:"creator_id"`
	EndTime      *time.Time `json:"end_time,omitempty"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type ChainParticipant struct {
	ID         int       `json:"id"`
	ActivityID int       `json:"activity_id"`
	UserID     int       `json:"user_id"`
	Name       string    `json:"name"`
	Count      int       `json:"count"`
	CreatedAt  time.Time `json:"created_at"`
}
