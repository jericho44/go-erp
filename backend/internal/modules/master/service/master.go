package service

import (
	"errors"

	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	companyRepository "go-boilerplate/internal/modules/company/repository"
	"go-boilerplate/internal/modules/master/dto"
	"go-boilerplate/internal/modules/master/entity"
	"go-boilerplate/internal/modules/master/repository"

	"gorm.io/gorm"
)

type MasterService interface {
	// Customer
	CreateCustomer(req dto.CreateCustomerRequest, createdByID *uint64) (*dto.CustomerResponse, error)
	GetCustomerByUUID(uuid string) (*dto.CustomerResponse, error)
	ListCustomers(params helpers.PaginationParams) ([]dto.CustomerResponse, int64, error)
	UpdateCustomer(uuid string, req dto.CreateCustomerRequest, updatedByID *uint64) (*dto.CustomerResponse, error)
	DeleteCustomer(uuid string, deletedByID *uint64) error

	// Supplier
	CreateSupplier(req dto.CreateSupplierRequest, createdByID *uint64) (*dto.SupplierResponse, error)
	GetSupplierByUUID(uuid string) (*dto.SupplierResponse, error)
	ListSuppliers(params helpers.PaginationParams) ([]dto.SupplierResponse, int64, error)
	UpdateSupplier(uuid string, req dto.CreateSupplierRequest, updatedByID *uint64) (*dto.SupplierResponse, error)
	DeleteSupplier(uuid string, deletedByID *uint64) error

	// Category
	CreateCategory(req dto.CreateCategoryRequest, createdByID *uint64) (*dto.CategoryResponse, error)
	GetCategoryByUUID(uuid string) (*dto.CategoryResponse, error)
	ListCategories(params helpers.PaginationParams) ([]dto.CategoryResponse, int64, error)
	UpdateCategory(uuid string, req dto.CreateCategoryRequest, updatedByID *uint64) (*dto.CategoryResponse, error)
	DeleteCategory(uuid string, deletedByID *uint64) error

	// Brand
	CreateBrand(req dto.CreateBrandRequest, createdByID *uint64) (*dto.BrandResponse, error)
	GetBrandByUUID(uuid string) (*dto.BrandResponse, error)
	ListBrands(params helpers.PaginationParams) ([]dto.BrandResponse, int64, error)
	UpdateBrand(uuid string, req dto.CreateBrandRequest, updatedByID *uint64) (*dto.BrandResponse, error)
	DeleteBrand(uuid string, deletedByID *uint64) error

	// Unit
	CreateUnit(req dto.CreateUnitRequest, createdByID *uint64) (*dto.UnitResponse, error)
	GetUnitByUUID(uuid string) (*dto.UnitResponse, error)
	ListUnits(params helpers.PaginationParams) ([]dto.UnitResponse, int64, error)
	UpdateUnit(uuid string, req dto.CreateUnitRequest, updatedByID *uint64) (*dto.UnitResponse, error)
	DeleteUnit(uuid string, deletedByID *uint64) error

	// Warehouse
	CreateWarehouse(req dto.CreateWarehouseRequest, createdByID *uint64) (*dto.WarehouseResponse, error)
	GetWarehouseByUUID(uuid string) (*dto.WarehouseResponse, error)
	ListWarehouses(params helpers.PaginationParams) ([]dto.WarehouseResponse, int64, error)
	UpdateWarehouse(uuid string, req dto.CreateWarehouseRequest, updatedByID *uint64) (*dto.WarehouseResponse, error)
	DeleteWarehouse(uuid string, deletedByID *uint64) error

	// Tax
	CreateTax(req dto.CreateTaxRequest, createdByID *uint64) (*dto.TaxResponse, error)
	GetTaxByUUID(uuid string) (*dto.TaxResponse, error)
	ListTaxes(params helpers.PaginationParams) ([]dto.TaxResponse, int64, error)
	UpdateTax(uuid string, req dto.CreateTaxRequest, updatedByID *uint64) (*dto.TaxResponse, error)
	DeleteTax(uuid string, deletedByID *uint64) error

	// Currency
	CreateCurrency(req dto.CreateCurrencyRequest, createdByID *uint64) (*dto.CurrencyResponse, error)
	GetCurrencyByUUID(uuid string) (*dto.CurrencyResponse, error)
	ListCurrencies(params helpers.PaginationParams) ([]dto.CurrencyResponse, int64, error)
	UpdateCurrency(uuid string, req dto.CreateCurrencyRequest, updatedByID *uint64) (*dto.CurrencyResponse, error)
	DeleteCurrency(uuid string, deletedByID *uint64) error
}

