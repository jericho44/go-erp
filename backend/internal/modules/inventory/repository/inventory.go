package repository

import (
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/inventory/entity"

	"gorm.io/gorm"
)

type InventoryRepository interface {
	// Product
	CreateProduct(p *entity.Product) error
	GetProductByUUID(uuid string) (*entity.Product, error)
	GetProductByID(id uint64) (*entity.Product, error)
	ListProducts(params helpers.PaginationParams) ([]entity.Product, int64, error)
	UpdateProduct(p *entity.Product) error
	DeleteProduct(p *entity.Product) error

	// Stock & Movements
	GetStock(productID, warehouseID uint64) (*entity.Stock, error)
	SaveStock(tx *gorm.DB, stock *entity.Stock) error
	CreateMovement(tx *gorm.DB, movement *entity.StockMovement) error
	ListMovements(productID uint64) ([]entity.StockMovement, error)

	// Adjustments
	CreateAdjustment(tx *gorm.DB, adj *entity.StockAdjustment) error
	GetAdjustmentByUUID(uuid string) (*entity.StockAdjustment, error)
	ListAdjustments(params helpers.PaginationParams) ([]entity.StockAdjustment, int64, error)
	UpdateAdjustment(tx *gorm.DB, adj *entity.StockAdjustment) error

	// Transfers
	CreateTransfer(tx *gorm.DB, transfer *entity.StockTransfer) error
	GetTransferByUUID(uuid string) (*entity.StockTransfer, error)
	ListTransfers(params helpers.PaginationParams) ([]entity.StockTransfer, int64, error)
	UpdateTransfer(tx *gorm.DB, transfer *entity.StockTransfer) error

	// Transaction support
	Transaction(fn func(tx *gorm.DB) error) error
}

type inventoryRepository struct {
	db *gorm.DB
}

func NewInventoryRepository(db *gorm.DB) InventoryRepository {
	return &inventoryRepository{db: db}
}

func (r *inventoryRepository) Transaction(fn func(tx *gorm.DB) error) error {
	return r.db.Transaction(fn)
}

// Product
func (r *inventoryRepository) CreateProduct(p *entity.Product) error {
	return r.db.Create(p).Error
}
func (r *inventoryRepository) GetProductByUUID(uuid string) (*entity.Product, error) {
	var res entity.Product
	err := r.db.Preload("Category").Preload("Brand").Preload("Unit").Preload("Tax").
		Where("uuid = ? AND deleted_at IS NULL", uuid).First(&res).Error
	return &res, err
}
func (r *inventoryRepository) GetProductByID(id uint64) (*entity.Product, error) {
	var res entity.Product
	err := r.db.Preload("Category").Preload("Brand").Preload("Unit").Preload("Tax").
		Where("id = ? AND deleted_at IS NULL", id).First(&res).Error
	return &res, err
}
func (r *inventoryRepository) ListProducts(params helpers.PaginationParams) ([]entity.Product, int64, error) {
	var records []entity.Product
	var total int64
	query := r.db.Model(&entity.Product{}).Preload("Category").Preload("Brand").Preload("Unit").Preload("Tax").Where("deleted_at IS NULL")
	if params.Search != "" {
		p := "%" + params.Search + "%"
		query = query.Where("name LIKE ? OR sku LIKE ?", p, p)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&records).Error
	return records, total, err
}
func (r *inventoryRepository) UpdateProduct(p *entity.Product) error {
	return r.db.Save(p).Error
}
func (r *inventoryRepository) DeleteProduct(p *entity.Product) error {
	return r.db.Delete(p).Error
}

// Stock & Movements
func (r *inventoryRepository) GetStock(productID, warehouseID uint64) (*entity.Stock, error) {
	var stock entity.Stock
	err := r.db.Where("product_id = ? AND warehouse_id = ?", productID, warehouseID).First(&stock).Error
	return &stock, err
}
func (r *inventoryRepository) SaveStock(tx *gorm.DB, stock *entity.Stock) error {
	dbInstance := r.db
	if tx != nil {
		dbInstance = tx
	}
	return dbInstance.Save(stock).Error
}
func (r *inventoryRepository) CreateMovement(tx *gorm.DB, movement *entity.StockMovement) error {
	dbInstance := r.db
	if tx != nil {
		dbInstance = tx
	}
	return dbInstance.Create(movement).Error
}
func (r *inventoryRepository) ListMovements(productID uint64) ([]entity.StockMovement, error) {
	var movements []entity.StockMovement
	err := r.db.Preload("Warehouse").Where("product_id = ?", productID).Order("movement_date desc").Find(&movements).Error
	return movements, err
}

// Adjustments
func (r *inventoryRepository) CreateAdjustment(tx *gorm.DB, adj *entity.StockAdjustment) error {
	dbInstance := r.db
	if tx != nil {
		dbInstance = tx
	}
	return dbInstance.Create(adj).Error
}
func (r *inventoryRepository) GetAdjustmentByUUID(uuid string) (*entity.StockAdjustment, error) {
	var adj entity.StockAdjustment
	err := r.db.Preload("Warehouse").Preload("Items.Product").Where("uuid = ?", uuid).First(&adj).Error
	return &adj, err
}
func (r *inventoryRepository) ListAdjustments(params helpers.PaginationParams) ([]entity.StockAdjustment, int64, error) {
	var adjs []entity.StockAdjustment
	var total int64
	query := r.db.Model(&entity.StockAdjustment{}).Preload("Warehouse").Where("deleted_at IS NULL")
	if params.Search != "" {
		p := "%" + params.Search + "%"
		query = query.Where("adjustment_number LIKE ?", p)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&adjs).Error
	return adjs, total, err
}
func (r *inventoryRepository) UpdateAdjustment(tx *gorm.DB, adj *entity.StockAdjustment) error {
	dbInstance := r.db
	if tx != nil {
		dbInstance = tx
	}
	return dbInstance.Save(adj).Error
}

// Transfers
func (r *inventoryRepository) CreateTransfer(tx *gorm.DB, transfer *entity.StockTransfer) error {
	dbInstance := r.db
	if tx != nil {
		dbInstance = tx
	}
	return dbInstance.Create(transfer).Error
}
func (r *inventoryRepository) GetTransferByUUID(uuid string) (*entity.StockTransfer, error) {
	var transfer entity.StockTransfer
	err := r.db.Preload("SourceWarehouse").Preload("DestinationWarehouse").Preload("Items.Product").Where("uuid = ?", uuid).First(&transfer).Error
	return &transfer, err
}
func (r *inventoryRepository) ListTransfers(params helpers.PaginationParams) ([]entity.StockTransfer, int64, error) {
	var transfers []entity.StockTransfer
	var total int64
	query := r.db.Model(&entity.StockTransfer{}).Preload("SourceWarehouse").Preload("DestinationWarehouse").Where("deleted_at IS NULL")
	if params.Search != "" {
		p := "%" + params.Search + "%"
		query = query.Where("transfer_number LIKE ?", p)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&transfers).Error
	return transfers, total, err
}
func (r *inventoryRepository) UpdateTransfer(tx *gorm.DB, transfer *entity.StockTransfer) error {
	dbInstance := r.db
	if tx != nil {
		dbInstance = tx
	}
	return dbInstance.Save(transfer).Error
}
