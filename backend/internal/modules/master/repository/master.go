package repository

import (
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/master/entity"

	"gorm.io/gorm"
)

type MasterRepository interface {
	// Customer
	CreateCustomer(customer *entity.Customer) error
	GetCustomerByUUID(uuid string) (*entity.Customer, error)
	ListCustomers(params helpers.PaginationParams) ([]entity.Customer, int64, error)
	UpdateCustomer(customer *entity.Customer) error
	DeleteCustomer(customer *entity.Customer) error

	// Supplier
	CreateSupplier(supplier *entity.Supplier) error
	GetSupplierByUUID(uuid string) (*entity.Supplier, error)
	ListSuppliers(params helpers.PaginationParams) ([]entity.Supplier, int64, error)
	UpdateSupplier(supplier *entity.Supplier) error
	DeleteSupplier(supplier *entity.Supplier) error

	// Category
	CreateCategory(cat *entity.Category) error
	GetCategoryByUUID(uuid string) (*entity.Category, error)
	ListCategories(params helpers.PaginationParams) ([]entity.Category, int64, error)
	UpdateCategory(cat *entity.Category) error
	DeleteCategory(cat *entity.Category) error

	// Brand
	CreateBrand(brand *entity.Brand) error
	GetBrandByUUID(uuid string) (*entity.Brand, error)
	ListBrands(params helpers.PaginationParams) ([]entity.Brand, int64, error)
	UpdateBrand(brand *entity.Brand) error
	DeleteBrand(brand *entity.Brand) error

	// Unit
	CreateUnit(unit *entity.Unit) error
	GetUnitByUUID(uuid string) (*entity.Unit, error)
	ListUnits(params helpers.PaginationParams) ([]entity.Unit, int64, error)
	UpdateUnit(unit *entity.Unit) error
	DeleteUnit(unit *entity.Unit) error

	// Warehouse
	CreateWarehouse(wh *entity.Warehouse) error
	GetWarehouseByUUID(uuid string) (*entity.Warehouse, error)
	ListWarehouses(params helpers.PaginationParams) ([]entity.Warehouse, int64, error)
	UpdateWarehouse(wh *entity.Warehouse) error
	DeleteWarehouse(wh *entity.Warehouse) error

	// Tax
	CreateTax(tax *entity.Tax) error
	GetTaxByUUID(uuid string) (*entity.Tax, error)
	ListTaxes(params helpers.PaginationParams) ([]entity.Tax, int64, error)
	UpdateTax(tax *entity.Tax) error
	DeleteTax(tax *entity.Tax) error

	// Currency
	CreateCurrency(curr *entity.Currency) error
	GetCurrencyByUUID(uuid string) (*entity.Currency, error)
	ListCurrencies(params helpers.PaginationParams) ([]entity.Currency, int64, error)
	UpdateCurrency(curr *entity.Currency) error
	DeleteCurrency(curr *entity.Currency) error
}

type masterRepository struct {
	db *gorm.DB
}

func NewMasterRepository(db *gorm.DB) MasterRepository {
	return &masterRepository{db: db}
}

// Customers
func (r *masterRepository) CreateCustomer(customer *entity.Customer) error {
	return r.db.Create(customer).Error
}
func (r *masterRepository) GetCustomerByUUID(uuid string) (*entity.Customer, error) {
	var res entity.Customer
	err := r.db.Where("uuid = ? AND deleted_at IS NULL", uuid).First(&res).Error
	return &res, err
}
func (r *masterRepository) ListCustomers(params helpers.PaginationParams) ([]entity.Customer, int64, error) {
	var records []entity.Customer
	var total int64
	query := r.db.Model(&entity.Customer{}).Where("deleted_at IS NULL")
	if params.Search != "" {
		p := "%" + params.Search + "%"
		query = query.Where("name LIKE ? OR code LIKE ?", p, p)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&records).Error
	return records, total, err
}
func (r *masterRepository) UpdateCustomer(customer *entity.Customer) error {
	return r.db.Save(customer).Error
}
func (r *masterRepository) DeleteCustomer(customer *entity.Customer) error {
	return r.db.Delete(customer).Error
}