type masterServiceImpl struct {
	repo       repository.MasterRepository
	companyRepo companyRepository.CompanyRepository
}

func NewMasterService(repo repository.MasterRepository, companyRepo companyRepository.CompanyRepository) MasterService {
	return &masterServiceImpl{
		repo:       repo,
		companyRepo: companyRepo,
	}
}

// Customers
func (s *masterServiceImpl) CreateCustomer(req dto.CreateCustomerRequest, createdByID *uint64) (*dto.CustomerResponse, error) {
	st := req.Status
	if st == "" {
		st = "active"
	}
	c := &entity.Customer{
		Name:      req.Name,
		Code:      req.Code,
		Email:     req.Email,
		Phone:     req.Phone,
		Address:   req.Address,
		TaxNumber: req.TaxNumber,
		Status:    st,
	}
	c.UUID = helpers.GenerateUUID()
	c.CreatedBy = createdByID
	if err := s.repo.CreateCustomer(c); err != nil {
		return nil, apperr.NewDatabaseError("Failed to create customer", err)
	}
	return &dto.CustomerResponse{
		UUID:      c.UUID,
		Name:      c.Name,
		Code:      c.Code,
		Email:     c.Email,
		Phone:     c.Phone,
		Address:   c.Address,
		TaxNumber: c.TaxNumber,
		Status:    c.Status,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}, nil
}

func (s *masterServiceImpl) GetCustomerByUUID(uuid string) (*dto.CustomerResponse, error) {
	c, err := s.repo.GetCustomerByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NewNotFoundError("Customer not found")
		}
		return nil, apperr.NewDatabaseError("Database failure", err)
	}
	return &dto.CustomerResponse{
		UUID:      c.UUID,
		Name:      c.Name,
		Code:      c.Code,
		Email:     c.Email,
		Phone:     c.Phone,
		Address:   c.Address,
		TaxNumber: c.TaxNumber,
		Status:    c.Status,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}, nil
}

func (s *masterServiceImpl) ListCustomers(params helpers.PaginationParams) ([]dto.CustomerResponse, int64, error) {
	records, total, err := s.repo.ListCustomers(params)
	if err != nil {
		return nil, 0, apperr.NewDatabaseError("Database failure", err)
	}
	res := make([]dto.CustomerResponse, len(records))
	for i, r := range records {
		res[i] = dto.CustomerResponse{
			UUID:      r.UUID,
			Name:      r.Name,
			Code:      r.Code,
			Email:     r.Email,
			Phone:     r.Phone,
			Address:   r.Address,
			TaxNumber: r.TaxNumber,
			Status:    r.Status,
			CreatedAt: r.CreatedAt,
			UpdatedAt: r.UpdatedAt,
		}
	}
	return res, total, nil
}

func (s *masterServiceImpl) UpdateCustomer(uuid string, req dto.CreateCustomerRequest, updatedByID *uint64) (*dto.CustomerResponse, error) {
	c, err := s.repo.GetCustomerByUUID(uuid)
	if err != nil {
		return nil, apperr.NewNotFoundError("Customer not found")
	}
	c.Name = req.Name
	c.Code = req.Code
	c.Email = req.Email
	c.Phone = req.Phone
	c.Address = req.Address
	c.TaxNumber = req.TaxNumber
	c.Status = req.Status
	c.UpdatedBy = updatedByID
	if err := s.repo.UpdateCustomer(c); err != nil {
		return nil, apperr.NewDatabaseError("Failed to update customer", err)
	}
	return &dto.CustomerResponse{
		UUID:      c.UUID,
		Name:      c.Name,
		Code:      c.Code,
		Email:     c.Email,
		Phone:     c.Phone,
		Address:   c.Address,
		TaxNumber: c.TaxNumber,
		Status:    c.Status,
	}, nil
}

