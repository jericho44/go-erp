package entity

import (
	auth "go-boilerplate/internal/modules/auth/entity"
)

// Example represents a generic domain model for demonstration (Rule 46)
type Example struct {
	auth.BaseEntity
	Title       string `gorm:"size:255;not null;column:title" json:"title"`
	Description string `gorm:"type:text;column:description" json:"description"`
	Status      string `gorm:"size:50;default:'active';column:status;index" json:"status"`
}
