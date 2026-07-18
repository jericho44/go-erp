package controller

import (
	"net/http"

	"go-boilerplate/internal/constants"
	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/company/dto"
	"go-boilerplate/internal/modules/company/service"
	"go-boilerplate/internal/response"
	appval "go-boilerplate/internal/validator"

	"github.com/gin-gonic/gin"
)

type CompanyController interface {
	GetCompany(c *gin.Context)
	UpdateCompany(c *gin.Context)

	// Branch
	CreateBranch(c *gin.Context)
	GetBranch(c *gin.Context)
	ListBranches(c *gin.Context)
	UpdateBranch(c *gin.Context)
	DeleteBranch(c *gin.Context)

	// Department
	CreateDepartment(c *gin.Context)
	GetDepartment(c *gin.Context)
	ListDepartments(c *gin.Context)
	UpdateDepartment(c *gin.Context)
	DeleteDepartment(c *gin.Context)

	// Position
	CreatePosition(c *gin.Context)
	GetPosition(c *gin.Context)
	ListPositions(c *gin.Context)
	UpdatePosition(c *gin.Context)
	DeletePosition(c *gin.Context)
}

type companyControllerImpl struct {
	svc service.CompanyService
}

func NewCompanyController(svc service.CompanyService) CompanyController {
	return &companyControllerImpl{svc: svc}
}

func (ctrl *companyControllerImpl) GetUserID(c *gin.Context) *uint64 {
	if val, exists := c.Get(string(constants.UserIDKey)); exists {
		if id, ok := val.(uint64); ok {
			return &id
		}
	}
	return nil
}

func (ctrl *companyControllerImpl) GetCompany(c *gin.Context) {
	res, err := ctrl.svc.GetCompany()
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Company profile retrieved successfully", res)
}

func (ctrl *companyControllerImpl) UpdateCompany(c *gin.Context) {
	var req dto.UpdateCompanyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		formattedErr := appval.FormatValidationError(err)
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), formattedErr)
		return
	}
	userID := ctrl.GetUserID(c)
	res, err := ctrl.svc.UpdateCompany(req, userID)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Company profile updated successfully", res)
}

// Branch
func (ctrl *companyControllerImpl) CreateBranch(c *gin.Context) {
	var req dto.CreateBranchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		formattedErr := appval.FormatValidationError(err)
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), formattedErr)
		return
	}
	userID := ctrl.GetUserID(c)
	res, err := ctrl.svc.CreateBranch(req, userID)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Branch created successfully", res)
}

func (ctrl *companyControllerImpl) GetBranch(c *gin.Context) {
	uuid := c.Param("uuid")
	res, err := ctrl.svc.GetBranchByUUID(uuid)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Branch retrieved successfully", res)
}

func (ctrl *companyControllerImpl) ListBranches(c *gin.Context) {
	params := helpers.GetPaginationParams(c)
	res, total, err := ctrl.svc.ListBranches(params)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.SuccessPaginated(c, http.StatusOK, "Branches retrieved successfully", res, params.Page, params.Limit, total)
}

func (ctrl *companyControllerImpl) UpdateBranch(c *gin.Context) {
	uuid := c.Param("uuid")
	var req dto.UpdateBranchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		formattedErr := appval.FormatValidationError(err)
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), formattedErr)
		return
	}
	userID := ctrl.GetUserID(c)
	res, err := ctrl.svc.UpdateBranch(uuid, req, userID)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Branch updated successfully", res)
}

func (ctrl *companyControllerImpl) DeleteBranch(c *gin.Context) {
	uuid := c.Param("uuid")
	userID := ctrl.GetUserID(c)
	err := ctrl.svc.DeleteBranch(uuid, userID)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Branch deleted successfully", nil)
}

// Department
func (ctrl *companyControllerImpl) CreateDepartment(c *gin.Context) {
	var req dto.CreateDepartmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		formattedErr := appval.FormatValidationError(err)
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), formattedErr)
		return
	}
	userID := ctrl.GetUserID(c)
	res, err := ctrl.svc.CreateDepartment(req, userID)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Department created successfully", res)
}

func (ctrl *companyControllerImpl) GetDepartment(c *gin.Context) {
	uuid := c.Param("uuid")
	res, err := ctrl.svc.GetDepartmentByUUID(uuid)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Department retrieved successfully", res)
}

func (ctrl *companyControllerImpl) ListDepartments(c *gin.Context) {
	params := helpers.GetPaginationParams(c)
	res, total, err := ctrl.svc.ListDepartments(params)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.SuccessPaginated(c, http.StatusOK, "Departments retrieved successfully", res, params.Page, params.Limit, total)
}

func (ctrl *companyControllerImpl) UpdateDepartment(c *gin.Context) {
	uuid := c.Param("uuid")
	var req dto.UpdateDepartmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		formattedErr := appval.FormatValidationError(err)
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), formattedErr)
		return
	}
	userID := ctrl.GetUserID(c)
	res, err := ctrl.svc.UpdateDepartment(uuid, req, userID)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Department updated successfully", res)
}

func (ctrl *companyControllerImpl) DeleteDepartment(c *gin.Context) {
	uuid := c.Param("uuid")
	userID := ctrl.GetUserID(c)
	err := ctrl.svc.DeleteDepartment(uuid, userID)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Department deleted successfully", nil)
}

// Position
func (ctrl *companyControllerImpl) CreatePosition(c *gin.Context) {
	var req dto.CreatePositionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		formattedErr := appval.FormatValidationError(err)
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), formattedErr)
		return
	}
	userID := ctrl.GetUserID(c)
	res, err := ctrl.svc.CreatePosition(req, userID)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Position created successfully", res)
}

func (ctrl *companyControllerImpl) GetPosition(c *gin.Context) {
	uuid := c.Param("uuid")
	res, err := ctrl.svc.GetPositionByUUID(uuid)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Position retrieved successfully", res)
}

func (ctrl *companyControllerImpl) ListPositions(c *gin.Context) {
	params := helpers.GetPaginationParams(c)
	res, total, err := ctrl.svc.ListPositions(params)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.SuccessPaginated(c, http.StatusOK, "Positions retrieved successfully", res, params.Page, params.Limit, total)
}

func (ctrl *companyControllerImpl) UpdatePosition(c *gin.Context) {
	uuid := c.Param("uuid")
	var req dto.UpdatePositionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		formattedErr := appval.FormatValidationError(err)
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), formattedErr)
		return
	}
	userID := ctrl.GetUserID(c)
	res, err := ctrl.svc.UpdatePosition(uuid, req, userID)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Position updated successfully", res)
}

func (ctrl *companyControllerImpl) DeletePosition(c *gin.Context) {
	uuid := c.Param("uuid")
	userID := ctrl.GetUserID(c)
	err := ctrl.svc.DeletePosition(uuid, userID)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Position deleted successfully", nil)
}