func (s *masterServiceImpl) DeleteCustomer(uuid string, deletedByID *uint64) error {
	c, err := s.repo.GetCustomerByUUID(uuid)
	if err != nil {
		return apperr.NewNotFoundError("Customer not found")
	}
	c.DeletedBy = deletedByID
	s.repo.UpdateCustomer(c)
	return s.repo.DeleteCustomer(c)
}

// Supplier
func (s *masterServiceImpl) CreateSupplier(req dto.CreateSupplierRequest, createdByID *uint64) (*dto.SupplierResponse, error) {
	st := req.Status
	if st == "" {
		st = "active"
	}
	c := &entity.Supplier{
		Name:      req.Name,
		Code:      req.Code,
		Email:     req.Email,
		Phone:     req.Phone,
		Address:   req.Address,
		TaxNumber: req.TaxNumber,
		Status:    st,
	}
	c.UUID = helpers.GenerateUUID()
	c.CreatedBy = createdByID
	if err := s.repo.CreateSupplier(c); err != nil {
		return nil, apperr.NewDatabaseError("Failed to create supplier", err)
	}
	return &dto.SupplierResponse{
		UUID:      c.UUID,
		Name:      c.Name,
		Code:      c.Code,
		Email:     c.Email,
		Phone:     c.Phone,
		Address:   c.Address,
		TaxNumber: c.TaxNumber,
		Status:    c.Status,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}, nil
}

func (s *masterServiceImpl) GetSupplierByUUID(uuid string) (*dto.SupplierResponse, error) {
	c, err := s.repo.GetSupplierByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NewNotFoundError("Supplier not found")
		}
		return nil, apperr.NewDatabaseError("Database failure", err)
	}
	return &dto.SupplierResponse{
		UUID:      c.UUID,
		Name:      c.Name,
		Code:      c.Code,
		Email:     c.Email,
		Phone:     c.Phone,
		Address:   c.Address,
		TaxNumber: c.TaxNumber,
		Status:    c.Status,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}, nil
}

func (s *masterServiceImpl) ListSuppliers(params helpers.PaginationParams) ([]dto.SupplierResponse, int64, error) {
	records, total, err := s.repo.ListSuppliers(params)
	if err != nil {
		return nil, 0, apperr.NewDatabaseError("Database failure", err)
	}
	res := make([]dto.SupplierResponse, len(records))
	for i, r := range records {
		res[i] = dto.SupplierResponse{
			UUID:      r.UUID,
			Name:      r.Name,
			Code:      r.Code,
			Email:     r.Email,
			Phone:     r.Phone,
			Address:   r.Address,
			TaxNumber: r.TaxNumber,
			Status:    r.Status,
			CreatedAt: r.CreatedAt,
			UpdatedAt: r.UpdatedAt,
		}
	}
	return res, total, nil
}

func (s *masterServiceImpl) UpdateSupplier(uuid string, req dto.CreateSupplierRequest, updatedByID *uint64) (*dto.SupplierResponse, error) {
	c, err := s.repo.GetSupplierByUUID(uuid)
	if err != nil {
		return nil, apperr.NewNotFoundError("Supplier not found")
	}
	c.Name = req.Name
	c.Code = req.Code
	c.Email = req.Email
	c.Phone = req.Phone
	c.Address = req.Address
	c.TaxNumber = req.TaxNumber
	c.Status = req.Status
	c.UpdatedBy = updatedByID
	if err := s.repo.UpdateSupplier(c); err != nil {
		return nil, apperr.NewDatabaseError("Failed to update supplier", err)
	}
	return &dto.SupplierResponse{
		UUID:      c.UUID,
		Name:      c.Name,
		Code:      c.Code,
		Email:     c.Email,
		Phone:     c.Phone,
		Address:   c.Address,
		TaxNumber: c.TaxNumber,
		Status:    c.Status,
	}, nil
}

func (s *masterServiceImpl) DeleteSupplier(uuid string, deletedByID *uint64) error {
	c, err := s.repo.GetSupplierByUUID(uuid)
	if err != nil {
		return apperr.NewNotFoundError("Supplier not found")
	}
	c.DeletedBy = deletedByID
	s.repo.UpdateSupplier(c)
	return s.repo.DeleteSupplier(c)
}

