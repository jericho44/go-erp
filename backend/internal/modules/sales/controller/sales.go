package controller

import (
	"net/http"

	"go-boilerplate/internal/constants"
	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/sales/dto"
	"go-boilerplate/internal/modules/sales/service"
	"go-boilerplate/internal/response"

	"github.com/gin-gonic/gin"
)

type SalesController interface {
	// SQ
	CreateSQ(c *gin.Context)
	GetSQ(c *gin.Context)
	ListSQ(c *gin.Context)
	AcceptSQ(c *gin.Context)

	// SO
	CreateSO(c *gin.Context)
	GetSO(c *gin.Context)
	ListSO(c *gin.Context)

	// Delivery Order
	CreateDelivery(c *gin.Context)
	GetDelivery(c *gin.Context)
	ListDeliveries(c *gin.Context)

	// Invoices
	CreateInvoice(c *gin.Context)
	GetInvoice(c *gin.Context)
	ListInvoices(c *gin.Context)
}

type salesControllerImpl struct {
	svc service.SalesService
}

func NewSalesController(svc service.SalesService) SalesController {
	return &salesControllerImpl{svc: svc}
}

func (ctrl *salesControllerImpl) GetUserID(c *gin.Context) *uint64 {
	if val, exists := c.Get(string(constants.UserIDKey)); exists {
		if id, ok := val.(uint64); ok {
			return &id
		}
	}
	return nil
}

// SQ
func (ctrl *salesControllerImpl) CreateSQ(c *gin.Context) {
	var req dto.CreateSQRequest
	_ = c.ShouldBindJSON(&req)
	res, err := ctrl.svc.CreateSQ(req, ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Sales Quotation created successfully", res)
}

func (ctrl *salesControllerImpl) GetSQ(c *gin.Context) {
	res, err := ctrl.svc.GetSQ(c.Param("uuid"))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error(), string(apperr.ErrCodeNotFound), nil)
		return
	}
	response.Success(c, http.StatusOK, "Sales Quotation retrieved successfully", res)
}

func (ctrl *salesControllerImpl) ListSQ(c *gin.Context) {
	res, total, _ := ctrl.svc.ListSQ(helpers.GetPaginationParams(c))
	response.SuccessPaginated(c, http.StatusOK, "Sales Quotations retrieved successfully", res, 1, 10, total)
}

func (ctrl *salesControllerImpl) AcceptSQ(c *gin.Context) {
	res, err := ctrl.svc.AcceptSQ(c.Param("uuid"), ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Sales Quotation accepted successfully", res)
}

// SO
func (ctrl *salesControllerImpl) CreateSO(c *gin.Context) {
	var req dto.CreateSORequest
	_ = c.ShouldBindJSON(&req)
	res, err := ctrl.svc.CreateSO(req, ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Sales Order created successfully", res)
}

func (ctrl *salesControllerImpl) GetSO(c *gin.Context) {
	res, err := ctrl.svc.GetSO(c.Param("uuid"))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error(), string(apperr.ErrCodeNotFound), nil)
		return
	}
	response.Success(c, http.StatusOK, "Sales Order retrieved successfully", res)
}

func (ctrl *salesControllerImpl) ListSO(c *gin.Context) {
	res, total, _ := ctrl.svc.ListSO(helpers.GetPaginationParams(c))
	response.SuccessPaginated(c, http.StatusOK, "Sales Orders retrieved successfully", res, 1, 10, total)
}

// Delivery
func (ctrl *salesControllerImpl) CreateDelivery(c *gin.Context) {
	var req dto.CreateDORequest
	_ = c.ShouldBindJSON(&req)
	res, err := ctrl.svc.CreateDelivery(req, ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Delivery Order created successfully", res)
}

func (ctrl *salesControllerImpl) GetDelivery(c *gin.Context) {
	res, err := ctrl.svc.GetDelivery(c.Param("uuid"))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error(), string(apperr.ErrCodeNotFound), nil)
		return
	}
	response.Success(c, http.StatusOK, "Delivery Order retrieved successfully", res)
}

func (ctrl *salesControllerImpl) ListDeliveries(c *gin.Context) {
	res, total, _ := ctrl.svc.ListDeliveries(helpers.GetPaginationParams(c))
	response.SuccessPaginated(c, http.StatusOK, "Delivery Orders retrieved successfully", res, 1, 10, total)
}

// Invoice
func (ctrl *salesControllerImpl) CreateInvoice(c *gin.Context) {
	var req dto.CreateSalesInvoiceRequest
	_ = c.ShouldBindJSON(&req)
	res, err := ctrl.svc.CreateInvoice(req, ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Sales Invoice created and journal posted successfully", res)
}

func (ctrl *salesControllerImpl) GetInvoice(c *gin.Context) {
	res, err := ctrl.svc.GetInvoice(c.Param("uuid"))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error(), string(apperr.ErrCodeNotFound), nil)
		return
	}
	response.Success(c, http.StatusOK, "Sales Invoice retrieved successfully", res)
}

func (ctrl *salesControllerImpl) ListInvoices(c *gin.Context) {
	res, total, _ := ctrl.svc.ListInvoices(helpers.GetPaginationParams(c))
	response.SuccessPaginated(c, http.StatusOK, "Sales Invoices retrieved successfully", res, 1, 10, total)
}
