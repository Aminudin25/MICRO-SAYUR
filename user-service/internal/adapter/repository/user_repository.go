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
	UpdateUserVerifiedStatus(ctx context.Context, userID int64) (*entity.UserEntity, error)
	UpdatePasswordByID(ctx context.Context, req entity.UserEntity) error
	GetUserByID(ctx context.Context, userID int64) (*entity.UserEntity, error)
	UpdateDataProfile(ctx context.Context, req entity.UserEntity) error

	// CustomerRepositoryInterface
	GetAllCustomers(ctx context.Context, query entity.QueryStringCustomer) ([]entity.UserEntity, error)
}

type UserRepository struct {
	// Add necessary fields, e.g., database connection
	db *gorm.DB
}

// GetAllCustomers implements [UserRepositoryInterface].
func (ur *UserRepository) GetAllCustomers(ctx context.Context, query entity.QueryStringCustomer) ([]entity.UserEntity, error) {
	modelUsers := []model.User{}

	if err := ur.db.Preload("Roles", "name = ?", "Customer").Find(&modelUsers).Error; err != nil {
		fmt.Printf("GetAllCustomers: failed to retrieve customers: %v", err)
		return nil, err
	}

	if len(modelUsers) < 1 {
		err := errors.New("404")
		log.Printf("GetAllCustomers: no customers found: %v", err)
		return nil, err
	}

	respEntities := []entity.UserEntity{}
	for _, modelUser := range modelUsers {
		if len(modelUser.Roles) > 0 && modelUser.Roles[0].Name == "Customer" {
			respEntities = append(respEntities, entity.UserEntity{
				ID:         modelUser.ID,
				Name:       modelUser.Name,
				Email:      modelUser.Email,
				RoleName:   modelUser.Roles[0].Name,
				Phone:      modelUser.Phone,
				Photo:      modelUser.Photo,
				IsVerified: modelUser.IsVerified,
			})
		}
	}

	panic("unimplemented")
}

// UpdateDataProfile implements [UserRepositoryInterface].
func (ur *UserRepository) UpdateDataProfile(ctx context.Context, req entity.UserEntity) error {
	modelUser := model.User{}
	if err := ur.db.Where("id = ?", req.ID).First(&modelUser).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errors.New("404")
			log.Printf("UserRepository[1]: UpdateDataProfile user with ID %d not found: %v", req.ID,
				err)
			return err
		}
		fmt.Printf("UpdateDataProfile: failed to find user by ID %d: %v", req.ID, err)
		return err
	}
	modelUser.Name = req.Name
	modelUser.Email = req.Email
	modelUser.Address = req.Address
	modelUser.Latitude = req.Latitude
	modelUser.Longitude = req.Longitude
	modelUser.Phone = req.Phone
	modelUser.Photo = req.Photo

	if err := ur.db.Save(&modelUser).Error; err != nil {
		fmt.Printf("UpdateDataProfile: failed to update user profile for ID %d: %v", req.ID, err)
		return err
	}
	return nil
}

// GetUserByID implements [UserRepositoryInterface].
func (ur *UserRepository) GetUserByID(ctx context.Context, userID int64) (*entity.UserEntity, error) {
	modelUser := model.User{}
	if err := ur.db.Where("id = ? AND is_verified = true", userID).Preload("Roles").First(&modelUser).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errors.New("404")
			log.Printf("UserRepository[1] : GetUserByID with ID %d not found : %v", userID, err)
			return nil, err
		}
		log.Printf("UserRepository[2] GetUserByID : %v", err)
		return nil, err
	}

	userEntity := entity.UserEntity{
		ID:        modelUser.ID,
		Name:      modelUser.Name,
		Email:     modelUser.Email,
		RoleName:  modelUser.Roles[0].Name,
		Address:   modelUser.Address,
		Latitude:  modelUser.Latitude,
		Longitude: modelUser.Longitude,
		Phone:     modelUser.Phone,
		Photo:     modelUser.Photo,
	}

	return &userEntity, nil
}

// UpdatePasswordByID implements UserRepositoryInterface.
func (ur *UserRepository) UpdatePasswordByID(ctx context.Context, req entity.UserEntity) error {

	modelUser := model.User{}
	if err := ur.db.Where("id = ?", req.ID).First(&modelUser).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errors.New("404")
			log.Printf("UserRepository[1]: UpdatePasswordByID user with ID %d not found: %v", req.ID, err)
			return err
		}
		fmt.Printf("UpdatePasswordByID: failed to find user by ID %d: %v", req.ID, err)
		return err
	}

	modelUser.Password = req.Password
	if err := ur.db.Save(&modelUser).Error; err != nil {
		fmt.Printf("UpdatePasswordByID: failed to update password for user ID %d: %v", req.ID, err)
		return err
	}

	return nil
}

// UpdateUserVerifiedStatus implements [UserRepositoryInterface].
func (ur *UserRepository) UpdateUserVerifiedStatus(ctx context.Context, userID int64) (*entity.UserEntity, error) {
	modelUser := model.User{}
	if err := ur.db.Where("id = ?", userID).Preload("Roles").First(&modelUser).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errors.New("404")
			log.Printf("UserRepository: UpdateUserVerifiedStatus user with ID %d not found: %v", userID, err)
			return nil, err
		}
		fmt.Printf("UpdateUserVerifiedStatus: failed to find user by ID %d: %v", userID, err)
		return nil, err
	}

	modelUser.IsVerified = true
	if err := ur.db.Save(&modelUser).Error; err != nil {
		fmt.Printf("UpdateUserVerifiedStatus: failed to update user verified status for ID %d: %v", userID, err)
		return nil, err
	}

	userEntity := entity.UserEntity{
		ID:         modelUser.ID,
		Name:       modelUser.Name,
		Email:      modelUser.Email,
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

func NewUserRepository(db *gorm.DB) UserRepositoryInterface {
	return &UserRepository{
		db: db,
	}
}
