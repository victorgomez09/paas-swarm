package models

import (
	"time"
)

type Event struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Type      string    `json:"type"`  // "QUORUM_CHECK", "NODE_FAILURE", etc.
	Level     string    `json:"level"` // "SAFE", "WARNING", "CRITICAL"
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}