// Suppliers
func (r *masterRepository) CreateSupplier(supplier *entity.Supplier) error {
	return r.db.Create(supplier).Error
}
func (r *masterRepository) GetSupplierByUUID(uuid string) (*entity.Supplier, error) {
	var res entity.Supplier
	err := r.db.Where("uuid = ? AND deleted_at IS NULL", uuid).First(&res).Error
	return &res, err
}
func (r *masterRepository) ListSuppliers(params helpers.PaginationParams) ([]entity.Supplier, int64, error) {
	var records []entity.Supplier
	var total int64
	query := r.db.Model(&entity.Supplier{}).Where("deleted_at IS NULL")
	if params.Search != "" {
		p := "%" + params.Search + "%"
		query = query.Where("name LIKE ? OR code LIKE ?", p, p)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&records).Error
	return records, total, err
}
func (r *masterRepository) UpdateSupplier(supplier *entity.Supplier) error {
	return r.db.Save(supplier).Error
}
func (r *masterRepository) DeleteSupplier(supplier *entity.Supplier) error {
	return r.db.Delete(supplier).Error
}

// Category
func (r *masterRepository) CreateCategory(cat *entity.Category) error {
	return r.db.Create(cat).Error
}
func (r *masterRepository) GetCategoryByUUID(uuid string) (*entity.Category, error) {
	var res entity.Category
	err := r.db.Where("uuid = ? AND deleted_at IS NULL", uuid).First(&res).Error
	return &res, err
}
func (r *masterRepository) ListCategories(params helpers.PaginationParams) ([]entity.Category, int64, error) {
	var records []entity.Category
	var total int64
	query := r.db.Model(&entity.Category{}).Where("deleted_at IS NULL")
	if params.Search != "" {
		p := "%" + params.Search + "%"
		query = query.Where("name LIKE ? OR code LIKE ?", p, p)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&records).Error
	return records, total, err
}
func (r *masterRepository) UpdateCategory(cat *entity.Category) error {
	return r.db.Save(cat).Error
}
func (r *masterRepository) DeleteCategory(cat *entity.Category) error {
	return r.db.Delete(cat).Error
}

// Brand
func (r *masterRepository) CreateBrand(brand *entity.Brand) error {
	return r.db.Create(brand).Error
}
func (r *masterRepository) GetBrandByUUID(uuid string) (*entity.Brand, error) {
	var res entity.Brand
	err := r.db.Where("uuid = ? AND deleted_at IS NULL", uuid).First(&res).Error
	return &res, err
}
func (r *masterRepository) ListBrands(params helpers.PaginationParams) ([]entity.Brand, int64, error) {
	var records []entity.Brand
	var total int64
	query := r.db.Model(&entity.Brand{}).Where("deleted_at IS NULL")
	if params.Search != "" {
		p := "%" + params.Search + "%"
		query = query.Where("name LIKE ? OR code LIKE ?", p, p)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&records).Error
	return records, total, err
}
func (r *masterRepository) UpdateBrand(brand *entity.Brand) error {
	return r.db.Save(brand).Error
}
func (r *masterRepository) DeleteBrand(brand *entity.Brand) error {
	return r.db.Delete(brand).Error
}

