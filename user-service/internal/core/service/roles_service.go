package service

import (
	"context"
	"user-service/internal/adapter/repository"
	"user-service/internal/core/domain/entity"
)

type RoleServiceInterface interface {
	// Define methods for role service
	GetAllRoles(ctx context.Context, search string) ([]entity.RoleEntity, error)
	GetRoleByID(ctx context.Context, roleID int64) (*entity.RoleEntity, error)
	CreateRole(ctx context.Context, req entity.RoleEntity) error
	UpdateRole(ctx context.Context, req entity.RoleEntity) error
	DeleteRole(ctx context.Context, roleID int64) error
}

type roleService struct {
	// Add necessary fields, e.g., repository interfaces
	roleRepo repository.RoleRepositoryInterface
}

func (rs *roleService) GetAllRoles(ctx context.Context, search string) ([]entity.RoleEntity, error) {
	return rs.roleRepo.GetAll(ctx, search)
}

func (rs *roleService) GetRoleByID(ctx context.Context, roleID int64) (*entity.RoleEntity, error) {
	return rs.roleRepo.GetByID(ctx, roleID)
}

func (rs *roleService) CreateRole(ctx context.Context, req entity.RoleEntity) error {
	return rs.roleRepo.Create(ctx, req)
}

func (rs *roleService) UpdateRole(ctx context.Context, req entity.RoleEntity) error {
	return rs.roleRepo.Update(ctx, req)
}

func (rs *roleService) DeleteRole(ctx context.Context, roleID int64) error {
	return rs.roleRepo.Delete(ctx, roleID)
}

func NewRoleService(roleRepo repository.RoleRepositoryInterface) RoleServiceInterface {
	return &roleService{
		roleRepo: roleRepo,
	}
}
