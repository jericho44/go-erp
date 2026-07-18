package dto

import "time"

// Category
type AssetCategoryResponse struct {
	UUID               string `json:"uuid"`
	Name               string `json:"name"`
	Code               string `json:"code"`
	DepreciationMethod string `json:"depreciation_method"`
	UsefulLifeMonths   int    `json:"useful_life_months"`
}

type CreateAssetCategoryRequest struct {
	Name               string `json:"name" binding:"required,min=2,max=255"`
	Code               string `json:"code" binding:"required,min=2,max=50"`
	DepreciationMethod string `json:"depreciation_method" binding:"required,oneof=straight_line"`
	UsefulLifeMonths   int    `json:"useful_life_months" binding:"required,gt=0"`
}

// Asset
type AssetResponse struct {
	UUID            string                `json:"uuid"`
	Category        AssetCategoryResponse `json:"category"`
	Code            string                `json:"code"`
	Name            string                `json:"name"`
	PurchaseDate    time.Time             `json:"purchase_date"`
	PurchaseCost    float64               `json:"purchase_cost"`
	ResidualValue   float64               `json:"residual_value"`
	CurrentValue    float64               `json:"current_value"`
	Status          string                `json:"status"`
}

type CreateAssetRequest struct {
	AssetCategoryUUID string    `json:"asset_category_uuid" binding:"required,uuid_custom"`
	Code              string    `json:"code" binding:"required,min=2,max=50"`
	Name              string    `json:"name" binding:"required,min=2,max=255"`
	PurchaseDate      time.Time `json:"purchase_date" binding:"required"`
	PurchaseCost      float64   `json:"purchase_cost" binding:"required,gt=0"`
	ResidualValue     float64   `json:"residual_value" binding:"required,min=0"`
}

type AssetDepreciationResponse struct {
	UUID             string    `json:"uuid"`
	DepreciationDate time.Time `json:"depreciation_date"`
	Amount           float64   `json:"amount"`
	Accumulated      float64   `json:"accumulated"`
}
