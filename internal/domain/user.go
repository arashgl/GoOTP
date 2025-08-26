package domain

import (
	"time"

	"gorm.io/gorm"
)

// User represents the user entity in the domain
type User struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	Phone        string         `json:"phone" gorm:"uniqueIndex;not null"`
	RegisteredAt time.Time      `json:"registered_at" gorm:"not null"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

func (User) TableName() string {
	return "users"
}
