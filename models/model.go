package models

import (
	"time"

	"gorm.io/gorm"
)

type Task struct {
	gorm.Model

	UserID      uint   `gorm:"not null"`
	Description string `gorm:"not null"`
	IsCompleted bool   `gorm:"default:false"`
	Priority    int    `gorm:"default:0"`
	DueDate     *time.Time
}

type Users struct {
	gorm.Model

	Username string `gorm:"unique;not null"`
	Password string `gorm:"not null"`
}
