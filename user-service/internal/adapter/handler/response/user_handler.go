package response

import (
	"net/http"
	"user-service/internal/adapter/handler/request"
	"user-service/internal/adapter/handler/response"
	"user-service/internal/core/service"

	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
)

type UserHandlerInterface interface {
	SignIn(ctx echo.Context) error
}

type userHandler struct {
	userService service.UserServiceInterface
}

func NewUserHandler(userService service.UserServiceInterface) UserHandlerInterface {
	return &userHandler{
		userService: userService,
	}

}

var err error

// SignIn implements UserHandlerInterface.
func (u *userHandler) SignIn(c echo.Context) error {

	var (
		request    = request.SigninRequest{}
		response   = response.DefaultResponse{}
		respSignin = response.SigningResponse{}
		ctx        = c.Request().Context()
	)

	if err = c.Bind(&request); err != nil {
		logrus.Errorf("UserHandler - SignIn - c.Bind: %v", err)
		response.message = err.Error()
		return c.JSON(http.StatusUnprocessableEntity, response)
	}

	panic("unimplemented")
}
