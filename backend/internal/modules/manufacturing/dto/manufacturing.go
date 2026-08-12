package dto

import "time"

// --- BOM ---

type BOMItemRequest struct {
	ProductUUID string  `json:"product_uuid" binding:"required"`
	Quantity    float64 `json:"quantity" binding:"required,gt=0"`
}

type CreateBOMRequest struct {
	ProductUUID   string         `json:"product_uuid" binding:"required"`
	Code          string         `json:"code" binding:"required,min=2,max=100"`
	Name          string         `json:"name" binding:"required,min=2,max=255"`
	YieldQuantity float64        `json:"yield_quantity" binding:"required,gt=0"`
	Description   string         `json:"description"`
	Items         []BOMItemRequest `json:"items" binding:"required,min=1,dive"`
}

type BOMItemResponse struct {
	UUID        string  `json:"uuid"`
	ProductUUID string  `json:"product_uuid"`
	ProductName string  `json:"product_name"`
	ProductSKU  string  `json:"product_sku"`
	Quantity    float64 `json:"quantity"`
}

type BOMResponse struct {
	UUID          string          `json:"uuid"`
	ProductUUID   string          `json:"product_uuid"`
	ProductName   string          `json:"product_name"`
	Code          string          `json:"code"`
	Name          string          `json:"name"`
	YieldQuantity float64         `json:"yield_quantity"`
	Description   string          `json:"description"`
	Status        string          `json:"status"`
	Items         []BOMItemResponse `json:"items,omitempty"`
}

// --- Production Order ---

type CreateProductionOrderRequest struct {
	BOMUUID         string    `json:"bom_uuid" binding:"required"`
	PlannedQuantity float64   `json:"planned_quantity" binding:"required,gt=0"`
	OrderDate       time.Time `json:"order_date" binding:"required"`
	Notes           string    `json:"notes"`
}

type ProductionItemResponse struct {
	UUID            string  `json:"uuid"`
	ProductUUID     string  `json:"product_uuid"`
	ProductName     string  `json:"product_name"`
	ProductSKU      string  `json:"product_sku"`
	PlannedQuantity float64 `json:"planned_quantity"`
	ActualQuantity  float64 `json:"actual_quantity"`
}

type ProductionOrderResponse struct {
	UUID            string                  `json:"uuid"`
	OrderNumber     string                  `json:"order_number"`
	BOMUUID         string                  `json:"bom_uuid"`
	BOMName         string                  `json:"bom_name"`
	ProductUUID     string                  `json:"product_uuid"`
	ProductName     string                  `json:"product_name"`
	OrderDate       time.Time               `json:"order_date"`
	PlannedQuantity float64                 `json:"planned_quantity"`
	ActualQuantity  float64                 `json:"actual_quantity"`
	Status          string                  `json:"status"`
	Notes           string                  `json:"notes"`
	Items           []ProductionItemResponse `json:"items,omitempty"`
}

// ExecuteProductionRequest — execute production, optionally override quantities
type ExecuteProductionRequest struct {
	WarehouseUUID string  `json:"warehouse_uuid" binding:"required"` // warehouse to deduct materials from & add to
	ActualQuantity float64 `json:"actual_quantity" binding:"required,gt=0"` // actual qty of finished goods produced
}
