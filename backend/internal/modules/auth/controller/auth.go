package controller

import (
	"net/http"

	apperr "go-boilerplate/internal/errors"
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
