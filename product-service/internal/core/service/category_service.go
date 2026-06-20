package service

import (
	"context"
	"errors"
	"product-service/internal/adapter/repository"
	"product-service/internal/core/domain/entity"
	"product-service/utils/conv"

	"github.com/labstack/gommon/log"
)

type CategoryServiceInterface interface {
	GetAll(ctx context.Context, queryString entity.QueryStringEntity) ([]entity.CategoryEntity, int64, int64, error)
	GetBySlug(ctx context.Context, slug string) (*entity.CategoryEntity, error)
	GetByID(ctx context.Context, id int64) (*entity.CategoryEntity, error)
	Delete(ctx context.Context, id int64) error
	Update(ctx context.Context, categoryEntity entity.CategoryEntity) error
	Create(ctx context.Context, req entity.CategoryEntity) error
}

type categoryService struct {
	categoryRepository repository.CategoryRepositoryInterface
}

// Create implements [CategoryServiceInterface].
func (c *categoryService) Create(ctx context.Context, req entity.CategoryEntity) error {
	// inisialisasi slug menggunakan fungsi GenerateSlug dari package conv
	// cari slug yang sama di database, jika ada muncul error "slug already exists 409"
	// jika tidak ada, lanjutkan proses pembuatan kategori dan simpan ke database

	convSlug := conv.GenerateSlug(req.Name)
	existingCategory, err := c.categoryRepository.GetBySlug(ctx, convSlug)
	if err != nil {
		if err.Error() != "404" {
			log.Errorf("[CategoryService-1] CreateCategory : %v", err)
			return err
		}
	}

	if existingCategory != nil {
		err = errors.New("409")
		log.Infof("[CategoryService-2] CreateCategory : Category Already exists")
		return err
	}

	req.Slug = convSlug
	err = c.categoryRepository.Create(ctx, req)
	if err != nil {
		log.Errorf("[CategoryService-3] CreateCategory : %v", err)
		return err
	}

	return nil

}

// Delete implements [CategoryServiceInterface].
func (c *categoryService) Delete(ctx context.Context, id int64) error {
	return c.categoryRepository.Delete(ctx, id)
}

// GetByID implements [CategoryServiceInterface].
func (c *categoryService) GetByID(ctx context.Context, id int64) (*entity.CategoryEntity, error) {
	return c.categoryRepository.GetByID(ctx, id)
}

// GetBySlug implements [CategoryServiceInterface].
func (c *categoryService) GetBySlug(ctx context.Context, slug string) (*entity.CategoryEntity, error) {
	return c.categoryRepository.GetBySlug(ctx, slug)
}

// Update implements [CategoryServiceInterface].
func (c *categoryService) Update(ctx context.Context, categoryEntity entity.CategoryEntity) error {
	// inisialisasi slug menggunakan fungsi GenerateSlug dari package conv
	// cari categoryID di database, jika tidak ada muncul error "category not found 404"
	// cari slug yang sama di database, jika ada muncul error "slug already exists 409"
	// jika tidak ada, lanjutkan proses update kategori dan simpan ke database

	convSlug := conv.GenerateSlug(categoryEntity.Name)
	existingCategory, err := c.categoryRepository.GetByID(ctx, categoryEntity.ID)
	if err != nil {
		log.Errorf("[CategoryService-1] UpdateCategory : %v", err)
		return err
	}

	if convSlug != existingCategory.Slug {
		categoryWithSameSlug, err := c.categoryRepository.GetBySlug(ctx, convSlug)
		if err != nil {
			log.Errorf("[CategoryService-2] UpdateCategory : %v", err)
			return err
		}

		if categoryWithSameSlug != nil {
			err = errors.New("409")
			log.Infof("[CategoryService-3] UpdateCategory : Category Already exists")
			return err
		}
	}

	categoryEntity.Slug = convSlug
	err = c.categoryRepository.Update(ctx, categoryEntity)

	if err != nil {
		log.Errorf("[CategoryService-4] UpdateCategory : %v", err)
		return err
	}

	return nil
}

// GetAll implements [CategoryServiceInterface].
func (c *categoryService) GetAll(ctx context.Context, queryString entity.QueryStringEntity) ([]entity.CategoryEntity, int64, int64, error) {

	if queryString.Page == 0 {
		queryString.Page = 1
	}

	if queryString.Limit == 0 {
		queryString.Limit = 10
	}

	modelCategories, countData, totalPages, err := c.categoryRepository.GetAll(ctx, queryString)
	if err != nil {
		log.Errorf("[CategoryService-1] GetAllAdmin : %v", err)
		return nil, 0, 0, err
	}

	if len(modelCategories) == 0 {
		return []entity.CategoryEntity{}, 0, 0, nil
	}

	// 4. Mapping + transform — business logic
	respEntity := []entity.CategoryEntity{}
	for _, m := range modelCategories {
		productEntities := []entity.ProductEntity{}
		for _, p := range m.Products {
			productEntities = append(productEntities, entity.ProductEntity{
				ID:           p.ID,
				CategorySlug: p.CategorySlug,
				ParentID:     p.ParentID,
				Name:         p.Name,
				Image:        p.Image,
			})
		}

		// Convert bool → string ada di sini, bukan di repository
		status := "Published"
		if !m.Status {
			status = "Unpublished"
		}

		respEntity = append(respEntity, entity.CategoryEntity{
			ID:          m.ID,
			ParentID:    m.ParentID,
			Name:        m.Name,
			Icon:        m.Icon,
			Slug:        m.Slug,
			Status:      status,
			Description: m.Description,
			Products:    productEntities,
		})
	}

	return respEntity, countData, totalPages, nil
}

func NewCategoryService(categoryRepository repository.CategoryRepositoryInterface) CategoryServiceInterface {
	return &categoryService{
		categoryRepository: categoryRepository,
	}
}
