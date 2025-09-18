package models

import (
	"time"

	"gorm.io/gorm"
)

type Member struct {
	gorm.Model
	TelegramID int64     `gorm:"not null;uniqueIndex" json:"telegram_id"`
	Username   string    `json:"username"`
	GroupID    int64     `gorm:"not null" json:"group_id"`
	RemoveAt   time.Time `json:"remove_at"`
	IsRemoved  bool      `gorm:"default:false" json:"is_removed"`
}
