package controller

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"go-boilerplate/internal/constants"
	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/settings/dto"
	"go-boilerplate/internal/modules/settings/service"
	"go-boilerplate/internal/response"

	"github.com/gin-gonic/gin"
)

type SettingsController interface {
	ListSequences(c *gin.Context)
	UpdateSequence(c *gin.Context)

	// Company Profile
	GetCompanyProfile(c *gin.Context)
	UpdateCompanyProfile(c *gin.Context)
	UploadCompanyLogo(c *gin.Context)

	// System Config
	ListSystemConfigs(c *gin.Context)
	UpsertSystemConfig(c *gin.Context)
	UpdateSystemConfigValue(c *gin.Context)
}

type settingsControllerImpl struct {
	svc service.SettingsService
}

func NewSettingsController(svc service.SettingsService) SettingsController {
	return &settingsControllerImpl{svc: svc}
}

func (ctrl *settingsControllerImpl) getUserID(c *gin.Context) *uint64 {
	if val, exists := c.Get(string(constants.UserIDKey)); exists {
		if id, ok := val.(uint64); ok {
			return &id
		}
	}
	return nil
}

func (ctrl *settingsControllerImpl) ListSequences(c *gin.Context) {
	res, err := ctrl.svc.ListSequences()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Numbering sequences retrieved successfully", res)
}

func (ctrl *settingsControllerImpl) UpdateSequence(c *gin.Context) {
	module := c.Param("module")
	var req dto.UpdateSequenceRequest
	_ = c.ShouldBindJSON(&req)
	err := ctrl.svc.UpdateSequence(module, req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Numbering sequence updated successfully", nil)
}

// Company Profile
func (ctrl *settingsControllerImpl) GetCompanyProfile(c *gin.Context) {
	res, err := ctrl.svc.GetCompanyProfile()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Company profile retrieved successfully", res)
}

func (ctrl *settingsControllerImpl) UpdateCompanyProfile(c *gin.Context) {
	var req dto.UpdateCompanyProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), err.Error())
		return
	}
	res, err := ctrl.svc.UpdateCompanyProfile(req, ctrl.getUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Company profile updated successfully", res)
}

// UploadCompanyLogo handles multipart logo upload → saves to /uploads/logos/
func (ctrl *settingsControllerImpl) UploadCompanyLogo(c *gin.Context) {
	file, header, err := c.Request.FormFile("logo")
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Logo file is required", string(apperr.ErrCodeValidation), nil)
		return
	}
	defer file.Close()

	// Validate extension
	ext := strings.ToLower(filepath.Ext(header.Filename))
	allowed := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".svg": true}
	if !allowed[ext] {
		response.Error(c, http.StatusBadRequest, "Invalid file type. Allowed: jpg, jpeg, png, webp, svg", string(apperr.ErrCodeValidation), nil)
		return
	}

	// Save file
	uploadDir := "./uploads/logos"
	os.MkdirAll(uploadDir, 0755)
	filename := helpers.GenerateUUID() + ext
	destPath := filepath.Join(uploadDir, filename)

	dest, err := os.Create(destPath)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to save logo", string(apperr.ErrCodeSystem), nil)
		return
	}
	defer dest.Close()
	io.Copy(dest, file)

	logoURL := "/uploads/logos/" + filename

	// Update company profile logo URL
	existing, _ := ctrl.svc.GetCompanyProfile()
	updateReq := dto.UpdateCompanyProfileRequest{
		Name:            existing.Name,
		LegalName:       existing.LegalName,
		TaxNumber:       existing.TaxNumber,
		Address:         existing.Address,
		Phone:           existing.Phone,
		Email:           existing.Email,
		Website:         existing.Website,
		FiscalYearStart: existing.FiscalYearStart,
		BaseCurrency:    existing.BaseCurrency,
		LogoURL:         logoURL,
	}
	if updateReq.Name == "" {
		updateReq.Name = "My Company"
	}
	if updateReq.FiscalYearStart == 0 {
		updateReq.FiscalYearStart = 1
	}
	res, err := ctrl.svc.UpdateCompanyProfile(updateReq, ctrl.getUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Company logo uploaded successfully", res)
}

// System Config
func (ctrl *settingsControllerImpl) ListSystemConfigs(c *gin.Context) {
	group := c.Query("group")
	res, err := ctrl.svc.ListSystemConfigs(group)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "System configs retrieved successfully", res)
}

func (ctrl *settingsControllerImpl) UpsertSystemConfig(c *gin.Context) {
	var req dto.CreateSystemConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), err.Error())
		return
	}
	res, err := ctrl.svc.UpsertSystemConfig(req, ctrl.getUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "System config saved successfully", res)
}

func (ctrl *settingsControllerImpl) UpdateSystemConfigValue(c *gin.Context) {
	key := c.Param("key")
	var req dto.UpdateSystemConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), err.Error())
		return
	}
	res, err := ctrl.svc.UpdateSystemConfigValue(key, req.Value, ctrl.getUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "System config updated successfully", res)
}

