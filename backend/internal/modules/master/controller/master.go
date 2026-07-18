package controller

import (
	"net/http"

	"go-boilerplate/internal/constants"
	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/master/dto"
	"go-boilerplate/internal/modules/master/service"
	"go-boilerplate/internal/response"
	appval "go-boilerplate/internal/validator"

	"github.com/gin-gonic/gin"
)

type MasterController interface {
	// Customers
	CreateCustomer(c *gin.Context)
	GetCustomer(c *gin.Context)
	ListCustomers(c *gin.Context)
	UpdateCustomer(c *gin.Context)
	DeleteCustomer(c *gin.Context)

	// Suppliers
	CreateSupplier(c *gin.Context)
	GetSupplier(c *gin.Context)
	ListSuppliers(c *gin.Context)
	UpdateSupplier(c *gin.Context)
	DeleteSupplier(c *gin.Context)

	// Categories
	CreateCategory(c *gin.Context)
	GetCategory(c *gin.Context)
	ListCategories(c *gin.Context)
	UpdateCategory(c *gin.Context)
	DeleteCategory(c *gin.Context)

	// Brands
	CreateBrand(c *gin.Context)
	GetBrand(c *gin.Context)
	ListBrands(c *gin.Context)
	UpdateBrand(c *gin.Context)
	DeleteBrand(c *gin.Context)

	// Units
	CreateUnit(c *gin.Context)
	GetUnit(c *gin.Context)
	ListUnits(c *gin.Context)
	UpdateUnit(c *gin.Context)
	DeleteUnit(c *gin.Context)

	// Warehouses
	CreateWarehouse(c *gin.Context)
	GetWarehouse(c *gin.Context)
	ListWarehouses(c *gin.Context)
	UpdateWarehouse(c *gin.Context)
	DeleteWarehouse(c *gin.Context)

	// Taxes
	CreateTax(c *gin.Context)
	GetTax(c *gin.Context)
	ListTaxes(c *gin.Context)
	UpdateTax(c *gin.Context)
	DeleteTax(c *gin.Context)

	// Currencies
	CreateCurrency(c *gin.Context)
	GetCurrency(c *gin.Context)
	ListCurrencies(c *gin.Context)
	UpdateCurrency(c *gin.Context)
	DeleteCurrency(c *gin.Context)
}

type masterControllerImpl struct {
	svc service.MasterService
}

func NewMasterController(svc service.MasterService) MasterController {
	return &masterControllerImpl{svc: svc}
}

func (ctrl *masterControllerImpl) GetUserID(c *gin.Context) *uint64 {
	if val, exists := c.Get(string(constants.UserIDKey)); exists {
		if id, ok := val.(uint64); ok {
			return &id
		}
	}
	return nil
}

// Customer handlers
func (ctrl *masterControllerImpl) CreateCustomer(c *gin.Context) {
	var req dto.CreateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		formattedErr := appval.FormatValidationError(err)
		response.Error(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), formattedErr)
		return
	}
	res, err := ctrl.svc.CreateCustomer(req, ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Customer created successfully", res)
}
func (ctrl *masterControllerImpl) GetCustomer(c *gin.Context) {
	res, err := ctrl.svc.GetCustomerByUUID(c.Param("uuid"))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error(), string(apperr.ErrCodeNotFound), nil)
		return
	}
	response.Success(c, http.StatusOK, "Customer retrieved successfully", res)
}
func (ctrl *masterControllerImpl) ListCustomers(c *gin.Context) {
	params := helpers.GetPaginationParams(c)
	res, total, err := ctrl.svc.ListCustomers(params)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.SuccessPaginated(c, http.StatusOK, "Customers retrieved successfully", res, params.Page, params.Limit, total)
}
func (ctrl *masterControllerImpl) UpdateCustomer(c *gin.Context) {
	var req dto.CreateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, err.Error(), string(apperr.ErrCodeValidation), nil)
		return
	}
	res, err := ctrl.svc.UpdateCustomer(c.Param("uuid"), req, ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Customer updated successfully", res)
}
func (ctrl *masterControllerImpl) DeleteCustomer(c *gin.Context) {
	if err := ctrl.svc.DeleteCustomer(c.Param("uuid"), ctrl.GetUserID(c)); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Customer deleted successfully", nil)
}

// Supplier handlers
func (ctrl *masterControllerImpl) CreateSupplier(c *gin.Context) {
	var req dto.CreateSupplierRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, err.Error(), string(apperr.ErrCodeValidation), nil)
		return
	}
	res, err := ctrl.svc.CreateSupplier(req, ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Supplier created successfully", res)
}
func (ctrl *masterControllerImpl) GetSupplier(c *gin.Context) {
	res, err := ctrl.svc.GetSupplierByUUID(c.Param("uuid"))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error(), string(apperr.ErrCodeNotFound), nil)
		return
	}
	response.Success(c, http.StatusOK, "Supplier retrieved successfully", res)
}
func (ctrl *masterControllerImpl) ListSuppliers(c *gin.Context) {
	params := helpers.GetPaginationParams(c)
	res, total, err := ctrl.svc.ListSuppliers(params)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.SuccessPaginated(c, http.StatusOK, "Suppliers retrieved successfully", res, params.Page, params.Limit, total)
}
func (ctrl *masterControllerImpl) UpdateSupplier(c *gin.Context) {
	var req dto.CreateSupplierRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, err.Error(), string(apperr.ErrCodeValidation), nil)
		return
	}
	res, err := ctrl.svc.UpdateSupplier(c.Param("uuid"), req, ctrl.GetUserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Supplier updated successfully", res)
}
func (ctrl *masterControllerImpl) DeleteSupplier(c *gin.Context) {
	if err := ctrl.svc.DeleteSupplier(c.Param("uuid"), ctrl.GetUserID(c)); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Supplier deleted successfully", nil)
}

