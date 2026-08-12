package repository

import (
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/manufacturing/entity"

	"gorm.io/gorm"
)

type ManufacturingRepository interface {
	// BOM
	CreateBOM(bom *entity.BillOfMaterial) error
	GetBOMByUUID(uuid string) (*entity.BillOfMaterial, error)
	ListBOMs(params helpers.PaginationParams) ([]entity.BillOfMaterial, int64, error)
	UpdateBOM(bom *entity.BillOfMaterial) error
	DeleteBOM(bom *entity.BillOfMaterial) error

	// Production Orders
	CreateProductionOrder(order *entity.ProductionOrder) error
	GetProductionOrderByUUID(uuid string) (*entity.ProductionOrder, error)
	ListProductionOrders(params helpers.PaginationParams) ([]entity.ProductionOrder, int64, error)
	UpdateProductionOrder(tx *gorm.DB, order *entity.ProductionOrder) error

	Transaction(fn func(tx *gorm.DB) error) error
}

type manufacturingRepository struct {
	db *gorm.DB
}

func NewManufacturingRepository(db *gorm.DB) ManufacturingRepository {
	return &manufacturingRepository{db: db}
}

func (r *manufacturingRepository) Transaction(fn func(tx *gorm.DB) error) error {
	return r.db.Transaction(fn)
}

// BOM
func (r *manufacturingRepository) CreateBOM(bom *entity.BillOfMaterial) error {
	return r.db.Create(bom).Error
}

func (r *manufacturingRepository) GetBOMByUUID(uuid string) (*entity.BillOfMaterial, error) {
	var bom entity.BillOfMaterial
	err := r.db.Preload("Product").Preload("Items.Product").
		Where("uuid = ? AND deleted_at IS NULL", uuid).First(&bom).Error
	return &bom, err
}

func (r *manufacturingRepository) ListBOMs(params helpers.PaginationParams) ([]entity.BillOfMaterial, int64, error) {
	var boms []entity.BillOfMaterial
	var total int64
	query := r.db.Model(&entity.BillOfMaterial{}).Preload("Product").Where("deleted_at IS NULL")
	if params.Search != "" {
		p := "%" + params.Search + "%"
		query = query.Where("name LIKE ? OR code LIKE ?", p, p)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&boms).Error
	return boms, total, err
}

func (r *manufacturingRepository) UpdateBOM(bom *entity.BillOfMaterial) error {
	return r.db.Save(bom).Error
}

func (r *manufacturingRepository) DeleteBOM(bom *entity.BillOfMaterial) error {
	return r.db.Delete(bom).Error
}

// Production Orders
func (r *manufacturingRepository) CreateProductionOrder(order *entity.ProductionOrder) error {
	return r.db.Create(order).Error
}

func (r *manufacturingRepository) GetProductionOrderByUUID(uuid string) (*entity.ProductionOrder, error) {
	var order entity.ProductionOrder
	err := r.db.Preload("BOM.Product").Preload("Items.Product").
		Where("uuid = ? AND deleted_at IS NULL", uuid).First(&order).Error
	return &order, err
}

func (r *manufacturingRepository) ListProductionOrders(params helpers.PaginationParams) ([]entity.ProductionOrder, int64, error) {
	var orders []entity.ProductionOrder
	var total int64
	query := r.db.Model(&entity.ProductionOrder{}).Preload("BOM.Product").Where("deleted_at IS NULL")
	if params.Search != "" {
		p := "%" + params.Search + "%"
		query = query.Where("order_number LIKE ?", p)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&orders).Error
	return orders, total, err
}

func (r *manufacturingRepository) UpdateProductionOrder(tx *gorm.DB, order *entity.ProductionOrder) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.Save(order).Error
}
