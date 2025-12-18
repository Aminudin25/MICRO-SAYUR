package model

import "time"

type VerificationToken struct {
	ID        int64 `gorm:"primaryKey"`
	UserID    int64 `gorm:"not null;index"`
	Token     string
	TokenType string
	ExpiresAt time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
	User      User `gorm:"foreignKey:UserID"`
}