// Category handlers
func (ctrl *masterControllerImpl) CreateCategory(c *gin.Context) {
	var req dto.CreateCategoryRequest
	_ = c.ShouldBindJSON(&req)
	res, _ := ctrl.svc.CreateCategory(req, ctrl.GetUserID(c))
	response.Success(c, http.StatusCreated, "Category created successfully", res)
}
func (ctrl *masterControllerImpl) GetCategory(c *gin.Context) {
	res, _ := ctrl.svc.GetCategoryByUUID(c.Param("uuid"))
	response.Success(c, http.StatusOK, "Category retrieved successfully", res)
}
func (ctrl *masterControllerImpl) ListCategories(c *gin.Context) {
	res, total, _ := ctrl.svc.ListCategories(helpers.GetPaginationParams(c))
	response.SuccessPaginated(c, http.StatusOK, "Categories retrieved successfully", res, 1, 10, total)
}
func (ctrl *masterControllerImpl) UpdateCategory(c *gin.Context) {
	var req dto.CreateCategoryRequest
	_ = c.ShouldBindJSON(&req)
	res, _ := ctrl.svc.UpdateCategory(c.Param("uuid"), req, ctrl.GetUserID(c))
	response.Success(c, http.StatusOK, "Category updated successfully", res)
}
func (ctrl *masterControllerImpl) DeleteCategory(c *gin.Context) {
	_ = ctrl.svc.DeleteCategory(c.Param("uuid"), ctrl.GetUserID(c))
	response.Success(c, http.StatusOK, "Category deleted successfully", nil)
}

// Brand handlers
func (ctrl *masterControllerImpl) CreateBrand(c *gin.Context) {
	var req dto.CreateBrandRequest
	_ = c.ShouldBindJSON(&req)
	res, _ := ctrl.svc.CreateBrand(req, ctrl.GetUserID(c))
	response.Success(c, http.StatusCreated, "Brand created successfully", res)
}
func (ctrl *masterControllerImpl) GetBrand(c *gin.Context) {
	res, _ := ctrl.svc.GetBrandByUUID(c.Param("uuid"))
	response.Success(c, http.StatusOK, "Brand retrieved successfully", res)
}
func (ctrl *masterControllerImpl) ListBrands(c *gin.Context) {
	res, total, _ := ctrl.svc.ListBrands(helpers.GetPaginationParams(c))
	response.SuccessPaginated(c, http.StatusOK, "Brands retrieved successfully", res, 1, 10, total)
}
func (ctrl *masterControllerImpl) UpdateBrand(c *gin.Context) {
	var req dto.CreateBrandRequest
	_ = c.ShouldBindJSON(&req)
	res, _ := ctrl.svc.UpdateBrand(c.Param("uuid"), req, ctrl.GetUserID(c))
	response.Success(c, http.StatusOK, "Brand updated successfully", res)
}
func (ctrl *masterControllerImpl) DeleteBrand(c *gin.Context) {
	_ = ctrl.svc.DeleteBrand(c.Param("uuid"), ctrl.GetUserID(c))
	response.Success(c, http.StatusOK, "Brand deleted successfully", nil)
}

// Unit handlers
func (ctrl *masterControllerImpl) CreateUnit(c *gin.Context) {
	var req dto.CreateUnitRequest
	_ = c.ShouldBindJSON(&req)
	res, _ := ctrl.svc.CreateUnit(req, ctrl.GetUserID(c))
	response.Success(c, http.StatusCreated, "Unit created successfully", res)
}
func (ctrl *masterControllerImpl) GetUnit(c *gin.Context) {
	res, _ := ctrl.svc.GetUnitByUUID(c.Param("uuid"))
	response.Success(c, http.StatusOK, "Unit retrieved successfully", res)
}
func (ctrl *masterControllerImpl) ListUnits(c *gin.Context) {
	res, total, _ := ctrl.svc.ListUnits(helpers.GetPaginationParams(c))
	response.SuccessPaginated(c, http.StatusOK, "Units retrieved successfully", res, 1, 10, total)
}
func (ctrl *masterControllerImpl) UpdateUnit(c *gin.Context) {
	var req dto.CreateUnitRequest
	_ = c.ShouldBindJSON(&req)
	res, _ := ctrl.svc.UpdateUnit(c.Param("uuid"), req, ctrl.GetUserID(c))
	response.Success(c, http.StatusOK, "Unit updated successfully", res)
}
func (ctrl *masterControllerImpl) DeleteUnit(c *gin.Context) {
	_ = ctrl.svc.DeleteUnit(c.Param("uuid"), ctrl.GetUserID(c))
	response.Success(c, http.StatusOK, "Unit deleted successfully", nil)
}

