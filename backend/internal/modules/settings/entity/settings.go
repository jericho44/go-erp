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
