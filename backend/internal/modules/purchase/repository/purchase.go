package repository

import (
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/purchase/entity"

	"gorm.io/gorm"
)

type PurchaseRepository interface {
	// PR
	CreatePR(pr *entity.PurchaseRequest) error
	GetPRByUUID(uuid string) (*entity.PurchaseRequest, error)
	ListPR(params helpers.PaginationParams) ([]entity.PurchaseRequest, int64, error)
	UpdatePR(pr *entity.PurchaseRequest) error

	// PO
	CreatePO(po *entity.PurchaseOrder) error
	GetPOByUUID(uuid string) (*entity.PurchaseOrder, error)
	ListPO(params helpers.PaginationParams) ([]entity.PurchaseOrder, int64, error)
	UpdatePO(tx *gorm.DB, po *entity.PurchaseOrder) error

	// Goods Receipt
	CreateReceipt(tx *gorm.DB, gr *entity.GoodsReceipt) error
	GetReceiptByUUID(uuid string) (*entity.GoodsReceipt, error)
	ListReceipts(params helpers.PaginationParams) ([]entity.GoodsReceipt, int64, error)

	// Invoices
	CreateInvoice(tx *gorm.DB, inv *entity.PurchaseInvoice) error
	GetInvoiceByUUID(uuid string) (*entity.PurchaseInvoice, error)
	ListInvoices(params helpers.PaginationParams) ([]entity.PurchaseInvoice, int64, error)
	UpdateInvoice(tx *gorm.DB, inv *entity.PurchaseInvoice) error

	Transaction(fn func(tx *gorm.DB) error) error
}

type purchaseRepository struct {
	db *gorm.DB
}

func NewPurchaseRepository(db *gorm.DB) PurchaseRepository {
	return &purchaseRepository{db: db}
}

func (r *purchaseRepository) Transaction(fn func(tx *gorm.DB) error) error {
	return r.db.Transaction(fn)
}

// PR
func (r *purchaseRepository) CreatePR(pr *entity.PurchaseRequest) error {
	return r.db.Create(pr).Error
}
func (r *purchaseRepository) GetPRByUUID(uuid string) (*entity.PurchaseRequest, error) {
	var pr entity.PurchaseRequest
	err := r.db.Preload("Items.Product").Where("uuid = ?", uuid).First(&pr).Error
	return &pr, err
}
func (r *purchaseRepository) ListPR(params helpers.PaginationParams) ([]entity.PurchaseRequest, int64, error) {
	var records []entity.PurchaseRequest
	var total int64
	query := r.db.Model(&entity.PurchaseRequest{}).Where("deleted_at IS NULL")
	if params.Search != "" {
		p := "%" + params.Search + "%"
		query = query.Where("request_number LIKE ?", p)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&records).Error
	return records, total, err
}
func (r *purchaseRepository) UpdatePR(pr *entity.PurchaseRequest) error {
	return r.db.Save(pr).Error
}

// PO
func (r *purchaseRepository) CreatePO(po *entity.PurchaseOrder) error {
	return r.db.Create(po).Error
}
func (r *purchaseRepository) GetPOByUUID(uuid string) (*entity.PurchaseOrder, error) {
	var po entity.PurchaseOrder
	err := r.db.Preload("Supplier").Preload("Items.Product").Where("uuid = ?", uuid).First(&po).Error
	return &po, err
}
func (r *purchaseRepository) ListPO(params helpers.PaginationParams) ([]entity.PurchaseOrder, int64, error) {
	var records []entity.PurchaseOrder
	var total int64
	query := r.db.Model(&entity.PurchaseOrder{}).Preload("Supplier").Where("deleted_at IS NULL")
	if params.Search != "" {
		p := "%" + params.Search + "%"
		query = query.Where("po_number LIKE ?", p)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&records).Error
	return records, total, err
}
func (r *purchaseRepository) UpdatePO(tx *gorm.DB, po *entity.PurchaseOrder) error {
	dbInstance := r.db
	if tx != nil {
		dbInstance = tx
	}
	return dbInstance.Save(po).Error
}

// Receipt
func (r *purchaseRepository) CreateReceipt(tx *gorm.DB, gr *entity.GoodsReceipt) error {
	dbInstance := r.db
	if tx != nil {
		dbInstance = tx
	}
	return dbInstance.Create(gr).Error
}
func (r *purchaseRepository) GetReceiptByUUID(uuid string) (*entity.GoodsReceipt, error) {
	var gr entity.GoodsReceipt
	err := r.db.Preload("PurchaseOrder").Preload("Items.Product").Where("uuid = ?", uuid).First(&gr).Error
	return &gr, err
}
func (r *purchaseRepository) ListReceipts(params helpers.PaginationParams) ([]entity.GoodsReceipt, int64, error) {
	var records []entity.GoodsReceipt
	var total int64
	query := r.db.Model(&entity.GoodsReceipt{}).Preload("PurchaseOrder").Where("deleted_at IS NULL")
	if params.Search != "" {
		p := "%" + params.Search + "%"
		query = query.Where("receipt_number LIKE ?", p)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&records).Error
	return records, total, err
}

// Invoice
func (r *purchaseRepository) CreateInvoice(tx *gorm.DB, inv *entity.PurchaseInvoice) error {
	dbInstance := r.db
	if tx != nil {
		dbInstance = tx
	}
	return dbInstance.Create(inv).Error
}
func (r *purchaseRepository) GetInvoiceByUUID(uuid string) (*entity.PurchaseInvoice, error) {
	var inv entity.PurchaseInvoice
	err := r.db.Preload("PurchaseOrder.Supplier").Where("uuid = ?", uuid).First(&inv).Error
	return &inv, err
}
func (r *purchaseRepository) ListInvoices(params helpers.PaginationParams) ([]entity.PurchaseInvoice, int64, error) {
	var records []entity.PurchaseInvoice
	var total int64
	query := r.db.Model(&entity.PurchaseInvoice{}).Preload("PurchaseOrder").Where("deleted_at IS NULL")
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
func (r *purchaseRepository) UpdateInvoice(tx *gorm.DB, inv *entity.PurchaseInvoice) error {
	dbInstance := r.db
	if tx != nil {
		dbInstance = tx
	}
	return dbInstance.Save(inv).Error
}
