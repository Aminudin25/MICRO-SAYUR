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

type ProductRepositoryInterface interface {
	GetAll(ctx context.Context, queryString entity.QueryStringProduct) ([]entity.ProductEntity, int64, int64, error)
	GetByID(ctx context.Context, productID int64) (*entity.ProductEntity, error)
}

type productRepository struct {
	db *gorm.DB
}

// GetByID implements [ProductRepositoryInterface].
func (pr *productRepository) GetByID(ctx context.Context, productID int64) (*entity.ProductEntity, error) {
	modelProduct := model.Product{}

	if err := pr.db.WithContext(ctx).Preload("Category").Where("id = ?", productID).First(&modelProduct).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errors.New("404")
		}
		log.Errorf("[ProductRepository-1] GetByID : %v", err)
		return nil, err
	}

	modelParent := []model.Product{}
	err := pr.db.WithContext(ctx).Preload("Category").Where("parent_id = ?", modelProduct.ID).Find(&modelParent).Error
	if err != nil {
		log.Errorf("[ProductRepository-2] GetByID : %v", err)
		return nil, err
	}

	childEntity := []entity.ProductEntity{}
	for _, child := range modelParent {
		childEntity = append(childEntity, entity.ProductEntity{
			ID:           child.ID,
			CategorySlug: child.CategorySlug,
			ParentID:     child.ParentID,
			Name:         child.Name,
			Image:        child.Image,
			Description:  child.Description,
			RegulerPrice: modelProduct.RegulerPrice,
			SalePrice:    modelProduct.SalePrice,
			Unit:         modelProduct.Unit,
			Weight:       modelProduct.Weight,
			Stock:        modelProduct.Stock,
			Variant:      modelProduct.Variant,
			Status:       modelProduct.Status,
			CategoryName: modelProduct.Category.Name,
			Child:        childEntity,
		})
	}

	return &entity.ProductEntity{
		ID:           modelProduct.ID,
		CategorySlug: modelProduct.CategorySlug,
		ParentID:     modelProduct.ParentID,
		Name:         modelProduct.Name,
		Image:        modelProduct.Image,
		Description:  modelProduct.Description,
		RegulerPrice: modelProduct.RegulerPrice,
		SalePrice:    modelProduct.SalePrice,
		Unit:         modelProduct.Unit,
		Weight:       modelProduct.Weight,
		Stock:        modelProduct.Stock,
		Variant:      modelProduct.Variant,
		Status:       modelProduct.Status,
		CategoryName: modelProduct.Category.Name,
		Child:        childEntity,
	}, nil

}

// GetAll implements [ProductRepositoryInterface].
func (pr *productRepository) GetAll(ctx context.Context, queryString entity.QueryStringProduct) ([]entity.ProductEntity, int64, int64, error) {
	modelProduct := []model.Product{}
	var countData int64

	// Build query with search, pagination, and sorting
	offset := (queryString.Page - 1) * queryString.Limit

	sqlMain := pr.db.Model(&modelProduct).Preload("Category").
		Where("name ILIKE ? OR category_slug ILIKE ? OR description", "%"+queryString.Search+"%", "%"+queryString.Search+"%", "%"+queryString.Search+"%")

	if queryString.CategorySlug != "" {
		sqlMain.Where("category_slug = ?", queryString.CategorySlug)
	}

	if queryString.StartPrice > 0 {
		sqlMain.Where("sale_price >= ?", queryString.StartPrice)
	}

	if queryString.EndPrice > 0 {
		sqlMain.Where("sale_price <= ?", queryString.EndPrice)
	}

	// hitung total data yang cocok dengan kriteria pencarian untuk keperluan pagination
	if err := sqlMain.Count(&countData).Error; err != nil {
		log.Errorf("[ProductRepository-1] GetAll : %v", err)
		return nil, 0, 0, err
	}

	totalPages := int(math.Ceil(float64(countData) / float64(queryString.Limit)))

	dbQuery := sqlMain.Limit(int(queryString.Limit)).Offset(int(offset))
	if queryString.OrderBy != "" {
		orderType := fmt.Sprintf("%s %s", queryString.OrderBy, queryString.OrderType)
		dbQuery = dbQuery.Order(orderType)
	}

	// Eksekusi query untuk mengambil data product yang sesuai dengan kriteria pencarian, urutan, dan halaman yang diminta
	if err := dbQuery.Find(&modelProduct).Error; err != nil {
		log.Errorf("[ProductRepository-2] GetAll : %v", err)
		return nil, 0, 0, err
	}

	respProducts := []entity.ProductEntity{}
	for _, product := range modelProduct {
		respProducts = append(respProducts, entity.ProductEntity{
			ID:           product.ID,
			CategorySlug: product.CategorySlug,
			ParentID:     product.ParentID,
			Name:         product.Name,
			Image:        product.Image,
			Description:  product.Description,
			RegulerPrice: product.RegulerPrice,
			SalePrice:    product.SalePrice,
			Unit:         product.Unit,
			Weight:       product.Weight,
			Stock:        product.Stock,
			Variant:      product.Variant,
			Status:       product.Status,
			CategoryName: product.Category.Name,
		})
	}

	return respProducts, countData, int64(totalPages), nil
}

func NewProductRepository(db *gorm.DB) ProductRepositoryInterface {
	return &productRepository{db: db}
}
