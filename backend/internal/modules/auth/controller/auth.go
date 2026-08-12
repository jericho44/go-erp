package controller

import (
	"net/http"

	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/auth/dto"
	"go-boilerplate/internal/modules/auth/service"
	"go-boilerplate/internal/response"
	appval "go-boilerplate/internal/validator"

	"github.com/gin-gonic/gin"
)

type AuthController interface {
	Register(c *gin.Context)
	Login(c *gin.Context)
	RefreshToken(c *gin.Context)
	Me(c *gin.Context)

	// User Management & RBAC
	ListUsers(c *gin.Context)
	GetUserDetail(c *gin.Context)
	UpdateUserStatus(c *gin.Context)
	AssignRoles(c *gin.Context)
	AssignPermissions(c *gin.Context)
	ListRoles(c *gin.Context)
	ListPermissions(c *gin.Context)
}

type authController struct {
	svc service.AuthService
}

func NewAuthController(svc service.AuthService) AuthController {
	return &authController{svc: svc}
}

// Register registers a new user
func (ctrl *authController) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		formattedErr := appval.FormatValidationError(err)
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), formattedErr)
		return
	}

	res, err := ctrl.svc.Register(req)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}

	response.Success(c, http.StatusCreated, "User registered successfully", res)
}

// Login authenticates a user and returns tokens
func (ctrl *authController) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		formattedErr := appval.FormatValidationError(err)
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), formattedErr)
		return
	}

	res, err := ctrl.svc.Login(req)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}

	response.Success(c, http.StatusOK, "Login successful", res)
}

// RefreshToken refreshes expired access token
func (ctrl *authController) RefreshToken(c *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		formattedErr := appval.FormatValidationError(err)
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), formattedErr)
		return
	}

	access, refresh, err := ctrl.svc.RefreshToken(req)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}

	response.Success(c, http.StatusOK, "Token refreshed successfully", gin.H{
		"access_token":  access,
		"refresh_token": refresh,
	})
}

// Me retrieves current authenticated user profile
func (ctrl *authController) Me(c *gin.Context) {
	// Retrieve UUID from context (injected by AuthRequired middleware)
	userUUID, exists := c.Get("UserUUID")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized context", string(apperr.ErrCodeAuth), nil)
		return
	}

	res, err := ctrl.svc.GetUserProfile(userUUID.(string))
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}

	response.Success(c, http.StatusOK, "User profile retrieved", res)
}

// ListUsers retrieves paginated user list
func (ctrl *authController) ListUsers(c *gin.Context) {
	params := helpers.GetPaginationParams(c)
	res, total, err := ctrl.svc.ListUsers(params)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.SuccessPaginated(c, http.StatusOK, "Users retrieved successfully", res, params.Page, params.Limit, total)
}

// GetUserDetail retrieves single user detail with roles & permissions
func (ctrl *authController) GetUserDetail(c *gin.Context) {
	res, err := ctrl.svc.GetUserDetail(c.Param("uuid"))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error(), string(apperr.ErrCodeNotFound), nil)
		return
	}
	response.Success(c, http.StatusOK, "User detail retrieved successfully", res)
}

// UpdateUserStatus updates user status (active, inactive, suspended)
func (ctrl *authController) UpdateUserStatus(c *gin.Context) {
	var req dto.UpdateUserStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), err.Error())
		return
	}
	if err := ctrl.svc.UpdateUserStatus(c.Param("uuid"), req.Status); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "User status updated successfully", nil)
}

// AssignRoles assigns roles to a user
func (ctrl *authController) AssignRoles(c *gin.Context) {
	var req dto.AssignUserRolesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), err.Error())
		return
	}
	if err := ctrl.svc.AssignRolesToUser(c.Param("uuid"), req.RoleUUIDs); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "User roles assigned successfully", nil)
}

// AssignPermissions assigns granular permission overrides to a user
func (ctrl *authController) AssignPermissions(c *gin.Context) {
	var req dto.AssignUserPermissionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), err.Error())
		return
	}
	if err := ctrl.svc.AssignPermissionsToUser(c.Param("uuid"), req.Permissions); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "User permissions updated successfully", nil)
}

// ListRoles lists all available roles
func (ctrl *authController) ListRoles(c *gin.Context) {
	res, err := ctrl.svc.ListRoles()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Roles retrieved successfully", res)
}

// ListPermissions lists all system permissions
func (ctrl *authController) ListPermissions(c *gin.Context) {
	res, err := ctrl.svc.ListPermissions()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Permissions retrieved successfully", res)
}

