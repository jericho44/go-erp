package controller

import (
	"net/http"

	"go-boilerplate/internal/constants"
	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/manufacturing/dto"
	"go-boilerplate/internal/modules/manufacturing/service"
	"go-boilerplate/internal/response"

	"github.com/gin-gonic/gin"
)

type ManufacturingController interface {
	// BOM
	CreateBOM(c *gin.Context)
	GetBOM(c *gin.Context)
	ListBOMs(c *gin.Context)
	DeleteBOM(c *gin.Context)
	// Production Orders
	CreateProductionOrder(c *gin.Context)
	GetProductionOrder(c *gin.Context)
	ListProductionOrders(c *gin.Context)
	ExecuteProduction(c *gin.Context)
}

type manufacturingControllerImpl struct {
	svc service.ManufacturingService
}

func NewManufacturingController(svc service.ManufacturingService) ManufacturingController {
	return &manufacturingControllerImpl{svc: svc}
}

func (ctrl *manufacturingControllerImpl) getUserID(c *gin.Context) *uint64 {
	if val, exists := c.Get(string(constants.UserIDKey)); exists {
		if id, ok := val.(uint64); ok {
			return &id
		}
	}
	return nil
}

// BOM
func (ctrl *manufacturingControllerImpl) CreateBOM(c *gin.Context) {
	var req dto.CreateBOMRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), err.Error())
		return
	}
	res, err := ctrl.svc.CreateBOM(req, ctrl.getUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "BOM created successfully", res)
}

func (ctrl *manufacturingControllerImpl) GetBOM(c *gin.Context) {
	res, err := ctrl.svc.GetBOM(c.Param("uuid"))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error(), string(apperr.ErrCodeNotFound), nil)
		return
	}
	response.Success(c, http.StatusOK, "BOM retrieved successfully", res)
}

func (ctrl *manufacturingControllerImpl) ListBOMs(c *gin.Context) {
	params := helpers.GetPaginationParams(c)
	res, total, err := ctrl.svc.ListBOMs(params)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.SuccessPaginated(c, http.StatusOK, "BOMs retrieved successfully", res, params.Page, params.Limit, total)
}

func (ctrl *manufacturingControllerImpl) DeleteBOM(c *gin.Context) {
	if err := ctrl.svc.DeleteBOM(c.Param("uuid"), ctrl.getUserID(c)); err != nil {
		response.Error(c, http.StatusNotFound, err.Error(), string(apperr.ErrCodeNotFound), nil)
		return
	}
	response.Success(c, http.StatusOK, "BOM deleted successfully", nil)
}

// Production Orders
func (ctrl *manufacturingControllerImpl) CreateProductionOrder(c *gin.Context) {
	var req dto.CreateProductionOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), err.Error())
		return
	}
	res, err := ctrl.svc.CreateProductionOrder(req, ctrl.getUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Production order created successfully", res)
}

func (ctrl *manufacturingControllerImpl) GetProductionOrder(c *gin.Context) {
	res, err := ctrl.svc.GetProductionOrder(c.Param("uuid"))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error(), string(apperr.ErrCodeNotFound), nil)
		return
	}
	response.Success(c, http.StatusOK, "Production order retrieved successfully", res)
}

func (ctrl *manufacturingControllerImpl) ListProductionOrders(c *gin.Context) {
	params := helpers.GetPaginationParams(c)
	res, total, err := ctrl.svc.ListProductionOrders(params)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.SuccessPaginated(c, http.StatusOK, "Production orders retrieved successfully", res, params.Page, params.Limit, total)
}

func (ctrl *manufacturingControllerImpl) ExecuteProduction(c *gin.Context) {
	var req dto.ExecuteProductionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), err.Error())
		return
	}
	res, err := ctrl.svc.ExecuteProduction(c.Param("uuid"), req, ctrl.getUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Production executed successfully", res)
}
