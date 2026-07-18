package dto

import (
	"time"

	inventoryDto "go-boilerplate/internal/modules/inventory/dto"
	masterDto "go-boilerplate/internal/modules/master/dto"
)

// Quotation
type SQItemRequest struct {
	ProductUUID string  `json:"product_uuid" binding:"required,uuid_custom"`
	Quantity    float64 `json:"quantity" binding:"required,gt=0"`
	Price       float64 `json:"price" binding:"required,min=0"`
}

type CreateSQRequest struct {
	CustomerUUID string          `json:"customer_uuid" binding:"required,uuid_custom"`
	ExpiryDate   time.Time       `json:"expiry_date" binding:"required"`
	Items        []SQItemRequest `json:"items" binding:"required,dive"`
}

type SQItemResponse struct {
	Product  inventoryDto.ProductResponse `json:"product"`
	Quantity float64                      `json:"quantity"`
	Price     float64                      `json:"price"`
	Total     float64                      `json:"total"`
}

type SQResponse struct {
	UUID            string           `json:"uuid"`
	QuotationNumber string           `json:"quotation_number"`
	QuotationDate   time.Time        `json:"quotation_date"`
	ExpiryDate      time.Time        `json:"expiry_date"`
	Customer        *masterDto.CustomerResponse `json:"customer,omitempty"`
	GrandTotal      float64          `json:"grand_total"`
	Status          string           `json:"status"`
	Items           []SQItemResponse `json:"items,omitempty"`
}

// Order
type SOItemRequest struct {
	ProductUUID string  `json:"product_uuid" binding:"required,uuid_custom"`
	Quantity    float64 `json:"quantity" binding:"required,gt=0"`
	Price       float64 `json:"price" binding:"required,min=0"`
}

type CreateSORequest struct {
	CustomerUUID       string          `json:"customer_uuid" binding:"required,uuid_custom"`
	SalesQuotationUUID string          `json:"sales_quotation_uuid" binding:"omitempty,uuid_custom"`
	Items              []SOItemRequest `json:"items" binding:"required,dive"`
}

type SOItemResponse struct {
	Product  inventoryDto.ProductResponse `json:"product"`
	Quantity float64                      `json:"quantity"`
	Price     float64                      `json:"price"`
	Total     float64                      `json:"total"`
}

type SOResponse struct {
	UUID       string           `json:"uuid"`
	SONumber   string           `json:"so_number"`
	SODate     time.Time        `json:"so_date"`
	Customer   *masterDto.CustomerResponse `json:"customer,omitempty"`
	GrandTotal float64          `json:"grand_total"`
	Status     string           `json:"status"`
	Items      []SOItemResponse `json:"items,omitempty"`
}

// Delivery Order
type DOItemRequest struct {
	ProductUUID     string  `json:"product_uuid" binding:"required,uuid_custom"`
	QuantityShipped float64 `json:"quantity_shipped" binding:"required,gt=0"`
}

type CreateDORequest struct {
	SalesOrderUUID string          `json:"sales_order_uuid" binding:"required,uuid_custom"`
	WarehouseUUID  string          `json:"warehouse_uuid" binding:"required,uuid_custom"`
	Items          []DOItemRequest `json:"items" binding:"required,dive"`
}

type DOItemResponse struct {
	Product         inventoryDto.ProductResponse `json:"product"`
	QuantityShipped float64                      `json:"quantity_shipped"`
}

type DOResponse struct {
	UUID           string           `json:"uuid"`
	DeliveryNumber string           `json:"delivery_number"`
	DeliveryDate   time.Time        `json:"delivery_date"`
	SONumber       string           `json:"so_number"`
	Status         string           `json:"status"`
	Items          []DOItemResponse `json:"items,omitempty"`
}

// Invoice
type CreateSalesInvoiceRequest struct {
	SalesOrderUUID string    `json:"sales_order_uuid" binding:"required,uuid_custom"`
	InvoiceNumber  string    `json:"invoice_number" binding:"required,min=2,max=100"`
	InvoiceDate    time.Time `json:"invoice_date" binding:"required"`
	DueDate        time.Time `json:"due_date" binding:"required"`
}

type SalesInvoiceResponse struct {
	UUID          string    `json:"uuid"`
	InvoiceNumber string    `json:"invoice_number"`
	InvoiceDate   time.Time `json:"invoice_date"`
	DueDate       time.Time `json:"due_date"`
	SONumber      string    `json:"so_number"`
	GrandTotal    float64   `json:"grand_total"`
	Status        string    `json:"status"`
}
