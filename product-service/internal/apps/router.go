package apps

import (
	"product-service/config"
	"product-service/internal/adapter/handler"
	mw "product-service/internal/adapter/middleware"
	"product-service/internal/adapter/repository"
	"product-service/internal/core/service"
	"product-service/utils/validator"

	"github.com/go-playground/validator/v10/translations/en"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func SetupRouter(e *echo.Echo, cfg *config.Config) {
	// Implementation for setting up the router goes here

	db, err := cfg.ConnectionPostgres()
	if err != nil {
		panic("Failed to connect to database: " + err.Error())
	}

	// Setup custom validator
	customValidator := validator.NewValidator()
	en.RegisterDefaultTranslations(customValidator.Validator, customValidator.Translator)
	e.Validator = customValidator

	// Inisialisasi Repository
	categoryRepository := repository.NewCategoryRepository(db.DB)
	// Inisialisasi Service
	categoryService := service.NewCategoryService(categoryRepository)
	// Inisialisasi Handler
	categoryHandler := handler.NewCategoryHandler(categoryService)

	e.Use(middleware.CORS())
	e.Use(middleware.Recover())
	e.Group("/api")

	// check API
	e.GET("/check", func(c echo.Context) error {
		return c.String(200, "OK")
	})

	mid := mw.NewMiddlewareAdapter(cfg)
	// endpoint Admin
	adminGroup := e.Group("/admin", mid.CheckToken())
	adminGroup.GET("/categories", categoryHandler.GetAllAdmin)
	adminGroup.GET("/categories/:id", categoryHandler.GetByIDAdmin)
	adminGroup.GET("/categories/:slug/slug", categoryHandler.GetBySlugAdmin)
	adminGroup.POST("/categories", categoryHandler.CreateCategory)
	adminGroup.PUT("/categories/:id", categoryHandler.UpdateCategory)
	adminGroup.DELETE("/categories/:id", categoryHandler.DeleteCategory)

}
