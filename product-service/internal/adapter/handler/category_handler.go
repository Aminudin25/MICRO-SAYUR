package handler

import (
	"net/http"
	"product-service/internal/adapter/handler/response"
	"product-service/internal/core/domain/entity"
	"product-service/internal/core/service"
	"product-service/utils/conv"

	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
)

type CategoryHandlerInterface interface {
	GetAllAdmin(c echo.Context) error
	GetByIDAdmin(c echo.Context) error
	GetBySlugAdmin(c echo.Context) error
}

type categoryHandler struct {
	categoriService service.CategoryServiceInterface
}

// GetByIDAdmin implements [CategoryHandlerInterface].
func (ch *categoryHandler) GetByIDAdmin(c echo.Context) error {
	panic("unimplemented")
}

// GetBySlugAdmin implements [CategoryHandlerInterface].
func (ch *categoryHandler) GetBySlugAdmin(c echo.Context) error {
	panic("unimplemented")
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
