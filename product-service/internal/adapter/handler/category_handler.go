package handler

import (
	"net/http"
	"product-service/internal/adapter/handler/request"
	"product-service/internal/adapter/handler/response"
	"product-service/internal/core/domain/entity"
	"product-service/internal/core/service"
	"product-service/utils/conv"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
	"github.com/sirupsen/logrus"
)

type CategoryHandlerInterface interface {
	GetAllAdmin(c echo.Context) error
	GetByIDAdmin(c echo.Context) error
	GetBySlugAdmin(c echo.Context) error
	CreateCategory(c echo.Context) error
	UpdateCategory(c echo.Context) error
	DeleteCategory(c echo.Context) error
}

type categoryHandler struct {
	categoriService service.CategoryServiceInterface
}

// DeleteCategory implements [CategoryHandlerInterface].
func (ch *categoryHandler) DeleteCategory(c echo.Context) error {
	var (
		resp = response.DefaultResponse{}
		ctx  = c.Request().Context()
	)

	idString := c.Param("id")
	if idString == "" {
		logrus.Errorf("[CategoryHandler-1] DeleteCategory : CategoryID is Required")
		resp.Message = "CategoryID is Required"
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	categoryID, err := conv.StringToInt64(idString)
	if err != nil {
		logrus.Errorf("[CategoryHandler-2] DeleteCategory : %v", err)
		resp.Message = "Invalid Category ID"
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	if err := ch.categoriService.Delete(ctx, categoryID); err != nil {
		logrus.Errorf("[CategoryHandler-3] DeleteCategory : %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	resp.Message = "Category deleted success"
	resp.Data = nil
	return c.JSON(http.StatusOK, resp)

}

// CreateCategory implements [CategoryHandlerInterface].
func (ch *categoryHandler) CreateCategory(c echo.Context) error {
	// buat request struct
	// definisi req, resp, ctx
	// cek body/binding
	// cek error binding
	// cek validate request
	// masukan req ke entity
	// panggil service.save
	// cek error
	// resp success

	var (
		req  = request.SaveCategory{}
		ctx  = c.Request().Context()
		resp = response.DefaultResponse{}
	)

	if err := c.Bind(&req); err != nil {
		logrus.Errorf("CategoryHandler-1 : CreateCategoryAdmin : %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	if err := c.Validate(req); err != nil {
		logrus.Errorf("[CategoryHandler-2] CreateCategory : %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	newCategory := entity.CategoryEntity{
		Name:        req.Name,
		Icon:        req.Icon,
		Status:      req.Status,
		Description: req.Description,
		ParentID:    req.ParentID,
	}

	if err := ch.categoriService.Create(ctx, newCategory); err != nil {
		logrus.Errorf("[CategoryHandler-3] CreateCategory : %v", err)
		if err.Error() == "409" {
			resp.Message = "Category already exists"
			resp.Data = nil
			return c.JSON(http.StatusConflict, resp)
		}
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusUnprocessableEntity, resp)
	}

	resp.Message = "Create Category success"
	resp.Data = nil
	return c.JSON(http.StatusOK, resp)

}

// UpdateCategory implements [CategoryHandlerInterface].
func (ch *categoryHandler) UpdateCategory(c echo.Context) error {
	var (
		req  = request.SaveCategory{}
		ctx  = c.Request().Context()
		resp = response.DefaultResponse{}
	)

	idString := c.Param("id")
	if idString == "" {
		logrus.Errorf("[CategoryHandler-1] DeleteCategory : CategoryID is Required")
		resp.Message = "CategoryID is Required"
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	if err := c.Bind(&req); err != nil {
		logrus.Errorf("CategoryHandler-2 : CreateCategoryAdmin : %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	if err := c.Validate(req); err != nil {
		logrus.Errorf("[CategoryHandler-3] CreateCategory : %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	categoryID, err := strconv.Atoi(idString)
	if err != nil {
		logrus.Errorf("[CategoryHandler-4] CreateCategory : %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	updateCategory := entity.CategoryEntity{
		ID:          int64(categoryID),
		Name:        req.Name,
		Icon:        req.Icon,
		Status:      req.Status,
		Description: req.Description,
		ParentID:    req.ParentID,
	}

	if err := ch.categoriService.Update(ctx, updateCategory); err != nil {
		logrus.Errorf("[CategoryHandler-3] CreateCategory : %v", err)
		if err.Error() == "409" {
			resp.Message = "Category already exists"
			resp.Data = nil
			return c.JSON(http.StatusConflict, resp)
		}
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusUnprocessableEntity, resp)
	}

	resp.Message = "Update Category success"
	resp.Data = nil
	return c.JSON(http.StatusOK, resp)
}

// GetByIDAdmin implements [CategoryHandlerInterface].
func (ch *categoryHandler) GetByIDAdmin(c echo.Context) error {
	var (
		resp         = response.DefaultResponse{}
		ctx          = c.Request().Context()
		respCategory = response.CategoryDetailAdminResponse{}
	)

	categoryIDString := c.Param("id")
	if categoryIDString == "" {
		log.Errorf("[CategoryHandler-1] GetByID Admin : Category ID is required!")
		resp.Message = "Category ID is required"
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	categorID, err := strconv.Atoi(categoryIDString)
	if err != nil {
		log.Errorf("[CategoryHandler-2] GetByID Admin : %v", err)
		resp.Message = "Invalid Category ID"
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	category, err := ch.categoriService.GetByID(ctx, int64(categorID))
	if err != nil {
		log.Errorf("[CategoryHandler-3] GetByID Admin : %v", err)
		if err.Error() == "404" {
			resp.Message = "Category not found"
			resp.Data = nil
			return c.JSON(http.StatusNotFound, resp)
		}
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	respCategory.ID = category.ID
	respCategory.Name = category.Name
	respCategory.Icon = category.Icon
	respCategory.Slug = category.Slug
	respCategory.Status = category.Status
	respCategory.Description = category.Description

	resp.Message = "success"
	resp.Data = respCategory
	return c.JSON(http.StatusOK, resp)
}

// GetBySlugAdmin implements [CategoryHandlerInterface].
func (ch *categoryHandler) GetBySlugAdmin(c echo.Context) error {
	var (
		resp = response.DefaultResponse{}
		ctx  = c.Request().Context()
	)

	categorySlugString := c.Param("slug")
	if categorySlugString == "" {
		log.Errorf("[CategoryHandler-1] GetBySlug Admin : Category Slug is required!")
		resp.Message = "Category ID is required"
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	category, err := ch.categoriService.GetBySlug(ctx, categorySlugString)
	if err != nil {
		log.Errorf("[CategoryHandler-2] GetBySlug Admin : %v", err)
		if err.Error() == "404" {
			resp.Message = "Category not found"
			resp.Data = nil
			return c.JSON(http.StatusNotFound, resp)
		}
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	respCategory := response.CategoryDetailAdminResponse{
		ID:          category.ID,
		Name:        category.Name,
		Icon:        category.Icon,
		Slug:        category.Slug,
		Status:      category.Status,
		Description: category.Description,
	}

	resp.Message = "success"
	resp.Data = respCategory
	return c.JSON(http.StatusOK, resp)
}

// GetAllAdmin implements [CategoryHandlerInterface].
func (ch *categoryHandler) GetAllAdmin(c echo.Context) error {

	var (
		resp           = response.DefaultWithPaginationResponse{}
		ctx            = c.Request().Context()
		respCategories = []response.CategoryAdminResponse{}
	)

	search := c.QueryParam("search")

	// karena default nya ingin orderBy = created_at, maka inisialisasi di awal
	orderBy := "created_at"
	if c.QueryParam("orderBy") != "" {
		orderBy = c.QueryParam("orderBy")
	}

	// ini juga sama dengan orderBy, inisiasi dulu by default ke "Desc"
	orderType := "desc"
	if c.QueryParam("orderType") != "" {
		orderType = c.QueryParam("orderType")
	}

	var page int64 = 1
	// cek Query param Page terisi atau tidak
	if pageStr := c.QueryParam("page"); pageStr != "" {

		// kalo Query Param terisi maka tampung di pageStr
		// convert dari String ke int64
		page, _ = conv.StringToInt64(pageStr)

		// validasi jika user kirim nilai negativ atau 0
		// reset ke page 1, page tidak boleh 0 atau negative, minimal page 1
		if page <= 0 {
			page = 1
		}
	}

	// limit juga sama dengan page
	var limit int64 = 10
	if limitStr := c.QueryParam("limit"); limitStr != "" {
		limit, _ = conv.StringToInt64(limitStr)
		if limit <= 0 {
			limit = 10
		}
	}

	reqPagination := entity.QueryStringEntity{
		Search:    search,
		OrderBy:   orderBy,
		OrderType: orderType,
		Page:      int(page),
		Limit:     int(limit),
	}

	// menggunakan getAllAdmin di service
	results, totalData, totalPage, err := ch.categoriService.GetAll(ctx, reqPagination)
	if err != nil {
		log.Errorf("[CategoryHandler-1] GetAllAdmin : %v", err)
		if err.Error() == "404" {
			resp.Message = "Data not found"
			resp.Data = nil
			return c.JSON(http.StatusNotFound, resp)
		}
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	for _, result := range results {
		respCategories = append(respCategories, response.CategoryAdminResponse{
			ID:           result.ID,
			Name:         result.Name,
			Icon:         result.Icon,
			Slug:         result.Slug,
			Status:       result.Status,
			TotalProduct: len(result.Products),
		})
	}

	pagination := response.Pagination{
		Page:       page,
		TotalData:  totalData,
		Limit:      limit,
		TotalPages: totalPage,
	}

	resp.Message = "success"
	resp.Data = respCategories
	resp.Pagination = &pagination

	return c.JSON(http.StatusOK, resp)

}

func NewCategoryHandler(categoryService service.CategoryServiceInterface) CategoryHandlerInterface {
	category := &categoryHandler{categoriService: categoryService}

	return category
}
