package apps

import (
	"net/http"
	"user-service/config"
	"user-service/internal/adapter/handler"
	mw "user-service/internal/adapter/middleware"
	"user-service/internal/adapter/repository"
	"user-service/internal/core/service"
	"user-service/utils/validator"

	"github.com/go-playground/validator/v10/translations/en"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func SetupRouter(e *echo.Echo, cfg *config.Config) {
	db, err := cfg.ConnectionPostgres()
	if err != nil {
		panic("Failed to connect to database: " + err.Error())
	}

	e.Use(middleware.CORS())
	e.Use(middleware.Recover())
	e.Group("/api")

	customValidator := validator.NewValidator()
	en.RegisterDefaultTranslations(customValidator.Validator, customValidator.Translator)
	e.Validator = customValidator

	userRepo := repository.NewUserRepository(db.DB)
	jwtService := service.NewJwtService(cfg)
	verificationTokenRepo := repository.NewVerificationTokenRepository(db.DB)
	userService := service.NewUserService(userRepo, cfg, jwtService, verificationTokenRepo)
	userHandler := handler.NewUserHandler(userService)

	// Define all endpoints here
	e.POST("/signin", userHandler.SignIn)
	e.POST("/signup", userHandler.CreateUserAccount)
	e.POST("/forget-password", userHandler.ForgetPassword)
	e.GET("/verify-account", userHandler.VerifyAccount)
	e.PUT("/update-password", userHandler.UpdatePassword)

	e.GET("/api/check", func(c echo.Context) error {
		return c.String(200, "OK")
	})

	// define all endpoints admin here
	mid := mw.NewMiddlewareAdapter(cfg, jwtService)
	adminGroup := e.Group("/admin", mid.CheckToken())
	adminGroup.GET("/check", func(c echo.Context) error {
		return c.String(http.StatusOK, "admin access granted")
	})
	adminGroup.GET("/profile", userHandler.GetProfile)

}
