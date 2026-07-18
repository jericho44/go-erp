package dto

import (
	"time"

	inventoryDto "go-boilerplate/internal/modules/inventory/dto"
	masterDto "go-boilerplate/internal/modules/master/dto"
)

// Purchase Request DTOs
type PRItemRequest struct {
	ProductUUID string  `json:"product_uuid" binding:"required,uuid_custom"`
	Quantity    float64 `json:"quantity" binding:"required,gt=0"`
}

type CreatePRRequest struct {
	RequiredDate time.Time       `json:"required_date" binding:"required"`
	Notes        string          `json:"notes"`
	Items        []PRItemRequest `json:"items" binding:"required,dive"`
}

type PRItemResponse struct {
	Product  inventoryDto.ProductResponse `json:"product"`
	Quantity float64                      `json:"quantity"`
}

type PRResponse struct {
	UUID          string           `json:"uuid"`
	RequestNumber string           `json:"request_number"`
	RequestDate   time.Time        `json:"request_date"`
	RequiredDate  time.Time        `json:"required_date"`
	Notes         string           `json:"notes"`
	Status        string           `json:"status"`
	Items         []PRItemResponse `json:"items,omitempty"`
}

// Purchase Order DTOs
type POItemRequest struct {
	ProductUUID string  `json:"product_uuid" binding:"required,uuid_custom"`
	Quantity    float64 `json:"quantity" binding:"required,gt=0"`
	Price       float64 `json:"price" binding:"required,min=0"`
	TaxUUID     string  `json:"tax_uuid" binding:"omitempty,uuid_custom"`
}

type CreatePORequest struct {
	SupplierUUID        string          `json:"supplier_uuid" binding:"required,uuid_custom"`
	PurchaseRequestUUID string          `json:"purchase_request_uuid" binding:"omitempty,uuid_custom"`
	Notes               string          `json:"notes"`
	Items               []POItemRequest `json:"items" binding:"required,dive"`
}

type POItemResponse struct {
	Product   inventoryDto.ProductResponse `json:"product"`
	Quantity  float64                      `json:"quantity"`
	Price     float64                      `json:"price"`
	TaxAmount float64                      `json:"tax_amount"`
	Total     float64                      `json:"total"`
}

type POResponse struct {
	UUID          string           `json:"uuid"`
	PONumber      string           `json:"po_number"`
	PODate        time.Time        `json:"po_date"`
	Supplier      *masterDto.SupplierResponse `json:"supplier,omitempty"`
	Subtotal      float64          `json:"subtotal"`
	TaxAmount     float64          `json:"tax_amount"`
	GrandTotal    float64          `json:"grand_total"`
	Status        string           `json:"status"`
	Items         []POItemResponse `json:"items,omitempty"`
}

// Goods Receipt DTOs
type GRItemRequest struct {
	ProductUUID      string  `json:"product_uuid" binding:"required,uuid_custom"`
	QuantityReceived float64 `json:"quantity_received" binding:"required,gt=0"`
}

type CreateGRRequest struct {
	PurchaseOrderUUID string          `json:"purchase_order_uuid" binding:"required,uuid_custom"`
	WarehouseUUID     string          `json:"warehouse_uuid" binding:"required,uuid_custom"`
	Items             []GRItemRequest `json:"items" binding:"required,dive"`
}

type GRItemResponse struct {
	Product          inventoryDto.ProductResponse `json:"product"`
	QuantityOrdered  float64                      `json:"quantity_ordered"`
	QuantityReceived float64                      `json:"quantity_received"`
}

type GRResponse struct {
	UUID          string           `json:"uuid"`
	ReceiptNumber string           `json:"receipt_number"`
	ReceiptDate   time.Time        `json:"receipt_date"`
	PONumber      string           `json:"po_number"`
	Status        string           `json:"status"`
	Items         []GRItemResponse `json:"items,omitempty"`
}

// Purchase Invoice DTOs
type CreateInvoiceRequest struct {
	PurchaseOrderUUID string    `json:"purchase_order_uuid" binding:"required,uuid_custom"`
	InvoiceNumber     string    `json:"invoice_number" binding:"required,min=2,max=100"`
	InvoiceDate       time.Time `json:"invoice_date" binding:"required"`
	DueDate           time.Time `json:"due_date" binding:"required"`
}

type InvoiceResponse struct {
	UUID          string    `json:"uuid"`
	InvoiceNumber string    `json:"invoice_number"`
	InvoiceDate   time.Time `json:"invoice_date"`
	DueDate       time.Time `json:"due_date"`
	PONumber      string    `json:"po_number"`
	GrandTotal    float64   `json:"grand_total"`
	Status        string    `json:"status"`
}