// Category
func (s *masterServiceImpl) CreateCategory(req dto.CreateCategoryRequest, createdByID *uint64) (*dto.CategoryResponse, error) {
	st := req.Status
	if st == "" {
		st = "active"
	}
	c := &entity.Category{
		Name:        req.Name,
		Code:        req.Code,
		Description: req.Description,
		Status:      st,
	}
	c.UUID = helpers.GenerateUUID()
	c.CreatedBy = createdByID
	if err := s.repo.CreateCategory(c); err != nil {
		return nil, apperr.NewDatabaseError("Failed to create category", err)
	}
	return &dto.CategoryResponse{
		UUID:        c.UUID,
		Name:        c.Name,
		Code:        c.Code,
		Description: c.Description,
		Status:      c.Status,
		CreatedAt:   c.CreatedAt,
	}, nil
}

func (s *masterServiceImpl) GetCategoryByUUID(uuid string) (*dto.CategoryResponse, error) {
	c, err := s.repo.GetCategoryByUUID(uuid)
	if err != nil {
		return nil, apperr.NewNotFoundError("Category not found")
	}
	return &dto.CategoryResponse{
		UUID:        c.UUID,
		Name:        c.Name,
		Code:        c.Code,
		Description: c.Description,
		Status:      c.Status,
	}, nil
}

func (s *masterServiceImpl) ListCategories(params helpers.PaginationParams) ([]dto.CategoryResponse, int64, error) {
	records, total, err := s.repo.ListCategories(params)
	if err != nil {
		return nil, 0, err
	}
	res := make([]dto.CategoryResponse, len(records))
	for i, r := range records {
		res[i] = dto.CategoryResponse{
			UUID:        r.UUID,
			Name:        r.Name,
			Code:        r.Code,
			Description: r.Description,
			Status:      r.Status,
			CreatedAt:   r.CreatedAt,
		}
	}
	return res, total, nil
}

func (s *masterServiceImpl) UpdateCategory(uuid string, req dto.CreateCategoryRequest, updatedByID *uint64) (*dto.CategoryResponse, error) {
	c, err := s.repo.GetCategoryByUUID(uuid)
	if err != nil {
		return nil, err
	}
	c.Name = req.Name
	c.Code = req.Code
	c.Description = req.Description
	c.Status = req.Status
	c.UpdatedBy = updatedByID
	s.repo.UpdateCategory(c)
	return &dto.CategoryResponse{
		UUID:        c.UUID,
		Name:        c.Name,
		Code:        c.Code,
		Description: c.Description,
		Status:      c.Status,
	}, nil
}

func (s *masterServiceImpl) DeleteCategory(uuid string, deletedByID *uint64) error {
	c, err := s.repo.GetCategoryByUUID(uuid)
	if err != nil {
		return err
	}
	c.DeletedBy = deletedByID
	s.repo.UpdateCategory(c)
	return s.repo.DeleteCategory(c)
}

// Brand
func (s *masterServiceImpl) CreateBrand(req dto.CreateBrandRequest, createdByID *uint64) (*dto.BrandResponse, error) {
	st := req.Status
	if st == "" {
		st = "active"
	}
	c := &entity.Brand{
		Name:        req.Name,
		Code:        req.Code,
		Description: req.Description,
		Status:      st,
	}
	c.UUID = helpers.GenerateUUID()
	c.CreatedBy = createdByID
	s.repo.CreateBrand(c)
	return &dto.BrandResponse{
		UUID:        c.UUID,
		Name:        c.Name,
		Code:        c.Code,
		Description: c.Description,
		Status:      c.Status,
		CreatedAt:   c.CreatedAt,
	}, nil
}

func (s *masterServiceImpl) GetBrandByUUID(uuid string) (*dto.BrandResponse, error) {
	c, err := s.repo.GetBrandByUUID(uuid)
	if err != nil {
		return nil, err
	}
	return &dto.BrandResponse{
		UUID:        c.UUID,
		Name:        c.Name,
		Code:        c.Code,
		Description: c.Description,
		Status:      c.Status,
	}, nil
}

