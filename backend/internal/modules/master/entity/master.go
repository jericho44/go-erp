package entity

import (
	auth "go-boilerplate/internal/modules/auth/entity"
	company "go-boilerplate/internal/modules/company/entity"
)

// Customer master data (Rule 46)
type Customer struct {
	auth.BaseEntity
	Name      string `gorm:"size:255;not null;column:name" json:"name"`
	Code      string `gorm:"size:50;uniqueIndex;not null;column:code" json:"code"`
	Email     string `gorm:"size:255;column:email" json:"email"`
	Phone     string `gorm:"size:50;column:phone" json:"phone"`
	Address   string `gorm:"type:text;column:address" json:"address"`
	TaxNumber string `gorm:"size:50;column:tax_number" json:"tax_number"`
	Status    string `gorm:"size:50;default:'active';column:status;index" json:"status"`
}

// Supplier master data (Rule 46)
type Supplier struct {
	auth.BaseEntity
	Name      string `gorm:"size:255;not null;column:name" json:"name"`
	Code      string `gorm:"size:50;uniqueIndex;not null;column:code" json:"code"`
	Email     string `gorm:"size:255;column:email" json:"email"`
	Phone     string `gorm:"size:50;column:phone" json:"phone"`
	Address   string `gorm:"type:text;column:address" json:"address"`
	TaxNumber string `gorm:"size:50;column:tax_number" json:"tax_number"`
	Status    string `gorm:"size:50;default:'active';column:status;index" json:"status"`
}

// Category for product classification (Rule 46)
type Category struct {
	auth.BaseEntity
	Name        string `gorm:"size:255;not null;column:name" json:"name"`
	Code        string `gorm:"size:50;uniqueIndex;not null;column:code" json:"code"`
	Description string `gorm:"type:text;column:description" json:"description"`
	Status      string `gorm:"size:50;default:'active';column:status;index" json:"status"`
}

// Brand for product classification (Rule 46)
type Brand struct {
	auth.BaseEntity
	Name        string `gorm:"size:255;not null;column:name" json:"name"`
	Code        string `gorm:"size:50;uniqueIndex;not null;column:code" json:"code"`
	Description string `gorm:"type:text;column:description" json:"description"`
	Status      string `gorm:"size:50;default:'active';column:status;index" json:"status"`
}

// Unit of Measurement (UOM) (Rule 46)
type Unit struct {
	auth.BaseEntity
	Name string `gorm:"size:255;not null;column:name" json:"name"`
	Code string `gorm:"size:50;uniqueIndex;not null;column:code" json:"code"`
}

// Warehouse for stock locations (Rule 46)
type Warehouse struct {
	auth.BaseEntity
	BranchID uint64          `gorm:"not null;index;column:branch_id" json:"branch_id"`
	Branch   *company.Branch `gorm:"foreignKey:BranchID" json:"branch,omitempty"`
	Name     string          `gorm:"size:255;not null;column:name" json:"name"`
	Code     string          `gorm:"size:50;uniqueIndex;not null;column:code" json:"code"`
	Address  string          `gorm:"type:text;column:address" json:"address"`
	Status   string          `gorm:"size:50;default:'active';column:status;index" json:"status"`
}

// Tax rates (Rule 46)
type Tax struct {
	auth.BaseEntity
	Name string  `gorm:"size:100;not null;column:name" json:"name"`
	Code string  `gorm:"size:50;uniqueIndex;not null;column:code" json:"code"`
	Rate float64 `gorm:"type:decimal(5,2);not null;column:rate" json:"rate"` // Rate in percentage e.g. 11.00
}

// Currency setup (Rule 46)
type Currency struct {
	auth.BaseEntity
	Name         string  `gorm:"size:100;not null;column:name" json:"name"`
	Code         string  `gorm:"size:10;uniqueIndex;not null;column:code" json:"code"` // e.g. USD, IDR
	Symbol       string  `gorm:"size:10;not null;column:symbol" json:"symbol"`        // e.g. $, Rp
	ExchangeRate float64 `gorm:"type:decimal(15,6);not null;default:1.0;column:exchange_rate" json:"exchange_rate"`
	IsDefault    bool    `gorm:"default:false;column:is_default" json:"is_default"`
}
