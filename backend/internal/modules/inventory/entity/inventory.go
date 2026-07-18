package entity

import (
	"time"

	auth "go-boilerplate/internal/modules/auth/entity"
	master "go-boilerplate/internal/modules/master/entity"
)

// Product catalog entry (Rule 46)
type Product struct {
	auth.BaseEntity
	CategoryID    uint64           `gorm:"not null;index;column:category_id" json:"category_id"`
	Category      *master.Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	BrandID       uint64           `gorm:"not null;index;column:brand_id" json:"brand_id"`
	Brand         *master.Brand    `gorm:"foreignKey:BrandID" json:"brand,omitempty"`
	UnitID        uint64           `gorm:"not null;index;column:unit_id" json:"unit_id"`
	Unit          *master.Unit     `gorm:"foreignKey:UnitID" json:"unit,omitempty"`
	TaxID         *uint64          `gorm:"index;column:tax_id" json:"tax_id,omitempty"`
	Tax           *master.Tax      `gorm:"foreignKey:TaxID" json:"tax,omitempty"`
	Name          string           `gorm:"size:255;not null;column:name" json:"name"`
	SKU           string           `gorm:"size:100;uniqueIndex;not null;column:sku" json:"sku"`
	Barcode       string           `gorm:"size:100;column:barcode;index" json:"barcode"`
	PurchasePrice float64          `gorm:"type:decimal(15,4);not null;column:purchase_price" json:"purchase_price"`
	SalesPrice    float64          `gorm:"type:decimal(15,4);not null;column:sales_price" json:"sales_price"`
	Status        string           `gorm:"size:50;default:'active';column:status;index" json:"status"`
}

// Stock quantity tracker per product and warehouse (Rule 46)
type Stock struct {
	auth.BaseEntity
	ProductID   uint64            `gorm:"not null;uniqueIndex:idx_prod_wh;column:product_id" json:"product_id"`
	Product     *Product          `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	WarehouseID uint64            `gorm:"not null;uniqueIndex:idx_prod_wh;column:warehouse_id" json:"warehouse_id"`
	Warehouse   *master.Warehouse `gorm:"foreignKey:WarehouseID" json:"warehouse,omitempty"`
	Quantity    float64           `gorm:"type:decimal(15,4);not null;default:0.0;column:quantity" json:"quantity"`
}

// StockAdjustment document (Rule 46)
type StockAdjustment struct {
	auth.BaseEntity
	WarehouseID      uint64                 `gorm:"not null;index;column:warehouse_id" json:"warehouse_id"`
	Warehouse        *master.Warehouse      `gorm:"foreignKey:WarehouseID" json:"warehouse,omitempty"`
	AdjustmentNumber string                 `gorm:"size:100;uniqueIndex;not null;column:adjustment_number" json:"adjustment_number"`
	AdjustmentDate   time.Time              `gorm:"column:adjustment_date;index" json:"adjustment_date"`
	Notes            string                 `gorm:"type:text;column:notes" json:"notes"`
	Status           string                 `gorm:"size:50;default:'draft';column:status;index" json:"status"` // draft, approved
	Items            []*StockAdjustmentItem `gorm:"foreignKey:StockAdjustmentID" json:"items,omitempty"`
}

// StockAdjustmentItem details (Rule 46)
type StockAdjustmentItem struct {
	auth.BaseEntity
	StockAdjustmentID uint64    `gorm:"not null;index;column:stock_adjustment_id" json:"stock_adjustment_id"`
	ProductID         uint64    `gorm:"not null;index;column:product_id" json:"product_id"`
	Product           *Product  `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	QuantityBefore    float64   `gorm:"type:decimal(15,4);not null;column:quantity_before" json:"quantity_before"`
	QuantityAdjusted  float64   `gorm:"type:decimal(15,4);not null;column:quantity_adjusted" json:"quantity_adjusted"`
	QuantityAfter     float64   `gorm:"type:decimal(15,4);not null;column:quantity_after" json:"quantity_after"`
	Type              string    `gorm:"size:20;not null;column:type" json:"type"` // in (addition), out (reduction)
}

// StockTransfer between warehouses (Rule 46)
type StockTransfer struct {
	auth.BaseEntity
	SourceWarehouseID      uint64               `gorm:"not null;index;column:source_warehouse_id" json:"source_warehouse_id"`
	SourceWarehouse        *master.Warehouse    `gorm:"foreignKey:SourceWarehouseID" json:"source_warehouse,omitempty"`
	DestinationWarehouseID uint64               `gorm:"not null;index;column:destination_warehouse_id" json:"destination_warehouse_id"`
	DestinationWarehouse   *master.Warehouse    `gorm:"foreignKey:DestinationWarehouseID" json:"destination_warehouse,omitempty"`
	TransferNumber         string               `gorm:"size:100;uniqueIndex;not null;column:transfer_number" json:"transfer_number"`
	TransferDate           time.Time            `gorm:"column:transfer_date;index" json:"transfer_date"`
	Status                 string               `gorm:"size:50;default:'draft';column:status;index" json:"status"` // draft, shipped, received
	Items                  []*StockTransferItem `gorm:"foreignKey:StockTransferID" json:"items,omitempty"`
}

// StockTransferItem details (Rule 46)
type StockTransferItem struct {
	auth.BaseEntity
	StockTransferID uint64   `gorm:"not null;index;column:stock_transfer_id" json:"stock_transfer_id"`
	ProductID       uint64   `gorm:"not null;index;column:product_id" json:"product_id"`
	Product         *Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Quantity        float64  `gorm:"type:decimal(15,4);not null;column:quantity" json:"quantity"`
}

// StockMovement ledger for audit trail (Rule 46)
type StockMovement struct {
	auth.BaseEntity
	ProductID     uint64            `gorm:"not null;index;column:product_id" json:"product_id"`
	Product       *Product          `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	WarehouseID   uint64            `gorm:"not null;index;column:warehouse_id" json:"warehouse_id"`
	Warehouse     *master.Warehouse `gorm:"foreignKey:WarehouseID" json:"warehouse,omitempty"`
	ReferenceType string            `gorm:"size:100;not null;column:reference_type;index" json:"reference_type"` // adjustment, transfer, sales, purchase
	ReferenceID   uint64            `gorm:"not null;index;column:reference_id" json:"reference_id"`
	Quantity      float64           `gorm:"type:decimal(15,4);not null;column:quantity" json:"quantity"` // positive for in, negative for out
	Balance       float64           `gorm:"type:decimal(15,4);not null;column:balance" json:"balance"`   // running balance after movement
	MovementDate  time.Time         `gorm:"column:movement_date;index" json:"movement_date"`
}
