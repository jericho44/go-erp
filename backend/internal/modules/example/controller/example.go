package controller

import (
	"net/http"

	"go-boilerplate/internal/constants"
	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/example/dto"
	"go-boilerplate/internal/modules/example/service"
	"go-boilerplate/internal/response"
	appval "go-boilerplate/internal/validator"

	"github.com/gin-gonic/gin"
)

type ExampleController interface {
	Create(c *gin.Context)
	Get(c *gin.Context)
	List(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
}

type exampleController struct {
	svc service.ExampleService
}

func NewExampleController(svc service.ExampleService) ExampleController {
	return &exampleController{svc: svc}
}

// GetUserID extracts current logged user ID if authenticated
func (ctrl *exampleController) GetUserID(c *gin.Context) *uint64 {
	if val, exists := c.Get(string(constants.UserIDKey)); exists {
		if id, ok := val.(uint64); ok {
			return &id
		}
	}
	return nil
}

// Create inserts a new record
func (ctrl *exampleController) Create(c *gin.Context) {
	var req dto.CreateExampleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		formattedErr := appval.FormatValidationError(err)
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), formattedErr)
		return
	}

	userID := ctrl.GetUserID(c)
	res, err := ctrl.svc.Create(req, userID)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}

	response.Success(c, http.StatusCreated, "Record created successfully", res)
}

// Get retrieves a single record by public UUID
func (ctrl *exampleController) Get(c *gin.Context) {
	uuidStr := c.Param("uuid")
	if uuidStr == "" {
		response.Error(c, http.StatusBadRequest, "Missing uuid parameter", string(apperr.ErrCodeValidation), nil)
		return
	}

	res, err := ctrl.svc.GetByUUID(uuidStr)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}

	response.Success(c, http.StatusOK, "Record retrieved successfully", res)
}

// List retrieves paginated, searchable, sorted lists of examples (Rule 116/122)
func (ctrl *exampleController) List(c *gin.Context) {
	params := helpers.GetPaginationParams(c)

	res, total, err := ctrl.svc.List(params)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}

	response.SuccessPaginated(c, http.StatusOK, "Records retrieved successfully", res, params.Page, params.Limit, total)
}

// Update updates an existing record
func (ctrl *exampleController) Update(c *gin.Context) {
	uuidStr := c.Param("uuid")
	if uuidStr == "" {
		response.Error(c, http.StatusBadRequest, "Missing uuid parameter", string(apperr.ErrCodeValidation), nil)
		return
	}

	var req dto.UpdateExampleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		formattedErr := appval.FormatValidationError(err)
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), formattedErr)
		return
	}

	userID := ctrl.GetUserID(c)
	res, err := ctrl.svc.Update(uuidStr, req, userID)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}

	response.Success(c, http.StatusOK, "Record updated successfully", res)
}

// Delete soft deletes a record by public UUID
func (ctrl *exampleController) Delete(c *gin.Context) {
	uuidStr := c.Param("uuid")
	if uuidStr == "" {
		response.Error(c, http.StatusBadRequest, "Missing uuid parameter", string(apperr.ErrCodeValidation), nil)
		return
	}

	userID := ctrl.GetUserID(c)
	err := ctrl.svc.Delete(uuidStr, userID)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}

	response.Success(c, http.StatusOK, "Record deleted successfully", nil)
}
