package repository

import (
	"context"
	"errors"
	"fmt"
	"math"
	"product-service/internal/core/domain/entity"
	"product-service/internal/core/domain/model"

	"github.com/labstack/gommon/log"
	"gorm.io/gorm"
)

type CategoryRepositoryInterface interface {
	GetAll(ctx context.Context, queryString entity.QueryStringEntity) ([]model.Category, int64, int64, error)
	GetByID(ctx context.Context, id int64) (*entity.CategoryEntity, error)
	GetBySlug(ctx context.Context, slug string) (*entity.CategoryEntity, error)
	Create(ctx context.Context, categoryEntity entity.CategoryEntity) error
	Update(ctx context.Context, categoryEntity entity.CategoryEntity) error
	Delete(ctx context.Context, id int64) error
}

type categoryRepository struct {
	db *gorm.DB
}

// GetByID implements [CategoryRepositoryInterface].
func (c *categoryRepository) GetByID(ctx context.Context, id int64) (*entity.CategoryEntity, error) {
	modelCategory := model.Category{}

	query := c.db.Preload("Products").First(&modelCategory, id)
	if query.Error != nil {
		if errors.Is(query.Error, gorm.ErrRecordNotFound) {
			err := errors.New("404")
			log.Errorf("[CategoryRepository] GetByID : %v", err)
			return nil, err
		}
		log.Errorf("[CategoryRepository] GetByID : %v", query.Error)
		return nil, query.Error
	}

	status := "Published"
	if modelCategory.Status == false {
		status = "Unpablished"
	}

	respEntity := &entity.CategoryEntity{
		ID:          modelCategory.ID,
		ParentID:    modelCategory.ParentID,
		Name:        modelCategory.Name,
		Icon:        modelCategory.Icon,
		Slug:        modelCategory.Slug,
		Status:      status,
		Description: modelCategory.Description,
	}

	return respEntity, nil
}

// Create implements [CategoryRepositoryInterface].
func (c *categoryRepository) Create(ctx context.Context, categoryEntity entity.CategoryEntity) error {
	modelCategory := model.Category{}

	status := true
	if categoryEntity.Status == "Unpablished" {
		status = false
	}

	modelCategory.ParentID = categoryEntity.ParentID
	modelCategory.Name = categoryEntity.Name
	modelCategory.Icon = categoryEntity.Icon
	modelCategory.Slug = categoryEntity.Slug
	modelCategory.Status = status
	modelCategory.Description = categoryEntity.Description

	if err := c.db.Create(&modelCategory).Error; err != nil {
		log.Errorf("[CategoryRepository] Create : %v", err)
		return err
	}

	return nil
}

// Delete implements [CategoryRepositoryInterface].
func (c *categoryRepository) Delete(ctx context.Context, id int64) error {
	category := model.Category{}

	query := c.db.Where("id = ?", id).Preload("Products").First(&category)
	if query.Error != nil {
		if errors.Is(query.Error, gorm.ErrRecordNotFound) {
			err := errors.New("404")
			log.Errorf("[CategoryRepository] Delete : %v", err)
			return err
		}
		log.Errorf("[CategoryRepository] Delete : %v", query.Error)
		return query.Error
	}

	if len(category.Products) > 0 {
		err := errors.New("304 - Category has associated products and cannot be deleted")
		log.Errorf("[CategoryRepository] Delete : %v", err)
		return err
	}

	deleteQuery := c.db.Delete(&category)
	if deleteQuery.Error != nil {
		log.Errorf("[CategoryRepository] Delete : %v", deleteQuery.Error)
		return deleteQuery.Error
	}

	return nil

}