// Unit
func (r *masterRepository) CreateUnit(unit *entity.Unit) error {
	return r.db.Create(unit).Error
}
func (r *masterRepository) GetUnitByUUID(uuid string) (*entity.Unit, error) {
	var res entity.Unit
	err := r.db.Where("uuid = ? AND deleted_at IS NULL", uuid).First(&res).Error
	return &res, err
}
func (r *masterRepository) ListUnits(params helpers.PaginationParams) ([]entity.Unit, int64, error) {
	var records []entity.Unit
	var total int64
	query := r.db.Model(&entity.Unit{}).Where("deleted_at IS NULL")
	if params.Search != "" {
		p := "%" + params.Search + "%"
		query = query.Where("name LIKE ? OR code LIKE ?", p, p)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&records).Error
	return records, total, err
}
func (r *masterRepository) UpdateUnit(unit *entity.Unit) error {
	return r.db.Save(unit).Error
}
func (r *masterRepository) DeleteUnit(unit *entity.Unit) error {
	return r.db.Delete(unit).Error
}

// Warehouse
func (r *masterRepository) CreateWarehouse(wh *entity.Warehouse) error {
	return r.db.Create(wh).Error
}
func (r *masterRepository) GetWarehouseByUUID(uuid string) (*entity.Warehouse, error) {
	var res entity.Warehouse
	err := r.db.Preload("Branch").Where("uuid = ? AND deleted_at IS NULL", uuid).First(&res).Error
	return &res, err
}
func (r *masterRepository) ListWarehouses(params helpers.PaginationParams) ([]entity.Warehouse, int64, error) {
	var records []entity.Warehouse
	var total int64
	query := r.db.Model(&entity.Warehouse{}).Preload("Branch").Where("deleted_at IS NULL")
	if params.Search != "" {
		p := "%" + params.Search + "%"
		query = query.Where("name LIKE ? OR code LIKE ?", p, p)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&records).Error
	return records, total, err
}
func (r *masterRepository) UpdateWarehouse(wh *entity.Warehouse) error {
	return r.db.Save(wh).Error
}
func (r *masterRepository) DeleteWarehouse(wh *entity.Warehouse) error {
	return r.db.Delete(wh).Error
}

// Tax
func (r *masterRepository) CreateTax(tax *entity.Tax) error {
	return r.db.Create(tax).Error
}
func (r *masterRepository) GetTaxByUUID(uuid string) (*entity.Tax, error) {
	var res entity.Tax
	err := r.db.Where("uuid = ? AND deleted_at IS NULL", uuid).First(&res).Error
	return &res, err
}
func (r *masterRepository) ListTaxes(params helpers.PaginationParams) ([]entity.Tax, int64, error) {
	var records []entity.Tax
	var total int64
	query := r.db.Model(&entity.Tax{}).Where("deleted_at IS NULL")
	if params.Search != "" {
		p := "%" + params.Search + "%"
		query = query.Where("name LIKE ? OR code LIKE ?", p, p)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&records).Error
	return records, total, err
}
func (r *masterRepository) UpdateTax(tax *entity.Tax) error {
	return r.db.Save(tax).Error
}
func (r *masterRepository) DeleteTax(tax *entity.Tax) error {
	return r.db.Delete(tax).Error
}

// Currency
func (r *masterRepository) CreateCurrency(curr *entity.Currency) error {
	return r.db.Create(curr).Error
}
func (r *masterRepository) GetCurrencyByUUID(uuid string) (*entity.Currency, error) {
	var res entity.Currency
	err := r.db.Where("uuid = ? AND deleted_at IS NULL", uuid).First(&res).Error
	return &res, err
}
func (r *masterRepository) ListCurrencies(params helpers.PaginationParams) ([]entity.Currency, int64, error) {
	var records []entity.Currency
	var total int64
	query := r.db.Model(&entity.Currency{}).Where("deleted_at IS NULL")
	if params.Search != "" {
		p := "%" + params.Search + "%"
		query = query.Where("name LIKE ? OR code LIKE ?", p, p)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&records).Error
	return records, total, err
}
func (r *masterRepository) UpdateCurrency(curr *entity.Currency) error {
	return r.db.Save(curr).Error
}
func (r *masterRepository) DeleteCurrency(curr *entity.Currency) error {
	return r.db.Delete(curr).Error
}
