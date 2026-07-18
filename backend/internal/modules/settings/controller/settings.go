package controller

import (
	"net/http"

	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/modules/settings/dto"
	"go-boilerplate/internal/modules/settings/service"
	"go-boilerplate/internal/response"

	"github.com/gin-gonic/gin"
)

type SettingsController interface {
	ListSequences(c *gin.Context)
	UpdateSequence(c *gin.Context)
}

type settingsControllerImpl struct {
	svc service.SettingsService
}

func NewSettingsController(svc service.SettingsService) SettingsController {
	return &settingsControllerImpl{svc: svc}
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