func (s *masterServiceImpl) ListBrands(params helpers.PaginationParams) ([]dto.BrandResponse, int64, error) {
	records, total, err := s.repo.ListBrands(params)
	if err != nil {
		return nil, 0, err
	}
	res := make([]dto.BrandResponse, len(records))
	for i, r := range records {
		res[i] = dto.BrandResponse{
			UUID:        r.UUID,
			Name:        r.Name,
			Code:        r.Code,
			Description: r.Description,
			Status:      r.Status,
			CreatedAt:   r.CreatedAt,
		}
	}
	return res, total, nil
}

func (s *masterServiceImpl) UpdateBrand(uuid string, req dto.CreateBrandRequest, updatedByID *uint64) (*dto.BrandResponse, error) {
	c, err := s.repo.GetBrandByUUID(uuid)
	if err != nil {
		return nil, err
	}
	c.Name = req.Name
	c.Code = req.Code
	c.Description = req.Description
	c.Status = req.Status
	c.UpdatedBy = updatedByID
	s.repo.UpdateBrand(c)
	return &dto.BrandResponse{
		UUID:        c.UUID,
		Name:        c.Name,
		Code:        c.Code,
		Description: c.Description,
		Status:      c.Status,
	}, nil
}

func (s *masterServiceImpl) DeleteBrand(uuid string, deletedByID *uint64) error {
	c, err := s.repo.GetBrandByUUID(uuid)
	if err != nil {
		return err
	}
	c.DeletedBy = deletedByID
	s.repo.UpdateBrand(c)
	return s.repo.DeleteBrand(c)
}

// Unit
func (s *masterServiceImpl) CreateUnit(req dto.CreateUnitRequest, createdByID *uint64) (*dto.UnitResponse, error) {
	c := &entity.Unit{
		Name: req.Name,
		Code: req.Code,
	}
	c.UUID = helpers.GenerateUUID()
	c.CreatedBy = createdByID
	s.repo.CreateUnit(c)
	return &dto.UnitResponse{
		UUID: c.UUID,
		Name: c.Name,
		Code: c.Code,
	}, nil
}

func (s *masterServiceImpl) GetUnitByUUID(uuid string) (*dto.UnitResponse, error) {
	c, err := s.repo.GetUnitByUUID(uuid)
	if err != nil {
		return nil, err
	}
	return &dto.UnitResponse{
		UUID: c.UUID,
		Name: c.Name,
		Code: c.Code,
	}, nil
}

func (s *masterServiceImpl) ListUnits(params helpers.PaginationParams) ([]dto.UnitResponse, int64, error) {
	records, total, err := s.repo.ListUnits(params)
	if err != nil {
		return nil, 0, err
	}
	res := make([]dto.UnitResponse, len(records))
	for i, r := range records {
		res[i] = dto.UnitResponse{
			UUID: r.UUID,
			Name: r.Name,
			Code: r.Code,
		}
	}
	return res, total, nil
}

func (s *masterServiceImpl) UpdateUnit(uuid string, req dto.CreateUnitRequest, updatedByID *uint64) (*dto.UnitResponse, error) {
	c, err := s.repo.GetUnitByUUID(uuid)
	if err != nil {
		return nil, err
	}
	c.Name = req.Name
	c.Code = req.Code
	c.UpdatedBy = updatedByID
	s.repo.UpdateUnit(c)
	return &dto.UnitResponse{
		UUID: c.UUID,
		Name: c.Name,
		Code: c.Code,
	}, nil
}

func (s *masterServiceImpl) DeleteUnit(uuid string, deletedByID *uint64) error {
	c, err := s.repo.GetUnitByUUID(uuid)
	if err != nil {
		return err
	}
	c.DeletedBy = deletedByID
	s.repo.UpdateUnit(c)
	return s.repo.DeleteUnit(c)
}

// Warehouse
func (s *masterServiceImpl) CreateWarehouse(req dto.CreateWarehouseRequest, createdByID *uint64) (*dto.WarehouseResponse, error) {
	b, err := s.companyRepo.GetBranchByUUID(req.BranchUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Branch not found")
	}
	st := req.Status
	if st == "" {
		st = "active"
	}
	c := &entity.Warehouse{
		BranchID: b.ID,
		Name:     req.Name,
		Code:     req.Code,
		Address:  req.Address,
		Status:   st,
	}
	c.UUID = helpers.GenerateUUID()
	c.CreatedBy = createdByID
	s.repo.CreateWarehouse(c)
	return &dto.WarehouseResponse{
		UUID:       c.UUID,
		BranchUUID: b.UUID,
		BranchName: b.Name,
		Name:       c.Name,
		Code:       c.Code,
		Address:    c.Address,
		Status:     c.Status,
	}, nil
}

