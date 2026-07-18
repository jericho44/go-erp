package entity

import (
	"time"

	auth "go-boilerplate/internal/modules/auth/entity"
	inventory "go-boilerplate/internal/modules/inventory/entity"
	master "go-boilerplate/internal/modules/master/entity"
)

// PurchaseRequest document (Rule 46)
type PurchaseRequest struct {
	auth.BaseEntity
	RequestNumber string                 `gorm:"size:100;uniqueIndex;not null;column:request_number" json:"request_number"`
	RequestDate   time.Time              `gorm:"column:request_date;index" json:"request_date"`
	RequiredDate  time.Time              `gorm:"column:required_date" json:"required_date"`
	Notes         string                 `gorm:"type:text;column:notes" json:"notes"`
	Status        string                 `gorm:"size:50;default:'draft';column:status;index" json:"status"` // draft, pending, approved, rejected
	Items         []*PurchaseRequestItem `gorm:"foreignKey:PurchaseRequestID" json:"items,omitempty"`
}

// PurchaseRequestItem details (Rule 46)
type PurchaseRequestItem struct {
	auth.BaseEntity
	PurchaseRequestID uint64             `gorm:"not null;index;column:purchase_request_id" json:"purchase_request_id"`
	ProductID         uint64             `gorm:"not null;index;column:product_id" json:"product_id"`
	Product           *inventory.Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Quantity          float64            `gorm:"type:decimal(15,4);not null;column:quantity" json:"quantity"`
}

// PurchaseOrder document (Rule 46)
type PurchaseOrder struct {
	auth.BaseEntity
	SupplierID        uint64               `gorm:"not null;index;column:supplier_id" json:"supplier_id"`
	Supplier          *master.Supplier     `gorm:"foreignKey:SupplierID" json:"supplier,omitempty"`
	PurchaseRequestID *uint64              `gorm:"index;column:purchase_request_id" json:"purchase_request_id,omitempty"`
	PurchaseRequest   *PurchaseRequest     `gorm:"foreignKey:PurchaseRequestID" json:"purchase_request,omitempty"`
	PONumber          string               `gorm:"size:100;uniqueIndex;not null;column:po_number" json:"po_number"`
	PODate            time.Time            `gorm:"column:po_date;index" json:"po_date"`
	Subtotal          float64              `gorm:"type:decimal(15,4);not null;column:subtotal" json:"subtotal"`
	TaxAmount         float64              `gorm:"type:decimal(15,4);not null;column:tax_amount" json:"tax_amount"`
	GrandTotal        float64              `gorm:"type:decimal(15,4);not null;column:grand_total" json:"grand_total"`
	Status            string               `gorm:"size:50;default:'draft';column:status;index" json:"status"` // draft, ordered, completed
	Items             []*PurchaseOrderItem `gorm:"foreignKey:PurchaseOrderID" json:"items,omitempty"`
}

// PurchaseOrderItem details (Rule 46)
type PurchaseOrderItem struct {
	auth.BaseEntity
	PurchaseOrderID uint64             `gorm:"not null;index;column:purchase_order_id" json:"purchase_order_id"`
	ProductID       uint64             `gorm:"not null;index;column:product_id" json:"product_id"`
	Product         *inventory.Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Quantity        float64            `gorm:"type:decimal(15,4);not null;column:quantity" json:"quantity"`
	Price           float64            `gorm:"type:decimal(15,4);not null;column:price" json:"price"`
	TaxID           *uint64            `gorm:"index;column:tax_id" json:"tax_id,omitempty"`
	Tax             *master.Tax        `gorm:"foreignKey:TaxID" json:"tax,omitempty"`
	TaxAmount       float64            `gorm:"type:decimal(15,4);not null;default:0.0;column:tax_amount" json:"tax_amount"`
	Total           float64            `gorm:"type:decimal(15,4);not null;column:total" json:"total"`
}

// GoodsReceipt document for received stock (Rule 46)
type GoodsReceipt struct {
	auth.BaseEntity
	PurchaseOrderID uint64              `gorm:"not null;index;column:purchase_order_id" json:"purchase_order_id"`
	PurchaseOrder   *PurchaseOrder      `gorm:"foreignKey:PurchaseOrderID" json:"purchase_order,omitempty"`
	ReceiptNumber   string              `gorm:"size:100;uniqueIndex;not null;column:receipt_number" json:"receipt_number"`
	ReceiptDate     time.Time           `gorm:"column:receipt_date;index" json:"receipt_date"`
	Status          string              `gorm:"size:50;default:'received';column:status;index" json:"status"` // received, cancelled
	Items           []*GoodsReceiptItem `gorm:"foreignKey:GoodsReceiptID" json:"items,omitempty"`
}

// GoodsReceiptItem details (Rule 46)
type GoodsReceiptItem struct {
	auth.BaseEntity
	GoodsReceiptID   uint64             `gorm:"not null;index;column:goods_receipt_id" json:"goods_receipt_id"`
	ProductID        uint64             `gorm:"not null;index;column:product_id" json:"product_id"`
	Product          *inventory.Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	QuantityOrdered  float64            `gorm:"type:decimal(15,4);not null;column:quantity_ordered" json:"quantity_ordered"`
	QuantityReceived float64            `gorm:"type:decimal(15,4);not null;column:quantity_received" json:"quantity_received"`
}

// PurchaseInvoice document (Rule 46)
type PurchaseInvoice struct {
	auth.BaseEntity
	PurchaseOrderID uint64         `gorm:"not null;index;column:purchase_order_id" json:"purchase_order_id"`
	PurchaseOrder   *PurchaseOrder `gorm:"foreignKey:PurchaseOrderID" json:"purchase_order,omitempty"`
	InvoiceNumber   string         `gorm:"size:100;uniqueIndex;not null;column:invoice_number" json:"invoice_number"`
	InvoiceDate     time.Time      `gorm:"column:invoice_date;index" json:"invoice_date"`
	DueDate         time.Time      `gorm:"column:due_date" json:"due_date"`
	Subtotal        float64        `gorm:"type:decimal(15,4);not null;column:subtotal" json:"subtotal"`
	TaxAmount       float64        `gorm:"type:decimal(15,4);not null;column:tax_amount" json:"tax_amount"`
	GrandTotal      float64        `gorm:"type:decimal(15,4);not null;column:grand_total" json:"grand_total"`
	Status          string         `gorm:"size:50;default:'unpaid';column:status;index" json:"status"` // unpaid, paid, overdue
}
