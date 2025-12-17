package handler

import (
	"net/http"
	"user-service/config"
	"user-service/internal/adapter"
	"user-service/internal/adapter/handler/request"
	"user-service/internal/adapter/handler/response"
	"user-service/internal/core/domain/entity"
	"user-service/internal/core/service"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/sirupsen/logrus"
)

type UserHandlerInterface interface {
	SignIn(ctx echo.Context) error
}

type userHandler struct {
	userService service.UserServiceInterface
}

func NewUserHandler(e *echo.Echo, userService service.UserServiceInterface, cfg *config.Config) UserHandlerInterface {
	userHandler := &userHandler{
		userService: userService,
	}

	e.Use(middleware.Recover())
	e.POST("/signin", userHandler.SignIn)

	mid := adapter.NewMiddlewareAdapter(cfg)
	adminGroup := e.Group("/admin", mid.CheckToken())
	adminGroup.GET("/check", func(c echo.Context) error {
		return c.String(http.StatusOK, "admin access granted")
	})

	return userHandler

}

var err error

// SignIn implements UserHandlerInterface.
func (u *userHandler) SignIn(c echo.Context) error {

	var (
		req        = request.SigninRequest{}
		res        = response.DefaultResponse{}
		respSignin = response.SigningResponse{}
		ctx        = c.Request().Context()
	)

	if err = c.Bind(&req); err != nil {
		logrus.Errorf("UserHandler - SignIn - c.Bind: %v", err)
		res.Message = err.Error()
		res.Data = nil
		return c.JSON(http.StatusUnprocessableEntity, res)
	}

	if err = c.Validate(req); err != nil {
		logrus.Errorf("UserHandler - SignIn - c.Validate: %v", err)
		res.Message = err.Error()
		res.Data = nil
		return c.JSON(http.StatusUnprocessableEntity, res)
	}

	reqEntity := entity.UserEntity{
		Email:    req.Email,
		Password: req.Password,
	}
	user, token, err := u.userService.SignIn(ctx, reqEntity)
	if err != nil {

		if err.Error() == "404" {
			logrus.Errorf("UserHandler - SignIn - u.userService.SignIn: %s", "user not found")
			res.Message = "user not found"
			res.Data = nil
			return c.JSON(http.StatusNotFound, res)
		}

		logrus.Errorf("UserHandler - SignIn - u.userService.SignIn: %v", err)
		res.Message = err.Error()
		res.Data = nil
		return c.JSON(http.StatusUnauthorized, res)
	}

	respSignin.ID = user.ID
	respSignin.Name = user.Name
	respSignin.Email = user.Email
	respSignin.Phone = user.Phone
	respSignin.Latitude = user.Latitude
	respSignin.Longitude = user.Longitude
	respSignin.Role = user.RoleName
	respSignin.AccessToken = token
	// respSignin.Is_Verified = user.IsVerified

	res.Message = "success signin"
	res.Data = respSignin

	return c.JSON(http.StatusOK, res)

}