// Update implements [CategoryRepositoryInterface].
func (c *categoryRepository) Update(ctx context.Context, categoryEntity entity.CategoryEntity) error {
	category := model.Category{}

	query := c.db.Where("id = ?", categoryEntity.ID).Preload("Products").First(&category)
	if query.Error != nil {
		if errors.Is(query.Error, gorm.ErrRecordNotFound) {
			err := errors.New("404")
			log.Errorf("[CategoryRepository] Update : %v", err)
			return err
		}
		log.Errorf("[CategoryRepository] Update : %v", query.Error)
		return query.Error
	}

	status := true
	if categoryEntity.Status == "Unpablished" {
		status = false
	}

	category.ParentID = categoryEntity.ParentID
	category.Name = categoryEntity.Name
	category.Icon = categoryEntity.Icon
	category.Slug = categoryEntity.Slug
	category.Status = status
	category.Description = categoryEntity.Description

	saveQuery := c.db.Save(&category)
	if saveQuery.Error != nil {
		log.Errorf("[CategoryRepository] Update : %v", saveQuery.Error)
		return saveQuery.Error
	}

	return nil
}

// GetBySlug implements [CategoryRepositoryInterface].
func (c *categoryRepository) GetBySlug(ctx context.Context, slug string) (*entity.CategoryEntity, error) {
	modelCategory := model.Category{}

	query := c.db.Preload("Products").First(&modelCategory, "slug = ?", slug)
	if query.Error != nil {
		if errors.Is(query.Error, gorm.ErrRecordNotFound) {
			err := errors.New("404")
			log.Errorf("[CategoryRepository] GetBySlug : %v", err)
			return nil, err
		}
		log.Errorf("[CategoryRepository] GetBySlug : %v", query.Error)
		return nil, query.Error
	}

	status := "Published"
	if modelCategory.Status == false {
		status = "Unpablished"
	}

	respEntity := &entity.CategoryEntity{
		ID:          modelCategory.ID,
		ParentID:    modelCategory.ParentID,
		Name:        modelCategory.Name,
		Icon:        modelCategory.Icon,
		Slug:        modelCategory.Slug,
		Status:      status,
		Description: modelCategory.Description,
	}

	return respEntity, nil
}

// GetAll implements [CategoryRepositoryInterface].
func (c *categoryRepository) GetAll(ctx context.Context, queryString entity.QueryStringEntity) ([]model.Category, int64, int64, error) {
	modelCategories := []model.Category{}
	var countData int64

	// Build query with search, pagination, and sorting
	offset := (queryString.Page - 1) * queryString.Limit

	sqlMain := c.db.Model(&model.Category{}).
		Preload("Products").
		Where("name ILIKE ? OR slug ILIKE ?",
			"%"+queryString.Search+"%",
			"%"+queryString.Search+"%")

	// hitung total data yang cocok dengan kriteria pencarian untuk keperluan pagination
	if err := sqlMain.Count(&countData).Error; err != nil {
		log.Errorf("[CategoryRepository-1] GetAll Categories : %v", err)
		return nil, 0, 0, err
	}

	// hitung total halaman berdasarkan total data dan limit per halaman
	// math.Ceil digunakan untuk membulatkan ke atas agar jika ada sisa data yang tidak cukup untuk satu halaman penuh tetap dihitung sebagai halaman tambahan
	totalPages := int(math.Ceil(float64(countData) / float64(queryString.Limit)))

	// Terapkan pagination dan sorting pada query utama untuk mengambil data kategori yang sesuai dengan kriteria pencarian, urutan, dan halaman yang diminta
	dbQuery := sqlMain.Limit(int(queryString.Limit)).Offset(int(offset))
	if queryString.OrderBy != "" {
		orderType := fmt.Sprintf("%s %s", queryString.OrderBy, queryString.OrderType)
		dbQuery = dbQuery.Order(orderType)
	}

	// Eksekusi query untuk mengambil data kategori yang sesuai dengan kriteria pencarian, urutan, dan halaman yang diminta
	if err := dbQuery.Find(&modelCategories).Error; err != nil {
		log.Errorf("[CategoryRepository-2] GetAll Categories : %v", err)
		return nil, 0, 0, err
	}

	return modelCategories, countData, int64(totalPages), nil
}

func NewCategoryRepository(db *gorm.DB) CategoryRepositoryInterface {
	return &categoryRepository{db: db}
}
