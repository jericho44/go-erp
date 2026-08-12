package entity

import (
	"time"

	auth "go-boilerplate/internal/modules/auth/entity"
	inventory "go-boilerplate/internal/modules/inventory/entity"
)

// BillOfMaterial (BOM) header — defines the recipe for producing a finished product
type BillOfMaterial struct {
	auth.BaseEntity
	ProductID     uint64             `gorm:"not null;index;column:product_id" json:"product_id"`
	Product       *inventory.Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Code          string             `gorm:"size:100;uniqueIndex;not null;column:code" json:"code"`
	Name          string             `gorm:"size:255;not null;column:name" json:"name"`
	YieldQuantity float64            `gorm:"type:decimal(15,4);not null;default:1.0;column:yield_quantity" json:"yield_quantity"` // how many units produced per run
	Description   string             `gorm:"type:text;column:description" json:"description"`
	Status        string             `gorm:"size:50;default:'active';column:status;index" json:"status"` // active, inactive
	Items         []*BOMItem         `gorm:"foreignKey:BOMID" json:"items,omitempty"`
}

// BOMItem — a single raw material line in a BOM
type BOMItem struct {
	auth.BaseEntity
	BOMID     uint64             `gorm:"not null;index;column:bom_id" json:"bom_id"`
	ProductID uint64             `gorm:"not null;index;column:product_id" json:"product_id"`
	Product   *inventory.Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Quantity  float64            `gorm:"type:decimal(15,4);not null;column:quantity" json:"quantity"`
}

// ProductionOrder (Work Order) header
type ProductionOrder struct {
	auth.BaseEntity
	BOMID           uint64            `gorm:"not null;index;column:bom_id" json:"bom_id"`
	BOM             *BillOfMaterial   `gorm:"foreignKey:BOMID" json:"bom,omitempty"`
	OrderNumber     string            `gorm:"size:100;uniqueIndex;not null;column:order_number" json:"order_number"`
	OrderDate       time.Time         `gorm:"column:order_date;index" json:"order_date"`
	PlannedQuantity float64           `gorm:"type:decimal(15,4);not null;column:planned_quantity" json:"planned_quantity"`
	ActualQuantity  float64           `gorm:"type:decimal(15,4);default:0;column:actual_quantity" json:"actual_quantity"`
	Status          string            `gorm:"size:50;default:'draft';column:status;index" json:"status"` // draft, in_progress, completed
	Notes           string            `gorm:"type:text;column:notes" json:"notes"`
	Items           []*ProductionItem `gorm:"foreignKey:ProductionOrderID" json:"items,omitempty"`
}

// ProductionItem — material consumption record for a production order
type ProductionItem struct {
	auth.BaseEntity
	ProductionOrderID uint64             `gorm:"not null;index;column:production_order_id" json:"production_order_id"`
	ProductID         uint64             `gorm:"not null;index;column:product_id" json:"product_id"`
	Product           *inventory.Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	PlannedQuantity   float64            `gorm:"type:decimal(15,4);not null;column:planned_quantity" json:"planned_quantity"`
	ActualQuantity    float64            `gorm:"type:decimal(15,4);default:0;column:actual_quantity" json:"actual_quantity"`
}
