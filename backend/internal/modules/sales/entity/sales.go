package entity

import (
	"time"

	auth "go-boilerplate/internal/modules/auth/entity"
	inventory "go-boilerplate/internal/modules/inventory/entity"
	master "go-boilerplate/internal/modules/master/entity"
)

// SalesQuotation document (Rule 46)
type SalesQuotation struct {
	auth.BaseEntity
	CustomerID      uint64                 `gorm:"not null;index;column:customer_id" json:"customer_id"`
	Customer        *master.Customer       `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
	QuotationNumber string                 `gorm:"size:100;uniqueIndex;not null;column:quotation_number" json:"quotation_number"`
	QuotationDate   time.Time              `gorm:"column:quotation_date;index" json:"quotation_date"`
	ExpiryDate      time.Time              `gorm:"column:expiry_date" json:"expiry_date"`
	GrandTotal      float64                `gorm:"type:decimal(15,4);not null;column:grand_total" json:"grand_total"`
	Status          string                 `gorm:"size:50;default:'draft';column:status;index" json:"status"` // draft, sent, accepted, rejected
	Items           []*SalesQuotationItem  `gorm:"foreignKey:SalesQuotationID" json:"items,omitempty"`
}

// SalesQuotationItem details (Rule 46)
type SalesQuotationItem struct {
	auth.BaseEntity
	SalesQuotationID uint64             `gorm:"not null;index;column:sales_quotation_id" json:"sales_quotation_id"`
	ProductID        uint64             `gorm:"not null;index;column:product_id" json:"product_id"`
	Product          *inventory.Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Quantity         float64            `gorm:"type:decimal(15,4);not null;column:quantity" json:"quantity"`
	Price            float64            `gorm:"type:decimal(15,4);not null;column:price" json:"price"`
	Total            float64            `gorm:"type:decimal(15,4);not null;column:total" json:"total"`
}

// SalesOrder document (Rule 46)
type SalesOrder struct {
	auth.BaseEntity
	CustomerID       uint64             `gorm:"not null;index;column:customer_id" json:"customer_id"`
	Customer         *master.Customer   `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
	SalesQuotationID *uint64            `gorm:"index;column:sales_quotation_id" json:"sales_quotation_id,omitempty"`
	SalesQuotation   *SalesQuotation    `gorm:"foreignKey:SalesQuotationID" json:"sales_quotation,omitempty"`
	SONumber         string             `gorm:"size:100;uniqueIndex;not null;column:so_number" json:"so_number"`
	SODate           time.Time          `gorm:"column:so_date;index" json:"so_date"`
	GrandTotal       float64            `gorm:"type:decimal(15,4);not null;column:grand_total" json:"grand_total"`
	Status           string             `gorm:"size:50;default:'draft';column:status;index" json:"status"` // draft, confirmed, completed
	Items            []*SalesOrderItem  `gorm:"foreignKey:SalesOrderID" json:"items,omitempty"`
}

// SalesOrderItem details (Rule 46)
type SalesOrderItem struct {
	auth.BaseEntity
	SalesOrderID uint64             `gorm:"not null;index;column:sales_order_id" json:"sales_order_id"`
	ProductID    uint64             `gorm:"not null;index;column:product_id" json:"product_id"`
	Product      *inventory.Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Quantity     float64            `gorm:"type:decimal(15,4);not null;column:quantity" json:"quantity"`
	Price        float64            `gorm:"type:decimal(15,4);not null;column:price" json:"price"`
	Total        float64            `gorm:"type:decimal(15,4);not null;column:total" json:"total"`
}

// DeliveryOrder document (Rule 46)
type DeliveryOrder struct {
	auth.BaseEntity
	SalesOrderID   uint64               `gorm:"not null;index;column:sales_order_id" json:"sales_order_id"`
	SalesOrder     *SalesOrder          `gorm:"foreignKey:SalesOrderID" json:"sales_order,omitempty"`
	DeliveryNumber string               `gorm:"size:100;uniqueIndex;not null;column:delivery_number" json:"delivery_number"`
	DeliveryDate   time.Time            `gorm:"column:delivery_date;index" json:"delivery_date"`
	Status         string               `gorm:"size:50;default:'shipped';column:status;index" json:"status"` // shipped, delivered
	Items          []*DeliveryOrderItem `gorm:"foreignKey:DeliveryOrderID" json:"items,omitempty"`
}

// DeliveryOrderItem details (Rule 46)
type DeliveryOrderItem struct {
	auth.BaseEntity
	DeliveryOrderID uint64             `gorm:"not null;index;column:delivery_order_id" json:"delivery_order_id"`
	ProductID       uint64             `gorm:"not null;index;column:product_id" json:"product_id"`
	Product         *inventory.Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	QuantityShipped float64            `gorm:"type:decimal(15,4);not null;column:quantity_shipped" json:"quantity_shipped"`
}

// SalesInvoice document (Rule 46)
type SalesInvoice struct {
	auth.BaseEntity
	SalesOrderID  uint64      `gorm:"not null;index;column:sales_order_id" json:"sales_order_id"`
	SalesOrder    *SalesOrder `gorm:"foreignKey:SalesOrderID" json:"sales_order,omitempty"`
	InvoiceNumber string      `gorm:"size:100;uniqueIndex;not null;column:invoice_number" json:"invoice_number"`
	InvoiceDate   time.Time   `gorm:"column:invoice_date;index" json:"invoice_date"`
	DueDate       time.Time   `gorm:"column:due_date" json:"due_date"`
	GrandTotal    float64     `gorm:"type:decimal(15,4);not null;column:grand_total" json:"grand_total"`
	Status        string      `gorm:"size:50;default:'unpaid';column:status;index" json:"status"` // unpaid, paid, overdue
}
