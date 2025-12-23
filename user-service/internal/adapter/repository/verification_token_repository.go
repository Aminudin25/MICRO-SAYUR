package repository

import (
	"context"
	"log"
	"user-service/internal/core/domain/entity"

	"gorm.io/gorm"
)

type VerificationTokenRepositoryInterface interface {
	CreateVerificationToken(ctx context.Context, req entity.VerificationTokenEntity) error
}

type verificationTokenRepository struct {
	// Add necessary fields, e.g., database connection
	db *gorm.DB
}

// CreateVerificationToken implements [VerificationTokenRepositoryInterface].
func (v *verificationTokenRepository) CreateVerificationToken(ctx context.Context, req entity.VerificationTokenEntity) error {
	modelVerificationToken := &entity.VerificationTokenEntity{
		UserID:    req.UserID,
		Token:     req.Token,
		TokenType: req.TokenType,
	}
	err := v.db.Create(&modelVerificationToken).Error
	if err != nil {
		log.Printf("VerificationTokenRepository: CreateVerificationToken failed: %v", err)
		return err
	}
	return nil
}

func NewVerificationTokenRepository(db *gorm.DB) VerificationTokenRepositoryInterface {
	return &verificationTokenRepository{
		db: db,
	}
}
