package dto

import (
	"time"

	masterDto "go-boilerplate/internal/modules/master/dto"
)

type ProductResponse struct {
	UUID          string                     `json:"uuid"`
	Name          string                     `json:"name"`
	SKU           string                     `json:"sku"`
	Barcode       string                     `json:"barcode"`
	PurchasePrice float64                    `json:"purchase_price"`
	SalesPrice    float64                    `json:"sales_price"`
	Category      *masterDto.CategoryResponse `json:"category,omitempty"`
	Brand         *masterDto.BrandResponse    `json:"brand,omitempty"`
	Unit          *masterDto.UnitResponse     `json:"unit,omitempty"`
	Tax           *masterDto.TaxResponse      `json:"tax,omitempty"`
	Status        string                     `json:"status"`
}

type CreateProductRequest struct {
	CategoryUUID  string  `json:"category_uuid" binding:"required,uuid_custom"`
	BrandUUID     string  `json:"brand_uuid" binding:"required,uuid_custom"`
	UnitUUID      string  `json:"unit_uuid" binding:"required,uuid_custom"`
	TaxUUID       string  `json:"tax_uuid" binding:"omitempty,uuid_custom"`
	Name          string  `json:"name" binding:"required,min=2,max=255"`
	SKU           string  `json:"sku" binding:"required,min=2,max=100"`
	Barcode       string  `json:"barcode" binding:"max=100"`
	PurchasePrice float64 `json:"purchase_price" binding:"required,min=0"`
	SalesPrice    float64 `json:"sales_price" binding:"required,min=0"`
	Status        string  `json:"status" binding:"omitempty,oneof=active inactive"`
}

// Stock
type StockResponse struct {
	Product   ProductResponse            `json:"product"`
	Warehouse masterDto.WarehouseResponse `json:"warehouse"`
	Quantity  float64                    `json:"quantity"`
}

// Stock Adjustment
type CreateAdjustmentRequest struct {
	WarehouseUUID string                      `json:"warehouse_uuid" binding:"required,uuid_custom"`
	Notes         string                      `json:"notes"`
	Items         []AdjustmentItemRequest     `json:"items" binding:"required,dive"`
}

type AdjustmentItemRequest struct {
	ProductUUID      string  `json:"product_uuid" binding:"required,uuid_custom"`
	QuantityAdjusted float64 `json:"quantity_adjusted" binding:"required"`
	Type             string  `json:"type" binding:"required,oneof=in out"`
}

type AdjustmentItemResponse struct {
	Product        ProductResponse `json:"product"`
	QuantityBefore float64         `json:"quantity_before"`
	QuantityAdjust float64         `json:"quantity_adjusted"`
	QuantityAfter  float64         `json:"quantity_after"`
	Type           string          `json:"type"`
}

type AdjustmentResponse struct {
	UUID             string                   `json:"uuid"`
	AdjustmentNumber string                   `json:"adjustment_number"`
	AdjustmentDate   time.Time                `json:"adjustment_date"`
	Notes            string                   `json:"notes"`
	Status           string                   `json:"status"`
	WarehouseName    string                   `json:"warehouse_name"`
	Items            []AdjustmentItemResponse `json:"items,omitempty"`
}

// Stock Transfer
type CreateTransferRequest struct {
	SourceWarehouseUUID      string                `json:"source_warehouse_uuid" binding:"required,uuid_custom"`
	DestinationWarehouseUUID string                `json:"destination_warehouse_uuid" binding:"required,uuid_custom"`
	Notes                    string                `json:"notes"`
	Items                    []TransferItemRequest `json:"items" binding:"required,dive"`
}

type TransferItemRequest struct {
	ProductUUID string  `json:"product_uuid" binding:"required,uuid_custom"`
	Quantity    float64 `json:"quantity" binding:"required,gt=0"`
}

type TransferItemResponse struct {
	Product  ProductResponse `json:"product"`
	Quantity float64         `json:"quantity"`
}

type TransferResponse struct {
	UUID                   string                 `json:"uuid"`
	TransferNumber         string                 `json:"transfer_number"`
	TransferDate           time.Time              `json:"transfer_date"`
	SourceWarehouseName    string                 `json:"source_warehouse_name"`
	DestinationWarehouseName string                 `json:"destination_warehouse_name"`
	Status                 string                 `json:"status"`
	Items                  []TransferItemResponse `json:"items,omitempty"`
}

// Stock Movement
type StockMovementResponse struct {
	ProductSKU    string    `json:"product_sku"`
	ProductName   string    `json:"product_name"`
	WarehouseName string    `json:"warehouse_name"`
	ReferenceType string    `json:"reference_type"`
	Quantity      float64   `json:"quantity"`
	Balance       float64   `json:"balance"`
	MovementDate  time.Time `json:"movement_date"`
}
