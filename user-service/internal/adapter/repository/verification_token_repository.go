package repository

import (
	"context"
	"errors"
	"log"
	"time"
	"user-service/internal/core/domain/entity"
	"user-service/internal/core/domain/model"

	"gorm.io/gorm"
)

type VerificationTokenRepositoryInterface interface {
	CreateVerificationToken(ctx context.Context, req entity.VerificationTokenEntity) error
	GetDataByToken(ctx context.Context, token string) (*entity.VerificationTokenEntity, error)
}

type verificationTokenRepository struct {
	// Add necessary fields, e.g., database connection
	db *gorm.DB
}

// GetDataByToken implements [VerificationTokenRepositoryInterface].
func (v *verificationTokenRepository) GetDataByToken(ctx context.Context, token string) (*entity.VerificationTokenEntity, error) {
	modelToken := model.VerificationToken{}

	if err := v.db.Where("token = ?", token).First(&modelToken).Error; err != nil {
		if err.Error() == gorm.ErrRecordNotFound.Error() {
			err = errors.New("404")
			log.Printf("VerificationTokenRepository: GetDataByToken token not found: %v", err)
			return nil, err

		}
		log.Printf("VerificationTokenRepository: GetDataByToken failed: %v", err)
		return nil, err
	}

	currentTime := time.Now()
	if currentTime.Before(modelToken.ExpiresAt) {
		err := errors.New("401")
		log.Printf("VerificationTokenRepository: GetDataByToken token expired: %v", err)
		return nil, err
	}

	return &entity.VerificationTokenEntity{
		ID:        modelToken.ID,
		UserID:    modelToken.UserID,
		Token:     token,
		TokenType: modelToken.TokenType,
		ExpiresAt: modelToken.ExpiresAt,
	}, nil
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
