package repository

import (
	"context"
	"errors"
	"fmt"
	"math"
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
	GetAllCustomers(ctx context.Context, query entity.QueryStringCustomer) ([]entity.UserEntity, int64, int64, error)
	GetCustomerByID(ctx context.Context, userID int64) (*entity.UserEntity, error)
	CreateCustomerAccount(ctx context.Context, req entity.UserEntity) error
	UpdateCustomerAccount(ctx context.Context, req entity.UserEntity) error
	DeleteCustomerAccount(ctx context.Context, userID int64) error
}

type UserRepository struct {
	// Add necessary fields, e.g., database connection
	db *gorm.DB
}

// DeleteCustomerAccount implements [UserRepositoryInterface].
func (ur *UserRepository) DeleteCustomerAccount(ctx context.Context, userID int64) error {
	modelUser := model.User{}

	if err := ur.db.Where("id = ?", userID).Preload("Roles").First(&modelUser).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errors.New("404")
			log.Printf("DeleteCustomerAccount: customer with ID %d not found: %v", userID, err)
			return err
		}
		fmt.Printf("DeleteCustomerAccount: failed to find customer by ID %d: %v", userID, err)
		return err
	}

	if err := ur.db.Delete(&modelUser).Error; err != nil {
		fmt.Printf("DeleteCustomerAccount: failed to delete customer with ID %d: %v", userID, err)
		return err
	}
	return nil
}

// UpdateCustomerAccount implements [UserRepositoryInterface].
func (ur *UserRepository) UpdateCustomerAccount(ctx context.Context, req entity.UserEntity) error {
	modelUser := model.User{}
	if err := ur.db.Where("id = ?", req.ID).Preload("Roles").First(&modelUser).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errors.New("404")
			log.Printf("UserRepository: UpdateCustomerAccount user with ID %d not found: %v", req.ID, err)
			return err
		}
		fmt.Printf("UpdateCustomerAccount: failed to find user by ID %d: %v", req.ID, err)
		return err
	}

	modelUser.Name = req.Name
	modelUser.Email = req.Email
	modelUser.Address = req.Address
	modelUser.Phone = req.Phone
	modelUser.Photo = req.Photo
	modelUser.Latitude = req.Latitude
	modelUser.Longitude = req.Longitude

	if req.Password != "" {
		modelUser.Password = req.Password
	}

	if req.RoleID != 0 {
		modelRole := model.Role{}
		if err := ur.db.Where("id = ?", req.RoleID).First(&modelRole).Error; err != nil {
			fmt.Printf("UpdateCustomerAccount: failed to find role ID %d: %v", req.RoleID, err)
			return err
		}
		if err := ur.db.Model(&modelUser).Association("Roles").Replace([]model.Role{modelRole}); err != nil {
			fmt.Printf("UpdateCustomerAccount: failed to update role for user ID %d: %v", req.ID, err)
			return err
		}
	}

	if err := ur.db.Save(&modelUser).Error; err != nil {
		fmt.Printf("UpdateCustomerAccount: failed to update customer account for ID %d: %v", req.ID, err)
		return err
	}
	return nil
}

// CreateCustomerAccount implements [UserRepositoryInterface].
func (ur *UserRepository) CreateCustomerAccount(ctx context.Context, req entity.UserEntity) error {
	modelRole := model.Role{}
	if err := ur.db.Where("id = ?", req.RoleID).First(&modelRole).Error; err != nil {
		fmt.Printf("CreateCustomerAccount: failed to find role 'Customer': %v", err)
		return err
	}

	modeluser := model.User{
		Name:       req.Name,
		Email:      req.Email,
		Phone:      req.Phone,
		Address:    req.Address,
		Photo:      req.Photo,
		Latitude:   req.Latitude,
		Longitude:  req.Longitude,
		Password:   req.Password,
		Roles:      []model.Role{modelRole},
		IsVerified: true,
	}

	if err := ur.db.Create(&modeluser).Error; err != nil {
		fmt.Printf("CreateCustomerAccount: failed to create customer account: %v", err)
		return err
	}
	return nil

}

// GetCustomerByID implements [UserRepositoryInterface].
func (ur *UserRepository) GetCustomerByID(ctx context.Context, userID int64) (*entity.UserEntity, error) {
	modelUser := model.User{}

	if err := ur.db.Where("id = ? AND is_verified = true", userID).Preload("Roles").First(&modelUser).Error; err != nil {
		// error jenis 1 : data tidak ditemukan
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errors.New("404")
			log.Infof("GetCustomerByID: customer with ID %d not found", userID)
			return nil, err
		}
		// error jenis 2 : error lain saat query (koneksi, syntax, dll)
		fmt.Printf("GetCustomerByID: failed to find customer by ID %d: %v", userID, err)
		return nil, err
	}
	respEntity := &entity.UserEntity{
		ID:         modelUser.ID,
		Name:       modelUser.Name,
		Email:      modelUser.Email,
		Phone:      modelUser.Phone,
		Photo:      modelUser.Photo,
		IsVerified: modelUser.IsVerified,
		RoleName:   modelUser.Roles[0].Name,
	}
	return respEntity, nil
}

// GetAllCustomers implements [UserRepositoryInterface].
func (ur *UserRepository) GetAllCustomers(ctx context.Context, query entity.QueryStringCustomer) ([]entity.UserEntity, int64, int64, error) {
	modelUsers := []model.User{}
	var countData int64

	offset := (query.Page - 1) * query.Limit

	sqlMain := ur.db.Model(&modelUsers).
		Joins("JOIN user_role ur ON ur.user_id = users.id").
		Joins("JOIN roles r ON r.id = ur.role_id").
		Where("r.name = ?", "Customer").
		Where("users.name ILIKE ? OR users.email ILIKE ? OR users.phone ILIKE ?", "%"+query.Search+"%", "%"+query.Search+"%", "%"+query.Search+"%").
		Group("users.id").
		Preload("Roles")

	if err := sqlMain.Count(&countData).Error; err != nil {
		log.Errorf("[UserRepository-1] GetAllCustomers: %v", err)
		return nil, 0, 0, err
	}

	totalPages := int(math.Ceil(float64(countData) / float64(query.Limit)))

	dbQuery := sqlMain.Limit(int(query.Limit)).Offset(int(offset))
	if query.OrderBy != "" {
		order := fmt.Sprintf("%s %s", query.OrderBy, query.OrderType)
		dbQuery = dbQuery.Order(order)
	}

	if err := dbQuery.Find(&modelUsers).Error; err != nil {
		log.Errorf("[UserRepository-2] GetAllCustomers: %v", err)
		return nil, 0, 0, err
	}

	if len(modelUsers) < 1 {
		err := errors.New("404")
		log.Printf("GetAllCustomers: no customers found: %v", err)
		return nil, 0, 0, err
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

	return respEntities, countData, int64(totalPages), nil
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
