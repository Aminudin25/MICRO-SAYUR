package apps

import (
	"net/http"
	"user-service/config"
	"user-service/internal/adapter/handler"
	mw "user-service/internal/adapter/middleware"
	"user-service/internal/adapter/repository"
	"user-service/internal/adapter/storage"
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

	// Setup custom validator
	customValidator := validator.NewValidator()
	en.RegisterDefaultTranslations(customValidator.Validator, customValidator.Translator)
	e.Validator = customValidator

	// Initialize repositories
	userRepo := repository.NewUserRepository(db.DB)
	verificationTokenRepo := repository.NewVerificationTokenRepository(db.DB)
	roleRepo := repository.NewRoleRepository(db.DB)

	// Initialize services
	jwtService := service.NewJwtService(cfg)
	storageService := storage.NewSupabase(cfg)
	userService := service.NewUserService(userRepo, cfg, jwtService, verificationTokenRepo)
	roleService := service.NewRoleService(roleRepo)

	// Initialize handlers
	userHandler := handler.NewUserHandler(userService)
	uploadImageHandler := handler.NewUploadImage(e, userService, cfg, storageService, jwtService)
	roleHandler := handler.NewRoleHandler(roleService, jwtService, cfg)

	// Define all endpoints here
	e.POST("/signin", userHandler.SignIn)
	e.POST("/signup", userHandler.CreateUserAccount)
	e.POST("/forget-password", userHandler.ForgetPassword)
	e.GET("/verify-account", userHandler.VerifyAccount)
	e.PUT("/update-password", userHandler.UpdatePassword)

	e.GET("/api/check", func(c echo.Context) error {
		return c.String(200, "OK")
	})

	// define all endpoints Admin here
	mid := mw.NewMiddlewareAdapter(cfg, jwtService)
	adminGroup := e.Group("/admin", mid.CheckToken())
	adminGroup.GET("/roles", roleHandler.GetAllRoles)
	adminGroup.GET("/roles/:id", roleHandler.GetRoleByID)
	adminGroup.POST("/roles", roleHandler.CreateRole)
	adminGroup.PUT("/roles/:id", roleHandler.UpdateRole)
	adminGroup.DELETE("/roles/:id", roleHandler.DeleteRole)

	// Customer endpoints for admin
	adminGroup.GET("/customers", userHandler.GetAllCustomers)
	adminGroup.GET("/customers/:id", userHandler.GetCustomerByID)
	adminGroup.PUT("/customers/:id", userHandler.UpdateCustomerAccount)
	adminGroup.DELETE("/customers/:id", userHandler.DeleteCustomerAccount)
	adminGroup.POST("/customers", userHandler.CreateCustomerAccount)

	adminGroup.GET("/check", func(c echo.Context) error {
		return c.String(http.StatusOK, "admin access granted")
	})
	/////////////////////////////////////////////////////////////

	// define all endpoints Users here
	authGroup := e.Group("/auth", mid.CheckToken())
	authGroup.POST("/profile/upload-image", uploadImageHandler.UploadImage)
	authGroup.PUT("/profile", userHandler.UpdateProfile)

}