func (s *masterServiceImpl) GetWarehouseByUUID(uuid string) (*dto.WarehouseResponse, error) {
	c, err := s.repo.GetWarehouseByUUID(uuid)
	if err != nil {
		return nil, err
	}
	return &dto.WarehouseResponse{
		UUID:       c.UUID,
		BranchUUID: c.Branch.UUID,
		BranchName: c.Branch.Name,
		Name:       c.Name,
		Code:       c.Code,
		Address:    c.Address,
		Status:     c.Status,
	}, nil
}

func (s *masterServiceImpl) ListWarehouses(params helpers.PaginationParams) ([]dto.WarehouseResponse, int64, error) {
	records, total, err := s.repo.ListWarehouses(params)
	if err != nil {
		return nil, 0, err
	}
	res := make([]dto.WarehouseResponse, len(records))
	for i, r := range records {
		var branchUUID, branchName string
		if r.Branch != nil {
			branchUUID = r.Branch.UUID
			branchName = r.Branch.Name
		}
		res[i] = dto.WarehouseResponse{
			UUID:       r.UUID,
			BranchUUID: branchUUID,
			BranchName: branchName,
			Name:       r.Name,
			Code:       r.Code,
			Address:    r.Address,
			Status:     r.Status,
		}
	}
	return res, total, nil
}

func (s *masterServiceImpl) UpdateWarehouse(uuid string, req dto.CreateWarehouseRequest, updatedByID *uint64) (*dto.WarehouseResponse, error) {
	c, err := s.repo.GetWarehouseByUUID(uuid)
	if err != nil {
		return nil, err
	}
	b, err := s.companyRepo.GetBranchByUUID(req.BranchUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Branch not found")
	}
	c.BranchID = b.ID
	c.Name = req.Name
	c.Code = req.Code
	c.Address = req.Address
	c.Status = req.Status
	c.UpdatedBy = updatedByID
	s.repo.UpdateWarehouse(c)
	return &dto.WarehouseResponse{
		UUID:       c.UUID,
		BranchUUID: b.UUID,
		BranchName: b.Name,
		Name:       c.Name,
		Code:       c.Code,
		Address:    c.Address,
		Status:     c.Status,
	}, nil
}

func (s *masterServiceImpl) DeleteWarehouse(uuid string, deletedByID *uint64) error {
	c, err := s.repo.GetWarehouseByUUID(uuid)
	if err != nil {
		return err
	}
	c.DeletedBy = deletedByID
	s.repo.UpdateWarehouse(c)
	return s.repo.DeleteWarehouse(c)
}

// Tax
func (s *masterServiceImpl) CreateTax(req dto.CreateTaxRequest, createdByID *uint64) (*dto.TaxResponse, error) {
	c := &entity.Tax{
		Name: req.Name,
		Code: req.Code,
		Rate: req.Rate,
	}
	c.UUID = helpers.GenerateUUID()
	c.CreatedBy = createdByID
	s.repo.CreateTax(c)
	return &dto.TaxResponse{
		UUID: c.UUID,
		Name: c.Name,
		Code: c.Code,
		Rate: c.Rate,
	}, nil
}

func (s *masterServiceImpl) GetTaxByUUID(uuid string) (*dto.TaxResponse, error) {
	c, err := s.repo.GetTaxByUUID(uuid)
	if err != nil {
		return nil, err
	}
	return &dto.TaxResponse{
		UUID: c.UUID,
		Name: c.Name,
		Code: c.Code,
		Rate: c.Rate,
	}, nil
}

func (s *masterServiceImpl) ListTaxes(params helpers.PaginationParams) ([]dto.TaxResponse, int64, error) {
	records, total, err := s.repo.ListTaxes(params)
	if err != nil {
		return nil, 0, err
	}
	res := make([]dto.TaxResponse, len(records))
	for i, r := range records {
		res[i] = dto.TaxResponse{
			UUID: r.UUID,
			Name: r.Name,
			Code: r.Code,
			Rate: r.Rate,
		}
	}
	return res, total, nil
}

