package model

import "time"

type Category struct {
	ID          int64 `gorm:"primaryKey"`
	ParentID    *int64
	Name        string
	Icon        string
	Slug        string `gorm:"index"`
	Status      bool   `gorm:"index"`
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
	Products    []Product `gorm:"foreignKey:CategorySlug;references:Slug"`
}
