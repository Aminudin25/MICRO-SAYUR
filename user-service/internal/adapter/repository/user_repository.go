package repository

import (
	"context"
	"errors"
	"fmt"
	"time"
	"user-service/internal/core/domain/entity"
	"user-service/internal/core/domain/model"

	"github.com/labstack/gommon/log"
	"gorm.io/gorm"
)

type UserRepositoryInterface interface {
	// Define methods for user repository
	GetUserByEmail(ctx context.Context, email string) (*entity.UserEntity, error)
	CreateUserAccount(ctx context.Context, req entity.UserEntity) error
}

type UserRepository struct {
	// Add necessary fields, e.g., database connection
	db *gorm.DB
}

// CreateUserAccount implements UserRepositoryInterface.
func (ur *UserRepository) CreateUserAccount(ctx context.Context, req entity.UserEntity) error {

	role := model.Role{}
	err := ur.db.Where("name = ?", "Customer").First(&role).Error
	if err != nil {
		fmt.Printf("CreateUserAccount: failed to find role 'Customer': %v", err)
		return err
	}

	modelUser := model.User{
		Name:       req.Name,
		Email:      req.Email,
		Password:   req.Password,
		Roles:      []model.Role{role},
		IsVerified: false,
	}

	if err := ur.db.Create(&modelUser).Error; err != nil {
		fmt.Printf("CreateUserAccount: failed to create user account: %v", err)
		return err
	}

	modelVerif := model.VerificationToken{
		UserID:    modelUser.ID,
		Token:     req.Token,
		TokenType: "email_verification",
		ExpiresAt: time.Now().Add(1 * time.Hour),
	}

	if err := ur.db.Create(&modelVerif).Error; err != nil {
		fmt.Printf("CreateUserAccount: failed to create verification token: %v", err)
		return err
	}
	return nil

}

func NewUserRepository(db *gorm.DB) UserRepositoryInterface {
	return &UserRepository{
		db: db,
	}
}

func (ur *UserRepository) GetUserByEmail(ctx context.Context, email string) (*entity.UserEntity, error) {
	modelUser := model.User{}

	if err := ur.db.Where("email = ? AND is_verified = ?", email, true).
		Preload("Roles").First(&modelUser).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errors.New("404")
			log.Infof("GetUserByEmail: user with email %s not found", email)
			return nil, err
		}
		fmt.Printf("GetUserByEmail: failed to find user by email %s: %v", email, err)
		return nil, err
	}

	userEntity := entity.UserEntity{
		ID:         modelUser.ID,
		Name:       modelUser.Name,
		Email:      modelUser.Email,
		Password:   modelUser.Password,
		RoleName:   modelUser.Roles[0].Name,
		Address:    modelUser.Address,
		Latitude:   modelUser.Latitude,
		Longitude:  modelUser.Longitude,
		Phone:      modelUser.Phone,
		Photo:      modelUser.Photo,
		IsVerified: modelUser.IsVerified,
	}

	return &userEntity, nil

}
