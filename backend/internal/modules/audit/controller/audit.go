package controller

import (
	"net/http"

	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/audit/service"
	"go-boilerplate/internal/response"

	"github.com/gin-gonic/gin"
)

type AuditController interface {
	ListLogs(c *gin.Context)
	GetLog(c *gin.Context)
}

type auditControllerImpl struct {
	svc service.AuditService
}

func NewAuditController(svc service.AuditService) AuditController {
	return &auditControllerImpl{svc: svc}
}

func (ctrl *auditControllerImpl) ListLogs(c *gin.Context) {
	params := helpers.GetPaginationParams(c)
	module := c.Query("module")
	action := c.Query("action")

	logs, total, err := ctrl.svc.ListLogs(params, module, action)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.SuccessPaginated(c, http.StatusOK, "Audit logs retrieved successfully", logs, params.Page, params.Limit, total)
}

func (ctrl *auditControllerImpl) GetLog(c *gin.Context) {
	log, err := ctrl.svc.GetLog(c.Param("uuid"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Audit log not found", string(apperr.ErrCodeNotFound), nil)
		return
	}
	response.Success(c, http.StatusOK, "Audit log retrieved successfully", log)
}
