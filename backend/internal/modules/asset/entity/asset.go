package entity

import (
	"time"

	auth "go-boilerplate/internal/modules/auth/entity"
)

// AssetCategory classifies fixed assets (Rule 46)
type AssetCategory struct {
	auth.BaseEntity
	Name               string `gorm:"size:255;not null;column:name" json:"name"`
	Code               string `gorm:"size:50;uniqueIndex;not null;column:code" json:"code"`
	DepreciationMethod string `gorm:"size:100;default:'straight_line';column:depreciation_method" json:"depreciation_method"` // straight_line
	UsefulLifeMonths   int    `gorm:"not null;column:useful_life_months" json:"useful_life_months"`
}

// Asset represents a fixed asset (Rule 46)
type Asset struct {
	auth.BaseEntity
	AssetCategoryID uint64         `gorm:"not null;index;column:asset_category_id" json:"asset_category_id"`
	AssetCategory   *AssetCategory `gorm:"foreignKey:AssetCategoryID" json:"asset_category,omitempty"`
	Code            string         `gorm:"size:50;uniqueIndex;not null;column:code" json:"code"`
	Name            string         `gorm:"size:255;not null;column:name" json:"name"`
	PurchaseDate    time.Time      `gorm:"column:purchase_date;index" json:"purchase_date"`
	PurchaseCost    float64        `gorm:"type:decimal(15,4);not null;column:purchase_cost" json:"purchase_cost"`
	ResidualValue   float64        `gorm:"type:decimal(15,4);not null;column:residual_value" json:"residual_value"`
	CurrentValue    float64        `gorm:"type:decimal(15,4);not null;column:current_value" json:"current_value"`
	Status          string         `gorm:"size:50;default:'active';column:status;index" json:"status"` // active, disposed
}

// AssetDepreciation history details (Rule 46)
type AssetDepreciation struct {
	auth.BaseEntity
	AssetID                  uint64    `gorm:"not null;index;column:asset_id" json:"asset_id"`
	Asset                    *Asset    `gorm:"foreignKey:AssetID" json:"asset,omitempty"`
	DepreciationDate         time.Time `gorm:"column:depreciation_date;index" json:"depreciation_date"`
	Amount                   float64   `gorm:"type:decimal(15,4);not null;column:amount" json:"amount"`
	AccumulatedDepreciation float64   `gorm:"type:decimal(15,4);not null;column:accumulated_depreciation" json:"accumulated_depreciation"`
}
