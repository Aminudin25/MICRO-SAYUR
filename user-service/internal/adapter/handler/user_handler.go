package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"user-service/internal/adapter/handler/request"
	"user-service/internal/adapter/handler/response"
	"user-service/internal/core/domain/entity"
	"user-service/internal/core/service"
	"user-service/utils/conv"

	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
	"github.com/sirupsen/logrus"
)

type UserHandlerInterface interface {
	SignIn(c echo.Context) error
	CreateUserAccount(c echo.Context) error
	ForgetPassword(c echo.Context) error
	VerifyAccount(c echo.Context) error
	UpdatePassword(c echo.Context) error
	GetProfile(c echo.Context) error
	UpdateProfile(c echo.Context) error

	// CustomerHandlerInterface
	GetAllCustomers(c echo.Context) error
	GetCustomerByID(c echo.Context) error
	CreateCustomerAccount(c echo.Context) error
	UpdateCustomerAccount(c echo.Context) error
	DeleteCustomerAccount(c echo.Context) error
}

type userHandler struct {
	userService service.UserServiceInterface
}

// DeleteCustomerAccount implements [UserHandlerInterface].
func (u *userHandler) DeleteCustomerAccount(c echo.Context) error {
	var (
		resp = response.DefaultResponse{}
		ctx  = c.Request().Context()
	)

	idParamStr := c.Param("id")
	if idParamStr == "" {
		logrus.Errorf("UserHandler - DeleteCustomerAccount: %s", "user ID is required")
		resp.Message = "user ID is required"
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	idParam, err := conv.StringToInt64(idParamStr)
	if err != nil {
		logrus.Errorf("UserHandler - DeleteCustomerAccount: %v", err)
		resp.Message = "invalid user ID"
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	err = u.userService.DeleteCustomerAccount(ctx, idParam)
	if err != nil {
		logrus.Errorf("UserHandler - DeleteCustomerAccount - u.userService.DeleteCustomerAccount: %v", err)
		if err.Error() == "404" {
			resp.Message = "customer not found"
			resp.Data = nil
			return c.JSON(http.StatusNotFound, resp)
		}
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusInternalServerError, resp)
	}

	//TODO : funct delete harus mengecek apakah customer memiliki transaksi yang sedang berjalan atau tidak, jika iya maka tidak bisa dihapus

	resp.Message = "success delete customer account"
	resp.Data = nil
	return c.JSON(http.StatusOK, resp)
}

// UpdateCustomerAccount implements [UserHandlerInterface].
func (u *userHandler) UpdateCustomerAccount(c echo.Context) error {
	var (
		req = request.CreateCustomerAccountRequest{}
		res = response.DefaultResponse{}
		ctx = c.Request().Context()
	)

	if err := c.Bind(&req); err != nil {
		logrus.Errorf("UserHandler - UpdateCustomerAccount: %v", err)
		res.Message = err.Error()
		res.Data = nil
		return c.JSON(http.StatusUnprocessableEntity, res)
	}

	if err := c.Validate(req); err != nil {
		logrus.Errorf("UserHandler - UpdateCustomerAccount: %v", err)
		res.Message = err.Error()
		res.Data = nil
		return c.JSON(http.StatusUnprocessableEntity, res)
	}

	latString := ""
	longString := ""

	if req.Latitude != 0 {
		latString = strconv.FormatFloat(req.Latitude, 'g', -1, 64)
	}

	if req.Longitude != 0 {
		longString = strconv.FormatFloat(req.Longitude, 'g', -1, 64)
	}

	phoneString := fmt.Sprintf("%s", req.Phone)

	idParamStr := c.Param("id")
	if idParamStr == "" {
		logrus.Errorf("UserHandler - UpdateCustomerAccount: %s", "user ID is required")
		res.Message = "user ID is required"
		res.Data = nil
		return c.JSON(http.StatusBadRequest, res)
	}

	idParam, err := conv.StringToInt64(idParamStr)
	if err != nil {
		logrus.Errorf("UserHandler - UpdateCustomerAccount: %v", err)
		res.Message = "invalid user ID"
		res.Data = nil
		return c.JSON(http.StatusBadRequest, res)
	}

	reqEntity := entity.UserEntity{
		ID:        idParam,
		Name:      req.Name,
		Email:     req.Email,
		Address:   req.Address,
		Phone:     phoneString,
		Photo:     req.Photo,
		Latitude:  latString,
		Longitude: longString,
		RoleID:    req.RoleID,
	}

	err = u.userService.UpdateCustomerAccount(ctx, reqEntity)
	if err != nil {
		logrus.Errorf("UserHandler - UpdateCustomerAccount - u.userService.UpdateCustomerAccount: %v", err)
		if err.Error() == "404" {
			res.Message = "customer not found"
			res.Data = nil
			return c.JSON(http.StatusNotFound, res)
		}
		res.Message = err.Error()
		res.Data = nil
		return c.JSON(http.StatusInternalServerError, res)
	}

	res.Message = "success update customer account"
	res.Data = nil
	return c.JSON(http.StatusOK, res)

}

// GetCustomerByID implements [UserHandlerInterface].
func (u *userHandler) GetCustomerByID(c echo.Context) error {
	var (
		resp     = response.DefaultResponse{}
		respUser = response.CustomerResponse{}
		ctx      = c.Request().Context()
	)

	user := c.Get("user").(string)
	if user == "" {
		log.Errorf("UserHandler[1] GetAllCustomers : %s", "user token not found")
		resp.Message = "User not found"
		resp.Data = nil
		return c.JSON(http.StatusUnauthorized, resp)
	}

	idParam := c.Param("id")
	if idParam == "" {
		log.Errorf("UserHandler[2] GetCustomerByID : %s", "user ID is required")
		resp.Message = "User ID is required"
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	userID, err := conv.StringToInt64(idParam)
	if err != nil {
		log.Errorf("UserHandler[2] GetCustomerByID : %v", err)
		resp.Message = "Invalid user ID"
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	userData, err := u.userService.GetCustomerByID(ctx, userID)
	if err != nil {
		log.Errorf("UserHandler[3] GetCustomerByID : %v", err)
		if err.Error() == "404" {
			resp.Message = "Customer not found"
			resp.Data = nil
			return c.JSON(http.StatusNotFound, resp)
		}
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusInternalServerError, resp)
	}

	respUser.ID = userData.ID
	respUser.Name = userData.Name
	respUser.Email = userData.Email
	respUser.Phone = userData.Phone
	respUser.Photo = userData.Photo
	respUser.RoleID = userData.RoleID
	respUser.RoleName = userData.RoleName

	resp.Message = "Success get customer by ID"
	resp.Data = respUser
	return c.JSON(http.StatusOK, resp)

}

// GetAllCustomers implements [UserHandlerInterface].
func (u *userHandler) GetAllCustomers(c echo.Context) error {
	var (
		resp     = response.DefaultPaginationResponse{}
		respUser = []response.GetProfileResponse{}
		ctx      = c.Request().Context()
	)

	user := c.Get("user").(string)
	if user == "" {
		log.Errorf("UserHandler[1] GetAllCustomers : %s", "user token not found")
		resp.Message = "User not found"
		resp.Data = nil
		return c.JSON(http.StatusNotFound, resp)
	}

	search := c.QueryParam("search")
	orderBy := c.QueryParam("order_by")
	orderType := c.QueryParam("order_type")

	pageString := c.QueryParam("page")
	var page int64 = 1
	if pageString != "" {
		parsedPage, _ := conv.StringToInt64(pageString)
		if parsedPage >= 1 {
			page = parsedPage
		}
	}

	limitString := c.QueryParam("limit")
	var limit int64 = 10
	if limitString != "" {
		parsedLimit, _ := conv.StringToInt64(limitString)
		if parsedLimit >= 1 {
			limit = parsedLimit
		}
	}

	reqEntity := entity.QueryStringCustomer{
		Search:    search,
		Page:      page,
		Limit:     limit,
		OrderBy:   orderBy,
		OrderType: orderType,
	}

	results, countData, totalPages, err := u.userService.GetAllCustomers(ctx, reqEntity)
	if err != nil {
		log.Errorf("UserHandler[2] GetAllCustomers : %v", err)
		if err.Error() == "404" {
			resp.Message = "No customers found"
			resp.Data = nil
			return c.JSON(http.StatusNotFound, resp)
		}
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusInternalServerError, resp)
	}

	for _, result := range results {
		respUser = append(respUser, response.GetProfileResponse{
			ID:    result.ID,
			Name:  result.Name,
			Email: result.Email,
			Phone: result.Phone,
			Photo: result.Photo,
		})
	}

	resp.Message = "Success get all customers"
	resp.Data = respUser
	resp.Pagination = struct {
		Page       int64 `json:"page"`
		TotalData  int64 `json:"total_data"`
		PerPage    int64 `json:"per_page"`
		TotalPages int64 `json:"total_pages"`
	}{
		Page:       page,
		TotalData:  countData,
		PerPage:    limit,
		TotalPages: totalPages,
	}

	return c.JSON(http.StatusOK, resp)

}

// UpdateProfile implements [UserHandlerInterface].
func (u *userHandler) UpdateProfile(c echo.Context) error {
	var (
		resp    = response.DefaultResponse{}
		req     = request.UpdateProfileRequest{}
		ctx     = c.Request().Context()
		jwtData = entity.JwtUserData{}
	)

	user := c.Get("user").(string)
	if user == "" {
		log.Errorf("UserHandler[1] UpdateProfile : %s", "user token not found")
		resp.Message = "User not found"
		resp.Data = nil
		return c.JSON(http.StatusNotFound, resp)
	}

	err := json.Unmarshal([]byte(user), &jwtData)
	if err != nil {
		log.Errorf("UserHandler[2] UpdateProfile : %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	if err := c.Bind(&req); err != nil {
		log.Errorf("UserHandler[3] UpdateProfile : %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	if err = c.Validate(req); err != nil {
		log.Errorf("UserHandler[4] UpdateProfile : %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusUnprocessableEntity, resp)
	}

	// Convert latitude and longitude to string
	// 12.423 => 12.42
	latString := strconv.FormatFloat(req.Latitude, 'g', -1, 64)
	lngString := strconv.FormatFloat(req.Longitude, 'g', -1, 64)
	phoneString := fmt.Sprintf("%d", req.Phone)

	reqEntity := entity.UserEntity{
		ID:        jwtData.UserID,
		Name:      req.Name,
		Email:     req.Email,
		Address:   req.Address,
		Latitude:  latString,
		Longitude: lngString,
		Phone:     phoneString,
		Photo:     req.Photo,
	}

	err = u.userService.UpdateDataProfile(ctx, reqEntity)
	if err != nil {
		log.Errorf("UserHandler[5] UpdateProfile : %v", err)
		if err.Error() == "404" {
			resp.Message = "User not found"
			resp.Data = nil
			return c.JSON(http.StatusNotFound, resp)
		}
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusInternalServerError, resp)
	}

	resp.Message = "Success updated profile"
	resp.Data = nil
	return c.JSON(http.StatusOK, resp)

}

// GetProfile implements [UserHandlerInterface].
func (u *userHandler) GetProfile(c echo.Context) error {
	var (
		resp    = response.DefaultResponse{}
		data    = response.GetProfileResponse{}
		ctx     = c.Request().Context()
		jwtData = entity.JwtUserData{}
	)

	user := c.Get("user").(string)
	if user == "" {
		log.Errorf("UserHandler[1] GetProfile : %s", "user token not found")
		resp.Message = "User not found"
		resp.Data = nil
		return c.JSON(http.StatusNotFound, resp)
	}

	err := json.Unmarshal([]byte(user), &jwtData)
	if err != nil {
		log.Errorf("UserHandler[2] GetProfile : %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	userID := jwtData.UserID

	userData, err := u.userService.GetUserByID(ctx, userID)
	if err != nil {
		log.Errorf("UserHandler[3] GetProfile : %v", err)
		if err.Error() == "404" {
			resp.Message = "User not found"
			resp.Data = nil
			return c.JSON(http.StatusBadRequest, resp)
		}
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	data.ID = userData.ID
	data.Name = userData.Name
	data.Email = userData.Email
	data.Address = userData.Address
	data.Phone = userData.Phone
	data.Photo = userData.Photo
	data.Latitude = userData.Latitude
	data.Longitude = userData.Longitude
	data.Role = userData.RoleName

	resp.Message = "success"
	resp.Data = data
	return c.JSON(http.StatusOK, resp)

}

// UpdatePassword implements UserHandlerInterface.
func (u *userHandler) UpdatePassword(c echo.Context) error {
	var (
		resp = response.DefaultResponse{}
		req  = request.UpdatePasswordRequest{}
		ctx  = c.Request().Context()
	)

	tokenString := c.QueryParam("token")
	if tokenString == "" {
		logrus.Errorf("UserHandler - UpdatePassword: %s", "token is required")
		resp.Message = "token is required"
		resp.Data = nil
		return c.JSON(http.StatusUnprocessableEntity, resp)
	}

	if err := c.Bind(&req); err != nil {
		logrus.Errorf("UserHandler - UpdatePassword: %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	if err = c.Validate(req); err != nil {
		logrus.Errorf("UserHandler - UpdatePassword: %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusUnprocessableEntity, resp)
	}

	if req.PasswordNew != req.PasswordConfirm {
		logrus.Errorf("UserHandler - UpdatePassword: %v", err)
		resp.Message = "new password and confirm password does not match"
		resp.Data = nil
		return c.JSON(http.StatusUnprocessableEntity, resp)
	}

	reqEntity := entity.UserEntity{
		Password: req.Password,
		Token:    tokenString,
	}

	err = u.userService.UpdatePasswordByID(ctx, reqEntity)
	if err != nil {
		logrus.Errorf("[UserHandler-5] UpdatePassword: %v", err)
		if err.Error() == "404" {
			resp.Message = "User not found"
			resp.Data = nil
			return c.JSON(http.StatusNotFound, resp)
		}

		if err.Error() == "401" {
			resp.Message = "Token expired or invalid"
			resp.Data = nil
			return c.JSON(http.StatusNotFound, resp)
		}

		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusInternalServerError, resp)
	}

	resp.Message = "Success updated password"
	resp.Data = nil

	return c.JSON(http.StatusOK, resp)
}

// VerifyToken implements [UserHandlerInterface].
func (u *userHandler) VerifyAccount(c echo.Context) error {
	var (
		resp       = response.DefaultResponse{}
		respSignin = response.SigningResponse{}
		ctx        = c.Request().Context()
	)

	tokenString := c.QueryParam("token")
	if tokenString == "" {
		logrus.Errorf("UserHandler - VerifyAccount: %s", "token is required")
		resp.Message = "token is required"
		resp.Data = nil
		return c.JSON(http.StatusUnprocessableEntity, resp)
	}

	user, err := u.userService.VerifyToken(ctx, tokenString)
	if err != nil {
		if err.Error() == "404" {
			logrus.Errorf("UserHandler - VerifyAccount - u.userService.VerifyToken: %s", "token not found")
			resp.Message = "User not found"
			resp.Data = nil
			return c.JSON(http.StatusNotFound, resp)
		}

		if err.Error() == "401" {
			logrus.Errorf("UserHandler - VerifyAccount - u.userService.VerifyToken: %s", "token expired")
			resp.Message = "token expired"
			resp.Data = nil
			return c.JSON(http.StatusUnauthorized, resp)
		}

		logrus.Errorf("UserHandler - VerifyAccount - u.userService.VerifyToken: %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusInternalServerError, resp)
	}

	respSignin.ID = user.ID
	respSignin.Name = user.Name
	respSignin.Email = user.Email
	respSignin.Phone = user.Phone
	respSignin.Latitude = user.Latitude
	respSignin.Longitude = user.Longitude
	respSignin.Role = user.RoleName
	respSignin.AccessToken = user.Token

	resp.Message = "success verify account"
	resp.Data = respSignin
	return c.JSON(http.StatusOK, resp)
}

func (u *userHandler) ForgetPassword(c echo.Context) error {
	var (
		req      = request.ForgetPasswordRequest{}
		res      = response.DefaultResponse{}
		resToken = response.TokenResponse{}
		ctx      = c.Request().Context()
	)

	if err = c.Bind(&req); err != nil {
		logrus.Errorf("UserHandler - ForgetPassword: %v", err)
		res.Message = err.Error()
		res.Data = nil
		return c.JSON(http.StatusUnprocessableEntity, res)
	}
	if err = c.Validate(req); err != nil {
		logrus.Errorf("UserHandler - ForgetPassword: %v", err)
		res.Message = err.Error()
		res.Data = nil
		return c.JSON(http.StatusUnprocessableEntity, res)
	}
	reqEntity := entity.UserEntity{
		Email: req.Email,
	}
	newToken, err := u.userService.ForgetPassword(ctx, reqEntity)
	if err != nil {
		if err.Error() == "404" {
			logrus.Errorf("UserHandler - ForgetPassword - u.userService.ForgetPassword: %s", "user not found")
			res.Message = "user not found"
			res.Data = nil
			return c.JSON(http.StatusNotFound, res)
		}

		logrus.Errorf("UserHandler - ForgetPassword - u.userService.ForgetPassword: %v", err)
		res.Message = err.Error()
		res.Data = nil
		return c.JSON(http.StatusInternalServerError, res)
	}

	resToken.Token = newToken

	res.Message = "success send reset password link"
	res.Data = resToken
	return c.JSON(http.StatusOK, res)
}

// CreateCustomerAccount implements [UserHandlerInterface].
func (u *userHandler) CreateCustomerAccount(c echo.Context) error {
	var (
		req = request.CreateCustomerAccountRequest{}
		res = response.DefaultResponse{}
		ctx = c.Request().Context()
	)

	if err := c.Bind(&req); err != nil {
		logrus.Errorf("UserHandler - CreateCustomerAccount: %v", err)
		res.Message = err.Error()
		res.Data = nil
		return c.JSON(http.StatusUnprocessableEntity, res)
	}

	if err := c.Validate(req); err != nil {
		logrus.Errorf("UserHandler - CreateCustomerAccount: %v", err)
		res.Message = err.Error()
		res.Data = nil
		return c.JSON(http.StatusUnprocessableEntity, res)
	}

	latString := strconv.FormatFloat(req.Latitude, 'g', -1, 64)
	longString := strconv.FormatFloat(req.Longitude, 'g', -1, 64)

	reqEntity := entity.UserEntity{
		Name:      req.Name,
		Email:     req.Email,
		Password:  req.Password,
		Address:   req.Address,
		Phone:     req.Phone,
		Photo:     req.Photo,
		Latitude:  latString,
		Longitude: longString,
		RoleID:    req.RoleID,
	}

	err := u.userService.CreateCustomerAccount(ctx, reqEntity)
	if err != nil {
		logrus.Errorf("UserHandler - CreateCustomerAccount - u.userService.CreateCustomerAccount: %v", err)
		res.Message = err.Error()
		res.Data = nil
		return c.JSON(http.StatusInternalServerError, res)
	}

	res.Message = "success create customer account"
	res.Data = nil
	return c.JSON(http.StatusCreated, res)
}

// CreateUserAccount implements UserHandlerInterface.
func (u *userHandler) CreateUserAccount(c echo.Context) error {
	var (
		req = request.SignUpRequest{}
		res = response.DefaultResponse{}
		ctx = c.Request().Context()
	)

	if err = c.Bind(&req); err != nil {
		logrus.Errorf("UserHandler - CreateUserAccount: %v", err)
		res.Message = err.Error()
		res.Data = nil
		return c.JSON(http.StatusUnprocessableEntity, res)
	}

	if err = c.Validate(req); err != nil {
		logrus.Errorf("UserHandler - CreateUserAccount: %v", err)
		res.Message = err.Error()
		res.Data = nil
		return c.JSON(http.StatusUnprocessableEntity, res)
	}

	if req.Password != req.PasswordConfirm {
		logrus.Errorf("UserHandler - CreateUserAccount: %s", "passwords do not match")
		res.Message = "passwords do not match"
		res.Data = nil
		return c.JSON(http.StatusUnprocessableEntity, res)
	}

	reqEntity := entity.UserEntity{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	}

	err = u.userService.CreateUserAccont(ctx, reqEntity)
	if err != nil {
		logrus.Errorf("UserHandler - CreateUserAccount - u.userService.CreateUserAccont: %v", err)
		res.Message = err.Error()
		res.Data = nil
		return c.JSON(http.StatusInternalServerError, res)
	}
	res.Message = "success create user account"
	res.Data = nil
	return c.JSON(http.StatusCreated, res)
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
	respSignin.Is_Verified = user.IsVerified

	res.Message = "success signin"
	res.Data = respSignin

	return c.JSON(http.StatusOK, res)

}

func NewUserHandler(userService service.UserServiceInterface) UserHandlerInterface {
	userHandler := &userHandler{
		userService: userService,
	}

	return userHandler

}
