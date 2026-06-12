package apps

import (
	"product-service/config"
	"product-service/internal/adapter/handler"
	"product-service/internal/adapter/repository"
	"product-service/internal/core/service"

	"github.com/labstack/echo/middleware"
	"github.com/labstack/echo/v4"
)

func SetupRouter(e *echo.Echo, cfg *config.Config) {
	// Implementation for setting up the router goes here

	db, err := cfg.ConnectionPostgres()
	if err != nil {
		panic("Failed to connect to database: " + err.Error())
	}

	// Setup custom validator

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

	// endpoint Admin

}
