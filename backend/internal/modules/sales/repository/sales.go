package repository

import (
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/sales/entity"

	"gorm.io/gorm"
)

type SalesRepository interface {
	// SQ
	CreateSQ(sq *entity.SalesQuotation) error
	GetSQByUUID(uuid string) (*entity.SalesQuotation, error)
	ListSQ(params helpers.PaginationParams) ([]entity.SalesQuotation, int64, error)
	UpdateSQ(sq *entity.SalesQuotation) error

	// SO
	CreateSO(so *entity.SalesOrder) error
	GetSOByUUID(uuid string) (*entity.SalesOrder, error)
	ListSO(params helpers.PaginationParams) ([]entity.SalesOrder, int64, error)
	UpdateSO(tx *gorm.DB, so *entity.SalesOrder) error

	// Delivery Order
	CreateDelivery(tx *gorm.DB, do *entity.DeliveryOrder) error
	GetDeliveryByUUID(uuid string) (*entity.DeliveryOrder, error)
	ListDeliveries(params helpers.PaginationParams) ([]entity.DeliveryOrder, int64, error)

	// Invoices
	CreateInvoice(tx *gorm.DB, inv *entity.SalesInvoice) error
	GetInvoiceByUUID(uuid string) (*entity.SalesInvoice, error)
	ListInvoices(params helpers.PaginationParams) ([]entity.SalesInvoice, int64, error)
	UpdateInvoice(tx *gorm.DB, inv *entity.SalesInvoice) error

	Transaction(fn func(tx *gorm.DB) error) error
}

type salesRepository struct {
	db *gorm.DB
}

func NewSalesRepository(db *gorm.DB) SalesRepository {
	return &salesRepository{db: db}
}

func (r *salesRepository) Transaction(fn func(tx *gorm.DB) error) error {
	return r.db.Transaction(fn)
}

// SQ
func (r *salesRepository) CreateSQ(sq *entity.SalesQuotation) error {
	return r.db.Create(sq).Error
}
func (r *salesRepository) GetSQByUUID(uuid string) (*entity.SalesQuotation, error) {
	var sq entity.SalesQuotation
	err := r.db.Preload("Customer").Preload("Items.Product").Where("uuid = ?", uuid).First(&sq).Error
	return &sq, err
}
func (r *salesRepository) ListSQ(params helpers.PaginationParams) ([]entity.SalesQuotation, int64, error) {
	var records []entity.SalesQuotation
	var total int64
	query := r.db.Model(&entity.SalesQuotation{}).Preload("Customer").Where("deleted_at IS NULL")
	if params.Search != "" {
		p := "%" + params.Search + "%"
		query = query.Where("quotation_number LIKE ?", p)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&records).Error
	return records, total, err
}
func (r *salesRepository) UpdateSQ(sq *entity.SalesQuotation) error {
	return r.db.Save(sq).Error
}

// SO
func (r *salesRepository) CreateSO(so *entity.SalesOrder) error {
	return r.db.Create(so).Error
}
func (r *salesRepository) GetSOByUUID(uuid string) (*entity.SalesOrder, error) {
	var so entity.SalesOrder
	err := r.db.Preload("Customer").Preload("Items.Product").Where("uuid = ?", uuid).First(&so).Error
	return &so, err
}
func (r *salesRepository) ListSO(params helpers.PaginationParams) ([]entity.SalesOrder, int64, error) {
	var records []entity.SalesOrder
	var total int64
	query := r.db.Model(&entity.SalesOrder{}).Preload("Customer").Where("deleted_at IS NULL")
	if params.Search != "" {
		p := "%" + params.Search + "%"
		query = query.Where("so_number LIKE ?", p)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&records).Error
	return records, total, err
}
func (r *salesRepository) UpdateSO(tx *gorm.DB, so *entity.SalesOrder) error {
	dbInstance := r.db
	if tx != nil {
		dbInstance = tx
	}
	return dbInstance.Save(so).Error
}

// Delivery Order
func (r *salesRepository) CreateDelivery(tx *gorm.DB, do *entity.DeliveryOrder) error {
	dbInstance := r.db
	if tx != nil {
		dbInstance = tx
	}
	return dbInstance.Create(do).Error
}
func (r *salesRepository) GetDeliveryByUUID(uuid string) (*entity.DeliveryOrder, error) {
	var do entity.DeliveryOrder
	err := r.db.Preload("SalesOrder").Preload("Items.Product").Where("uuid = ?", uuid).First(&do).Error
	return &do, err
}
func (r *salesRepository) ListDeliveries(params helpers.PaginationParams) ([]entity.DeliveryOrder, int64, error) {
	var records []entity.DeliveryOrder
	var total int64
	query := r.db.Model(&entity.DeliveryOrder{}).Preload("SalesOrder").Where("deleted_at IS NULL")
	if params.Search != "" {
		p := "%" + params.Search + "%"
		query = query.Where("delivery_number LIKE ?", p)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&records).Error
	return records, total, err
}

// Invoice
func (r *salesRepository) CreateInvoice(tx *gorm.DB, inv *entity.SalesInvoice) error {
	dbInstance := r.db
	if tx != nil {
		dbInstance = tx
	}
	return dbInstance.Create(inv).Error
}
func (r *salesRepository) GetInvoiceByUUID(uuid string) (*entity.SalesInvoice, error) {
	var inv entity.SalesInvoice
	err := r.db.Preload("SalesOrder.Customer").Where("uuid = ?", uuid).First(&inv).Error
	return &inv, err
}
func (r *salesRepository) ListInvoices(params helpers.PaginationParams) ([]entity.SalesInvoice, int64, error) {
	var records []entity.SalesInvoice
	var total int64
	query := r.db.Model(&entity.SalesInvoice{}).Preload("SalesOrder").Where("deleted_at IS NULL")
	if params.Search != "" {
		p := "%" + params.Search + "%"
		query = query.Where("invoice_number LIKE ?", p)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&records).Error
	return records, total, err
}
func (r *salesRepository) UpdateInvoice(tx *gorm.DB, inv *entity.SalesInvoice) error {
	dbInstance := r.db
	if tx != nil {
		dbInstance = tx
	}
	return dbInstance.Save(inv).Error
}