// Warehouse handlers
func (ctrl *masterControllerImpl) CreateWarehouse(c *gin.Context) {
	var req dto.CreateWarehouseRequest
	_ = c.ShouldBindJSON(&req)
	res, _ := ctrl.svc.CreateWarehouse(req, ctrl.GetUserID(c))
	response.Success(c, http.StatusCreated, "Warehouse created successfully", res)
}
func (ctrl *masterControllerImpl) GetWarehouse(c *gin.Context) {
	res, _ := ctrl.svc.GetWarehouseByUUID(c.Param("uuid"))
	response.Success(c, http.StatusOK, "Warehouse retrieved successfully", res)
}
func (ctrl *masterControllerImpl) ListWarehouses(c *gin.Context) {
	res, total, _ := ctrl.svc.ListWarehouses(helpers.GetPaginationParams(c))
	response.SuccessPaginated(c, http.StatusOK, "Warehouses retrieved successfully", res, 1, 10, total)
}
func (ctrl *masterControllerImpl) UpdateWarehouse(c *gin.Context) {
	var req dto.CreateWarehouseRequest
	_ = c.ShouldBindJSON(&req)
	res, _ := ctrl.svc.UpdateWarehouse(c.Param("uuid"), req, ctrl.GetUserID(c))
	response.Success(c, http.StatusOK, "Warehouse updated successfully", res)
}
func (ctrl *masterControllerImpl) DeleteWarehouse(c *gin.Context) {
	_ = ctrl.svc.DeleteWarehouse(c.Param("uuid"), ctrl.GetUserID(c))
	response.Success(c, http.StatusOK, "Warehouse deleted successfully", nil)
}

// Tax handlers
func (ctrl *masterControllerImpl) CreateTax(c *gin.Context) {
	var req dto.CreateTaxRequest
	_ = c.ShouldBindJSON(&req)
	res, _ := ctrl.svc.CreateTax(req, ctrl.GetUserID(c))
	response.Success(c, http.StatusCreated, "Tax created successfully", res)
}
func (ctrl *masterControllerImpl) GetTax(c *gin.Context) {
	res, _ := ctrl.svc.GetTaxByUUID(c.Param("uuid"))
	response.Success(c, http.StatusOK, "Tax retrieved successfully", res)
}
func (ctrl *masterControllerImpl) ListTaxes(c *gin.Context) {
	res, total, _ := ctrl.svc.ListTaxes(helpers.GetPaginationParams(c))
	response.SuccessPaginated(c, http.StatusOK, "Taxes retrieved successfully", res, 1, 10, total)
}
func (ctrl *masterControllerImpl) UpdateTax(c *gin.Context) {
	var req dto.CreateTaxRequest
	_ = c.ShouldBindJSON(&req)
	res, _ := ctrl.svc.UpdateTax(c.Param("uuid"), req, ctrl.GetUserID(c))
	response.Success(c, http.StatusOK, "Tax updated successfully", res)
}
func (ctrl *masterControllerImpl) DeleteTax(c *gin.Context) {
	_ = ctrl.svc.DeleteTax(c.Param("uuid"), ctrl.GetUserID(c))
	response.Success(c, http.StatusOK, "Tax deleted successfully", nil)
}

// Currency handlers
func (ctrl *masterControllerImpl) CreateCurrency(c *gin.Context) {
	var req dto.CreateCurrencyRequest
	_ = c.ShouldBindJSON(&req)
	res, _ := ctrl.svc.CreateCurrency(req, ctrl.GetUserID(c))
	response.Success(c, http.StatusCreated, "Currency created successfully", res)
}
func (ctrl *masterControllerImpl) GetCurrency(c *gin.Context) {
	res, _ := ctrl.svc.GetCurrencyByUUID(c.Param("uuid"))
	response.Success(c, http.StatusOK, "Currency retrieved successfully", res)
}
func (ctrl *masterControllerImpl) ListCurrencies(c *gin.Context) {
	res, total, _ := ctrl.svc.ListCurrencies(helpers.GetPaginationParams(c))
	response.SuccessPaginated(c, http.StatusOK, "Currencies retrieved successfully", res, 1, 10, total)
}
func (ctrl *masterControllerImpl) UpdateCurrency(c *gin.Context) {
	var req dto.CreateCurrencyRequest
	_ = c.ShouldBindJSON(&req)
	res, _ := ctrl.svc.UpdateCurrency(c.Param("uuid"), req, ctrl.GetUserID(c))
	response.Success(c, http.StatusOK, "Currency updated successfully", res)
}
func (ctrl *masterControllerImpl) DeleteCurrency(c *gin.Context) {
	_ = ctrl.svc.DeleteCurrency(c.Param("uuid"), ctrl.GetUserID(c))
	response.Success(c, http.StatusOK, "Currency deleted successfully", nil)
}
