package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"user-service/config"
	"user-service/internal/adapter/handler/request"
	"user-service/internal/adapter/handler/response"
	"user-service/internal/core/domain/entity"
	"user-service/internal/core/service"

	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
)

type RoleHandlerInterface interface {
	// Define methods for role handler
	GetAllRoles(c echo.Context) error
	GetRoleByID(c echo.Context) error
	CreateRole(c echo.Context) error
	UpdateRole(c echo.Context) error
	DeleteRole(c echo.Context) error
}

type roleHandler struct {
	// Add necessary fields, e.g., service interfaces
	roleService service.RoleServiceInterface
}

// CreateRole implements [RoleHandlerInterface].
func (r *roleHandler) CreateRole(c echo.Context) error {
	var (
		req     = request.RoleRequest{}
		resp    = response.DefaultResponse{}
		ctx     = c.Request().Context()
		jwtData = entity.JwtUserData{}
	)

	user := c.Get("user").(string)
	if user == "" {
		log.Errorf("[RoleHandler-1] CreateRole : %s", "user token not found")
		resp.Message = "User not found"
		resp.Data = nil
		return c.JSON(http.StatusNotFound, resp)
	}

	err := json.Unmarshal([]byte(user), &jwtData)
	if err != nil {
		log.Errorf("[RoleHandler-2] CreateRole : %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	if jwtData.RoleName != "Super Admin" {
		log.Errorf("[RoleHandler-3] CreateRole : %s", "user does not have permission to create role")
		resp.Message = "You do not have permission to create role"
		resp.Data = nil
		return c.JSON(http.StatusForbidden, resp)
	}

	if err := c.Bind(&req); err != nil {
		log.Errorf("[RoleHandler-3] Create : %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusUnprocessableEntity, resp)
	}

	if err := c.Validate(&req); err != nil {
		log.Errorf("[RoleHandler-4] Create : %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	roleEntity := entity.RoleEntity{
		Name: req.Name,
	}

	err = r.roleService.CreateRole(ctx, roleEntity)
	if err != nil {
		log.Errorf("[RoleHandler-5] Create : %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusInternalServerError, resp)
	}

	resp.Message = "Role created successfully"
	resp.Data = nil
	return c.JSON(http.StatusOK, resp)

}

// DeleteRole implements [RoleHandlerInterface].
func (r *roleHandler) DeleteRole(c echo.Context) error {
	var (
		resp    = response.DefaultResponse{}
		ctx     = c.Request().Context()
		jwtData = entity.JwtUserData{}
	)

	user := c.Get("user").(string)
	if user == "" {
		log.Errorf("[RoleHandler-1] Delete : %s", "user token not found")
		resp.Message = "User not found"
		resp.Data = nil
		return c.JSON(http.StatusNotFound, resp)
	}

	err := json.Unmarshal([]byte(user), &jwtData)
	if err != nil {
		log.Errorf("[RoleHandler-2] Delete : %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	if jwtData.RoleName != "Super Admin" {
		log.Errorf("[RoleHandler-3] Delete : %s", "user does not have permission to delete role")
		resp.Message = "You do not have permission to delete role"
		resp.Data = nil
		return c.JSON(http.StatusForbidden, resp)
	}

	roleIDString := c.Param("id")
	if roleIDString == "" {
		log.Errorf("[RoleHandler-4] Delete : role ID is required")
		resp.Message = "Role ID is required"
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	roleID, err := strconv.Atoi(roleIDString)
	if err != nil {
		log.Errorf("[RoleHandler-5] Delete : %v", err)
		resp.Message = "Invalid role ID"
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	err = r.roleService.DeleteRole(ctx, int64(roleID))
	if err != nil {
		log.Errorf("[RoleHandler-6] Delete : %v", err)
		if err.Error() == "404" {
			resp.Message = "Role not found"
			resp.Data = nil
			return c.JSON(http.StatusNotFound, resp)
		}
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusInternalServerError, resp)
	}

	resp.Message = "Role deleted successfully"
	resp.Data = nil
	return c.JSON(http.StatusOK, resp)
}

// GetAllRoles implements [RoleHandlerInterface].
func (r *roleHandler) GetAllRoles(c echo.Context) error {
	var (
		respRole = []response.RoleResponse{}
		resp     = response.DefaultResponse{}
		ctx      = c.Request().Context()
		// jwtData  = entity.JwtUserData{}
	)

	user := c.Get("user").(string)
	if user == "" {
		log.Errorf("[RoleHandler-1] GetAll : %s", "user token not found")
		resp.Message = "User not found"
		resp.Data = nil
		return c.JSON(http.StatusNotFound, resp)
	}

	// err := json.Unmarshal([]byte(user), &jwtData)
	// if err != nil {
	// 	log.Errorf("[RoleHandler-2] GetAll : %v", err)
	// 	resp.Message = err.Error()
	// 	resp.Data = nil
	// 	return c.JSON(http.StatusBadRequest, resp)
	// }

	// if jwtData.RoleName != "Super Admin" {
	// 	log.Errorf("[RoleHandler-3] GetAll : %s", "user does not have permission to get all roles")
	// 	resp.Message = "You do not have permission to get all roles"
	// 	resp.Data = nil
	// 	return c.JSON(http.StatusForbidden, resp)
	// }

	search := c.QueryParam("search")

	roles, err := r.roleService.GetAllRoles(ctx, search)
	if err != nil {
		log.Errorf("[RoleHandler-4] GetAll : %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusInternalServerError, resp)
	}

	for _, role := range roles {
		respRole = append(respRole, response.RoleResponse{
			ID:   role.ID,
			Name: role.Name,
		})
	}

	resp.Message = "Roles retrieved successfully"
	resp.Data = respRole
	return c.JSON(http.StatusOK, resp)
}

// GetRoleByID implements [RoleHandlerInterface].
func (r *roleHandler) GetRoleByID(c echo.Context) error {
	var (
		resp    = response.DefaultResponse{}
		ctx     = c.Request().Context()
		jwtData = entity.JwtUserData{}
	)

	user := c.Get("user").(string)
	if user == "" {
		log.Errorf("[RoleHandler-1] GetByID : %s", "user token not found")
		resp.Message = "User not found"
		resp.Data = nil
		return c.JSON(http.StatusNotFound, resp)
	}

	err := json.Unmarshal([]byte(user), &jwtData)
	if err != nil {
		log.Errorf("[RoleHandler-2] GetByID : %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	if jwtData.RoleName != "Super Admin" {
		log.Errorf("[RoleHandler-3] GetByID : %s", "user does not have permission to get role by ID")
		resp.Message = "You do not have permission to get role by ID"
		resp.Data = nil
		return c.JSON(http.StatusForbidden, resp)
	}

	roleIDString := c.Param("id")
	if roleIDString == "" {
		log.Errorf("[RoleHandler-4] GetByID : role ID is required")
		resp.Message = "Role ID is required"
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	roleID, err := strconv.Atoi(roleIDString)
	if err != nil {
		log.Errorf("[RoleHandler-5] GetByID : %v", err)
		resp.Message = "Invalid role ID"
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	role, err := r.roleService.GetRoleByID(ctx, int64(roleID))
	if err != nil {
		log.Errorf("[RoleHandler-6] GetByID : %v", err)
		if err.Error() == "404" {
			resp.Message = "Role not found"
			resp.Data = nil
			return c.JSON(http.StatusNotFound, resp)
		}

		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusInternalServerError, resp)
	}

	respRole := response.RoleResponse{
		ID:   role.ID,
		Name: role.Name,
	}

	resp.Message = "Role retrieved successfully"
	resp.Data = respRole
	return c.JSON(http.StatusOK, resp)
}

// UpdateRole implements [RoleHandlerInterface].
func (r *roleHandler) UpdateRole(c echo.Context) error {
	var (
		req     = request.RoleRequest{}
		resp    = response.DefaultResponse{}
		ctx     = c.Request().Context()
		jwtData = entity.JwtUserData{}
	)

	user := c.Get("user").(string)
	if user == "" {
		log.Errorf("[RoleHandler-1] Update : %s", "user token not found")
		resp.Message = "User not found"
		resp.Data = nil
		return c.JSON(http.StatusNotFound, resp)
	}

	err := json.Unmarshal([]byte(user), &jwtData)
	if err != nil {
		log.Errorf("[RoleHandler-2] Update : %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	if jwtData.RoleName != "Super Admin" {
		log.Errorf("[RoleHandler-3] Update : %s", "user does not have permission to update role")
		resp.Message = "You do not have permission to update role"
		resp.Data = nil
		return c.JSON(http.StatusForbidden, resp)
	}

	roleIDString := c.Param("id")
	if roleIDString == "" {
		log.Errorf("[RoleHandler-4] Update : role ID is required")
		resp.Message = "Role ID is required"
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	roleID, err := strconv.Atoi(roleIDString)
	if err != nil {
		log.Errorf("[RoleHandler-5] Update : %v", err)
		resp.Message = "Invalid role ID"
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	if err := c.Bind(&req); err != nil {
		log.Errorf("[RoleHandler-6] Update : %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusUnprocessableEntity, resp)
	}

	if err := c.Validate(&req); err != nil {
		log.Errorf("[RoleHandler-7] Update : %v", err)
		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusBadRequest, resp)
	}

	roleEntity := entity.RoleEntity{
		ID:   int64(roleID),
		Name: req.Name,
	}

	err = r.roleService.UpdateRole(ctx, roleEntity)
	if err != nil {
		log.Errorf("[RoleHandler-8] Update : %v", err)
		if err.Error() == "404" {
			resp.Message = "Role not found"
			resp.Data = nil
			return c.JSON(http.StatusNotFound, resp)
		}

		resp.Message = err.Error()
		resp.Data = nil
		return c.JSON(http.StatusInternalServerError, resp)
	}

	resp.Message = "Role updated successfully"
	resp.Data = nil
	return c.JSON(http.StatusOK, resp)
}

func NewRoleHandler(roleService service.RoleServiceInterface, jwtService service.JwtServiceInterface, cfg *config.Config) RoleHandlerInterface {
	return &roleHandler{
		roleService: roleService,
	}
}
