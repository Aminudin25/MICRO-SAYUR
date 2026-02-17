package repository

import (
	"context"
	"errors"
	"user-service/internal/core/domain/entity"
	"user-service/internal/core/domain/model"

	"github.com/labstack/gommon/log"
	"gorm.io/gorm"
)

type RoleRepositoryInterface interface {
	// Define methods for role repository
	GetAll(ctx context.Context, search string) ([]entity.RoleEntity, error)
	GetByID(ctx context.Context, roleID int64) (*entity.RoleEntity, error)
	Create(ctx context.Context, req entity.RoleEntity) error
	Update(ctx context.Context, req entity.RoleEntity) error
	Delete(ctx context.Context, roleID int64) error
}

type roleRepository struct {
	// Add necessary fields, e.g., database connection
	db *gorm.DB
}

// Create implements [RoleRepositoryInterface].
func (r *roleRepository) Create(ctx context.Context, req entity.RoleEntity) error {
	modelRole := model.Role{
		Name: req.Name,
	}

	if err := r.db.Create(&modelRole).Error; err != nil {
		log.Printf("[RoleRepository-1] Create: failed to create role with name '%s': %v", req.Name, err)
		return err
	}

	return nil

}

// Delete implements [RoleRepositoryInterface].
func (r *roleRepository) Delete(ctx context.Context, roleID int64) error {
	modelRole := model.Role{}
	if err := r.db.Where("id = ?", roleID).Preload("Users").First(&modelRole).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errors.New("404")
			log.Printf("[RoleRepository-1] Delete: role with ID %d not found: %v", roleID, err)
			return err
		}
		log.Printf("[RoleRepository-2] Delete: failed to find role with ID %d: %v", roleID, err)
		return err
	}

	if len(modelRole.Users) > 0 {
		err := errors.New("400")
		log.Printf("[RoleRepository-3] Delete: cannot delete role with ID %d because it is assigned to %d users", roleID, len(modelRole.Users))
		return err
	}

	if err := r.db.Delete(&modelRole).Error; err != nil {
		log.Printf("[RoleRepository-4] Delete: failed to delete role with ID %d: %v", roleID, err)
		return err
	}

	return nil
}

// GetAll implements [RoleRepositoryInterface].
func (r *roleRepository) GetAll(ctx context.Context, search string) ([]entity.RoleEntity, error) {
	modelRoles := []model.Role{}
	if err := r.db.Where("name ILIKE ?", "%"+search+"%").Find(&modelRoles).Error; err != nil {
		log.Errorf("[RoleRepository-1] GetAll: failed to retrieve roles with search '%s': %v", search, err)
		return nil, err
	}

	err := errors.New("404")
	if len(modelRoles) == 0 {
		log.Infof("[RoleRepository-2] GetAll: No role found")
		return nil, err
	}

	entityRoles := []entity.RoleEntity{}
	for _, modelRole := range modelRoles {
		entityRole := entity.RoleEntity{
			ID:   modelRole.ID,
			Name: modelRole.Name,
		}
		entityRoles = append(entityRoles, entityRole)
	}

	return entityRoles, nil
}

// GetByID implements [RoleRepositoryInterface].
func (r *roleRepository) GetByID(ctx context.Context, roleID int64) (*entity.RoleEntity, error) {
	modelRole := model.Role{}
	if err := r.db.Where("id = ?", roleID).First(&modelRole).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errors.New("404")
			log.Printf("[RoleRepository-1] GetByID: role with ID %d not found: %v", roleID, err)
			return nil, err
		}

		log.Printf("[RoleRepository-2] GetByID: failed to retrieve role with ID %d: %v", roleID, err)
		return nil, err
	}

	roleEntity := &entity.RoleEntity{
		ID:   modelRole.ID,
		Name: modelRole.Name,
	}

	return roleEntity, nil

}

// Update implements [RoleRepositoryInterface].
func (r *roleRepository) Update(ctx context.Context, req entity.RoleEntity) error {
	modelRole := model.Role{}
	modelRole.Name = req.Name

	if err := r.db.Where("id = ?", req.ID).First(&modelRole).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errors.New("404")
			log.Printf("[RoleRepository-1] Update: role with ID %d not found: %v", req.ID, err)
			return err
		}

		log.Printf("[RoleRepository-2] Update: failed to find role with ID %d: %v", req.ID, err)
		return err
	}

	if err := r.db.Save(&modelRole).Error; err != nil {
		log.Printf("[RoleRepository-3] Update: failed to update role with ID %d: %v", req.ID, err)
		return err
	}

	return nil
}

func NewRoleRepository(db *gorm.DB) RoleRepositoryInterface {
	// Initialize and return a new instance of roleRepository
	return &roleRepository{db: db}
}
