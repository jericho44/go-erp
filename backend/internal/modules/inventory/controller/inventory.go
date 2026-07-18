package controller

import (
	"net/http"

	"go-boilerplate/internal/constants"
	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/inventory/dto"
	"go-boilerplate/internal/modules/inventory/service"
	"go-boilerplate/internal/response"
	appval "go-boilerplate/internal/validator"

	"github.com/gin-gonic/gin"
)

type InventoryController interface {
	// Product CRUD
	CreateProduct(c *gin.Context)
	GetProduct(c *gin.Context)
	ListProducts(c *gin.Context)
	UpdateProduct(c *gin.Context)
	DeleteProduct(c *gin.Context)

	// Stock & Movement
	GetStock(c *gin.Context)
	ListMovements(c *gin.Context)

	// Adjustments
	CreateAdjustment(c *gin.Context)
	GetAdjustment(c *gin.Context)
	ListAdjustments(c *gin.Context)
	ApproveAdjustment(c *gin.Context)

	// Transfers
	CreateTransfer(c *gin.Context)
	GetTransfer(c *gin.Context)
	ListTransfers(c *gin.Context)
	ApproveTransfer(c *gin.Context)
}

type inventoryControllerImpl struct {
	svc service.InventoryService
}

func NewInventoryController(svc service.InventoryService) InventoryController {
	return &inventoryControllerImpl{svc: svc}
}

func (ctrl *inventoryControllerImpl) GetUserID(c *gin.Context) *uint64 {
	if val, exists := c.Get(string(constants.UserIDKey)); exists {
		if id, ok := val.(uint64); ok {
			return &id
		}
	}
	return nil
}

func (ctrl *inventoryControllerImpl) CreateProduct(c *gin.Context) {
	var req dto.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		formattedErr := appval.FormatValidationError(err)
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), formattedErr)
		return
	}
	res, err := ctrl.svc.CreateProduct(req, ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Product created successfully", res)
}

func (ctrl *inventoryControllerImpl) GetProduct(c *gin.Context) {
	res, err := ctrl.svc.GetProductByUUID(c.Param("uuid"))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error(), string(apperr.ErrCodeNotFound), nil)
		return
	}
	response.Success(c, http.StatusOK, "Product retrieved successfully", res)
}

func (ctrl *inventoryControllerImpl) ListProducts(c *gin.Context) {
	res, total, err := ctrl.svc.ListProducts(helpers.GetPaginationParams(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.SuccessPaginated(c, http.StatusOK, "Products retrieved successfully", res, 1, 10, total)
}

func (ctrl *inventoryControllerImpl) UpdateProduct(c *gin.Context) {
	var req dto.CreateProductRequest
	_ = c.ShouldBindJSON(&req)
	res, err := ctrl.svc.UpdateProduct(c.Param("uuid"), req, ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Product updated successfully", res)
}

func (ctrl *inventoryControllerImpl) DeleteProduct(c *gin.Context) {
	_ = ctrl.svc.DeleteProduct(c.Param("uuid"), ctrl.GetUserID(c))
	response.Success(c, http.StatusOK, "Product deleted successfully", nil)
}

// Stock
func (ctrl *inventoryControllerImpl) GetStock(c *gin.Context) {
	res, err := ctrl.svc.GetStock(c.Query("product_uuid"), c.Query("warehouse_uuid"))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Stock retrieved successfully", res)
}

func (ctrl *inventoryControllerImpl) ListMovements(c *gin.Context) {
	res, err := ctrl.svc.ListMovements(c.Param("uuid"))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Stock movements retrieved successfully", res)
}

// Adjustment
func (ctrl *inventoryControllerImpl) CreateAdjustment(c *gin.Context) {
	var req dto.CreateAdjustmentRequest
	_ = c.ShouldBindJSON(&req)
	res, err := ctrl.svc.CreateAdjustment(req, ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Adjustment draft created successfully", res)
}

func (ctrl *inventoryControllerImpl) GetAdjustment(c *gin.Context) {
	res, err := ctrl.svc.GetAdjustment(c.Param("uuid"))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error(), string(apperr.ErrCodeNotFound), nil)
		return
	}
	response.Success(c, http.StatusOK, "Adjustment retrieved successfully", res)
}

func (ctrl *inventoryControllerImpl) ListAdjustments(c *gin.Context) {
	res, total, err := ctrl.svc.ListAdjustments(helpers.GetPaginationParams(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.SuccessPaginated(c, http.StatusOK, "Adjustments retrieved successfully", res, 1, 10, total)
}

func (ctrl *inventoryControllerImpl) ApproveAdjustment(c *gin.Context) {
	res, err := ctrl.svc.ApproveAdjustment(c.Param("uuid"), ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Adjustment approved and stock updated successfully", res)
}

// Transfer
func (ctrl *inventoryControllerImpl) CreateTransfer(c *gin.Context) {
	var req dto.CreateTransferRequest
	_ = c.ShouldBindJSON(&req)
	res, err := ctrl.svc.CreateTransfer(req, ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Transfer draft created successfully", res)
}

func (ctrl *inventoryControllerImpl) GetTransfer(c *gin.Context) {
	res, err := ctrl.svc.GetTransfer(c.Param("uuid"))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error(), string(apperr.ErrCodeNotFound), nil)
		return
	}
	response.Success(c, http.StatusOK, "Transfer retrieved successfully", res)
}

func (ctrl *inventoryControllerImpl) ListTransfers(c *gin.Context) {
	res, total, err := ctrl.svc.ListTransfers(helpers.GetPaginationParams(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.SuccessPaginated(c, http.StatusOK, "Transfers retrieved successfully", res, 1, 10, total)
}

func (ctrl *inventoryControllerImpl) ApproveTransfer(c *gin.Context) {
	status := c.Query("status") // shipped or received
	res, err := ctrl.svc.ApproveTransfer(c.Param("uuid"), status, ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Transfer status updated successfully", res)
}
