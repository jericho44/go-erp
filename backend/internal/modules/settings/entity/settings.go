package entity

import (
	auth "go-boilerplate/internal/modules/auth/entity"
)

// NumberingSequence defines prefixes and structures for automatic code sequences (Rule 46)
type NumberingSequence struct {
	auth.BaseEntity
	Module       string `gorm:"size:100;uniqueIndex;not null;column:module" json:"module"` // e.g. "sales_order", "purchase_order"
	Prefix       string `gorm:"size:50;not null;column:prefix" json:"prefix"`              // e.g. "SO", "PO"
	Format       string `gorm:"size:100;not null;column:format" json:"format"`             // e.g. "SO/{YYYY}/{MM}/{SEQ}"
	NextSequence int    `gorm:"not null;default:1;column:next_sequence" json:"next_sequence"`
}

// CompanyProfile stores the main company information
type CompanyProfile struct {
	auth.BaseEntity
	Name             string `gorm:"size:255;not null;column:name" json:"name"`
	LegalName        string `gorm:"size:255;column:legal_name" json:"legal_name"`
	TaxNumber        string `gorm:"size:100;column:tax_number" json:"tax_number"`
	Address          string `gorm:"type:text;column:address" json:"address"`
	Phone            string `gorm:"size:50;column:phone" json:"phone"`
	Email            string `gorm:"size:255;column:email" json:"email"`
	Website          string `gorm:"size:255;column:website" json:"website"`
	FiscalYearStart  int    `gorm:"not null;default:1;column:fiscal_year_start" json:"fiscal_year_start"` // 1-12 (month)
	BaseCurrency     string `gorm:"size:10;default:'IDR';column:base_currency" json:"base_currency"`
	LogoURL          string `gorm:"size:500;column:logo_url" json:"logo_url"`
}

// SystemConfig stores key-value configuration pairs grouped by domain
type SystemConfig struct {
	auth.BaseEntity
	Key   string `gorm:"size:100;uniqueIndex;not null;column:key" json:"key"`
	Value string `gorm:"type:text;column:value" json:"value"`
	Group string `gorm:"size:50;not null;column:group;index" json:"group"` // "finance", "inventory", "hr"
	Label string `gorm:"size:255;column:label" json:"label"`
}

