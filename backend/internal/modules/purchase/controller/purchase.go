package controller

import (
	"net/http"

	"go-boilerplate/internal/constants"
	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/purchase/dto"
	"go-boilerplate/internal/modules/purchase/service"
	"go-boilerplate/internal/response"

	"github.com/gin-gonic/gin"
)

type PurchaseController interface {
	// PR
	CreatePR(c *gin.Context)
	GetPR(c *gin.Context)
	ListPR(c *gin.Context)
	ApprovePR(c *gin.Context)

	// PO
	CreatePO(c *gin.Context)
	GetPO(c *gin.Context)
	ListPO(c *gin.Context)

	// Goods Receipt
	CreateReceipt(c *gin.Context)
	GetReceipt(c *gin.Context)
	ListReceipts(c *gin.Context)

	// Invoices
	CreateInvoice(c *gin.Context)
	GetInvoice(c *gin.Context)
	ListInvoices(c *gin.Context)
}

type purchaseControllerImpl struct {
	svc service.PurchaseService
}

func NewPurchaseController(svc service.PurchaseService) PurchaseController {
	return &purchaseControllerImpl{svc: svc}
}

func (ctrl *purchaseControllerImpl) GetUserID(c *gin.Context) *uint64 {
	if val, exists := c.Get(string(constants.UserIDKey)); exists {
		if id, ok := val.(uint64); ok {
			return &id
		}
	}
	return nil
}

// PR
func (ctrl *purchaseControllerImpl) CreatePR(c *gin.Context) {
	var req dto.CreatePRRequest
	_ = c.ShouldBindJSON(&req)
	res, err := ctrl.svc.CreatePR(req, ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Purchase Request created successfully", res)
}

func (ctrl *purchaseControllerImpl) GetPR(c *gin.Context) {
	res, err := ctrl.svc.GetPR(c.Param("uuid"))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error(), string(apperr.ErrCodeNotFound), nil)
		return
	}
	response.Success(c, http.StatusOK, "Purchase Request retrieved successfully", res)
}

func (ctrl *purchaseControllerImpl) ListPR(c *gin.Context) {
	res, total, _ := ctrl.svc.ListPR(helpers.GetPaginationParams(c))
	response.SuccessPaginated(c, http.StatusOK, "Purchase Requests retrieved successfully", res, 1, 10, total)
}

func (ctrl *purchaseControllerImpl) ApprovePR(c *gin.Context) {
	res, err := ctrl.svc.ApprovePR(c.Param("uuid"), ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Purchase Request approved successfully", res)
}

// PO
func (ctrl *purchaseControllerImpl) CreatePO(c *gin.Context) {
	var req dto.CreatePORequest
	_ = c.ShouldBindJSON(&req)
	res, err := ctrl.svc.CreatePO(req, ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Purchase Order created successfully", res)
}

func (ctrl *purchaseControllerImpl) GetPO(c *gin.Context) {
	res, err := ctrl.svc.GetPO(c.Param("uuid"))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error(), string(apperr.ErrCodeNotFound), nil)
		return
	}
	response.Success(c, http.StatusOK, "Purchase Order retrieved successfully", res)
}

func (ctrl *purchaseControllerImpl) ListPO(c *gin.Context) {
	res, total, _ := ctrl.svc.ListPO(helpers.GetPaginationParams(c))
	response.SuccessPaginated(c, http.StatusOK, "Purchase Orders retrieved successfully", res, 1, 10, total)
}

// Receipt
func (ctrl *purchaseControllerImpl) CreateReceipt(c *gin.Context) {
	var req dto.CreateGRRequest
	_ = c.ShouldBindJSON(&req)
	res, err := ctrl.svc.CreateReceipt(req, ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Goods Receipt completed successfully", res)
}

func (ctrl *purchaseControllerImpl) GetReceipt(c *gin.Context) {
	res, err := ctrl.svc.GetReceipt(c.Param("uuid"))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error(), string(apperr.ErrCodeNotFound), nil)
		return
	}
	response.Success(c, http.StatusOK, "Goods Receipt retrieved successfully", res)
}

func (ctrl *purchaseControllerImpl) ListReceipts(c *gin.Context) {
	res, total, _ := ctrl.svc.ListReceipts(helpers.GetPaginationParams(c))
	response.SuccessPaginated(c, http.StatusOK, "Goods Receipts retrieved successfully", res, 1, 10, total)
}

// Invoice
func (ctrl *purchaseControllerImpl) CreateInvoice(c *gin.Context) {
	var req dto.CreateInvoiceRequest
	_ = c.ShouldBindJSON(&req)
	res, err := ctrl.svc.CreateInvoice(req, ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Purchase Invoice created and journal posted successfully", res)
}

func (ctrl *purchaseControllerImpl) GetInvoice(c *gin.Context) {
	res, err := ctrl.svc.GetInvoice(c.Param("uuid"))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error(), string(apperr.ErrCodeNotFound), nil)
		return
	}
	response.Success(c, http.StatusOK, "Purchase Invoice retrieved successfully", res)
}

func (ctrl *purchaseControllerImpl) ListInvoices(c *gin.Context) {
	res, total, _ := ctrl.svc.ListInvoices(helpers.GetPaginationParams(c))
	response.SuccessPaginated(c, http.StatusOK, "Purchase Invoices retrieved successfully", res, 1, 10, total)
}
