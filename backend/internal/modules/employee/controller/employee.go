package controller

import (
	"net/http"

	"go-boilerplate/internal/constants"
	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/employee/dto"
	"go-boilerplate/internal/modules/employee/service"
	"go-boilerplate/internal/response"
	appval "go-boilerplate/internal/validator"

	"github.com/gin-gonic/gin"
)

type EmployeeController interface {
	CreateProfile(c *gin.Context)
	GetProfile(c *gin.Context)
	ListProfiles(c *gin.Context)
	UpdateProfile(c *gin.Context)
	DeleteProfile(c *gin.Context)

	// Contracts
	AddContract(c *gin.Context)
	ListContracts(c *gin.Context)

	// Educations
	AddEducation(c *gin.Context)
	ListEducations(c *gin.Context)

	// Experiences
	AddExperience(c *gin.Context)
	ListExperiences(c *gin.Context)

	// Families
	AddFamily(c *gin.Context)
	ListFamily(c *gin.Context)

	// Documents
	AddDocument(c *gin.Context)
	ListDocuments(c *gin.Context)
}

type employeeControllerImpl struct {
	svc service.EmployeeService
}

func NewEmployeeController(svc service.EmployeeService) EmployeeController {
	return &employeeControllerImpl{svc: svc}
}

func (ctrl *employeeControllerImpl) GetUserID(c *gin.Context) *uint64 {
	if val, exists := c.Get(string(constants.UserIDKey)); exists {
		if id, ok := val.(uint64); ok {
			return &id
		}
	}
	return nil
}

func (ctrl *employeeControllerImpl) CreateProfile(c *gin.Context) {
	var req dto.CreateEmployeeProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		formattedErr := appval.FormatValidationError(err)
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), formattedErr)
		return
	}
	userID := ctrl.GetUserID(c)
	res, err := ctrl.svc.CreateProfile(req, userID)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Employee profile created successfully", res)
}

func (ctrl *employeeControllerImpl) GetProfile(c *gin.Context) {
	uuid := c.Param("uuid")
	res, err := ctrl.svc.GetProfileByUUID(uuid)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Employee profile retrieved successfully", res)
}

func (ctrl *employeeControllerImpl) ListProfiles(c *gin.Context) {
	params := helpers.GetPaginationParams(c)
	res, total, err := ctrl.svc.ListProfiles(params)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.SuccessPaginated(c, http.StatusOK, "Employee profiles retrieved successfully", res, params.Page, params.Limit, total)
}

func (ctrl *employeeControllerImpl) UpdateProfile(c *gin.Context) {
	uuid := c.Param("uuid")
	var req dto.UpdateEmployeeProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		formattedErr := appval.FormatValidationError(err)
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), formattedErr)
		return
	}
	userID := ctrl.GetUserID(c)
	res, err := ctrl.svc.UpdateProfile(uuid, req, userID)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Employee profile updated successfully", res)
}

func (ctrl *employeeControllerImpl) DeleteProfile(c *gin.Context) {
	uuid := c.Param("uuid")
	userID := ctrl.GetUserID(c)
	err := ctrl.svc.DeleteProfile(uuid, userID)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Employee profile deleted successfully", nil)
}

// Sub-tables: Contract
func (ctrl *employeeControllerImpl) AddContract(c *gin.Context) {
	uuid := c.Param("uuid")
	var req dto.CreateContractRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		formattedErr := appval.FormatValidationError(err)
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), formattedErr)
		return
	}
	userID := ctrl.GetUserID(c)
	res, err := ctrl.svc.AddContract(uuid, req, userID)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Contract added successfully", res)
}

func (ctrl *employeeControllerImpl) ListContracts(c *gin.Context) {
	uuid := c.Param("uuid")
	res, err := ctrl.svc.ListContracts(uuid)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Contracts retrieved successfully", res)
}

// Educations
func (ctrl *employeeControllerImpl) AddEducation(c *gin.Context) {
	uuid := c.Param("uuid")
	var req dto.CreateEducationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		formattedErr := appval.FormatValidationError(err)
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), formattedErr)
		return
	}
	userID := ctrl.GetUserID(c)
	res, err := ctrl.svc.AddEducation(uuid, req, userID)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Education details added successfully", res)
}

func (ctrl *employeeControllerImpl) ListEducations(c *gin.Context) {
	uuid := c.Param("uuid")
	res, err := ctrl.svc.ListEducations(uuid)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Education records retrieved successfully", res)
}

// Experiences
func (ctrl *employeeControllerImpl) AddExperience(c *gin.Context) {
	uuid := c.Param("uuid")
	var req dto.CreateExperienceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		formattedErr := appval.FormatValidationError(err)
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), formattedErr)
		return
	}
	userID := ctrl.GetUserID(c)
	res, err := ctrl.svc.AddExperience(uuid, req, userID)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Experience added successfully", res)
}

func (ctrl *employeeControllerImpl) ListExperiences(c *gin.Context) {
	uuid := c.Param("uuid")
	res, err := ctrl.svc.ListExperiences(uuid)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Experiences retrieved successfully", res)
}

// Families
func (ctrl *employeeControllerImpl) AddFamily(c *gin.Context) {
	uuid := c.Param("uuid")
	var req dto.CreateFamilyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		formattedErr := appval.FormatValidationError(err)
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), formattedErr)
		return
	}
	userID := ctrl.GetUserID(c)
	res, err := ctrl.svc.AddFamily(uuid, req, userID)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Family member added successfully", res)
}

func (ctrl *employeeControllerImpl) ListFamily(c *gin.Context) {
	uuid := c.Param("uuid")
	res, err := ctrl.svc.ListFamily(uuid)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Family members retrieved successfully", res)
}

// Documents
func (ctrl *employeeControllerImpl) AddDocument(c *gin.Context) {
	uuid := c.Param("uuid")
	var req dto.CreateDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		formattedErr := appval.FormatValidationError(err)
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), formattedErr)
		return
	}
	userID := ctrl.GetUserID(c)
	res, err := ctrl.svc.AddDocument(uuid, req, userID)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Document uploaded successfully", res)
}

func (ctrl *employeeControllerImpl) ListDocuments(c *gin.Context) {
	uuid := c.Param("uuid")
	res, err := ctrl.svc.ListDocuments(uuid)
	if err != nil {
		if appErr, ok := err.(*apperr.AppError); ok {
			response.Error(c, appErr.HTTPStatus, appErr.Message, string(appErr.Code), appErr.Details)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Documents retrieved successfully", res)
}