func (s *masterServiceImpl) UpdateTax(uuid string, req dto.CreateTaxRequest, updatedByID *uint64) (*dto.TaxResponse, error) {
	c, err := s.repo.GetTaxByUUID(uuid)
	if err != nil {
		return nil, err
	}
	c.Name = req.Name
	c.Code = req.Code
	c.Rate = req.Rate
	c.UpdatedBy = updatedByID
	s.repo.UpdateTax(c)
	return &dto.TaxResponse{
		UUID: c.UUID,
		Name: c.Name,
		Code: c.Code,
		Rate: c.Rate,
	}, nil
}

func (s *masterServiceImpl) DeleteTax(uuid string, deletedByID *uint64) error {
	c, err := s.repo.GetTaxByUUID(uuid)
	if err != nil {
		return err
	}
	c.DeletedBy = deletedByID
	s.repo.UpdateTax(c)
	return s.repo.DeleteTax(c)
}

// Currency
func (s *masterServiceImpl) CreateCurrency(req dto.CreateCurrencyRequest, createdByID *uint64) (*dto.CurrencyResponse, error) {
	c := &entity.Currency{
		Name:         req.Name,
		Code:         req.Code,
		Symbol:       req.Symbol,
		ExchangeRate: req.ExchangeRate,
		IsDefault:    req.IsDefault,
	}
	c.UUID = helpers.GenerateUUID()
	c.CreatedBy = createdByID
	s.repo.CreateCurrency(c)
	return &dto.CurrencyResponse{
		UUID:         c.UUID,
		Name:         c.Name,
		Code:         c.Code,
		Symbol:       c.Symbol,
		ExchangeRate: c.ExchangeRate,
		IsDefault:    c.IsDefault,
	}, nil
}

func (s *masterServiceImpl) GetCurrencyByUUID(uuid string) (*dto.CurrencyResponse, error) {
	c, err := s.repo.GetCurrencyByUUID(uuid)
	if err != nil {
		return nil, err
	}
	return &dto.CurrencyResponse{
		UUID:         c.UUID,
		Name:         c.Name,
		Code:         c.Code,
		Symbol:       c.Symbol,
		ExchangeRate: c.ExchangeRate,
		IsDefault:    c.IsDefault,
	}, nil
}

func (s *masterServiceImpl) ListCurrencies(params helpers.PaginationParams) ([]dto.CurrencyResponse, int64, error) {
	records, total, err := s.repo.ListCurrencies(params)
	if err != nil {
		return nil, 0, err
	}
	res := make([]dto.CurrencyResponse, len(records))
	for i, r := range records {
		res[i] = dto.CurrencyResponse{
			UUID:         r.UUID,
			Name:         r.Name,
			Code:         r.Code,
			Symbol:       r.Symbol,
			ExchangeRate: r.ExchangeRate,
			IsDefault:    r.IsDefault,
		}
	}
	return res, total, nil
}

func (s *masterServiceImpl) UpdateCurrency(uuid string, req dto.CreateCurrencyRequest, updatedByID *uint64) (*dto.CurrencyResponse, error) {
	c, err := s.repo.GetCurrencyByUUID(uuid)
	if err != nil {
		return nil, err
	}
	c.Name = req.Name
	c.Code = req.Code
	c.Symbol = req.Symbol
	c.ExchangeRate = req.ExchangeRate
	c.IsDefault = req.IsDefault
	c.UpdatedBy = updatedByID
	s.repo.UpdateCurrency(c)
	return &dto.CurrencyResponse{
		UUID:         c.UUID,
		Name:         c.Name,
		Code:         c.Code,
		Symbol:       c.Symbol,
		ExchangeRate: c.ExchangeRate,
		IsDefault:    c.IsDefault,
	}, nil
}

func (s *masterServiceImpl) DeleteCurrency(uuid string, deletedByID *uint64) error {
	c, err := s.repo.GetCurrencyByUUID(uuid)
	if err != nil {
		return err
	}
	c.DeletedBy = deletedByID
	s.repo.UpdateCurrency(c)
	return s.repo.DeleteCurrency(c)
}
