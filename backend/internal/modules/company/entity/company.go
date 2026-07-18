package entity

import (
	auth "go-boilerplate/internal/modules/auth/entity"
)

// Company profile configuration (Rule 46)
type Company struct {
	auth.BaseEntity
	Name     string `gorm:"size:255;not null;column:name" json:"name"`
	TaxID    string `gorm:"size:50;column:tax_id" json:"tax_id"`
	Email    string `gorm:"size:255;column:email" json:"email"`
	Phone    string `gorm:"size:50;column:phone" json:"phone"`
	Address  string `gorm:"type:text;column:address" json:"address"`
	LogoURL  string `gorm:"size:500;column:logo_url" json:"logo_url"`
	Status   string `gorm:"size:50;default:'active';column:status;index" json:"status"`
}

// Branch represents a corporate office location (Rule 46)
type Branch struct {
	auth.BaseEntity
	CompanyID uint64   `gorm:"not null;index;column:company_id" json:"company_id"`
	Company   *Company `gorm:"foreignKey:CompanyID" json:"company,omitempty"`
	Name      string   `gorm:"size:255;not null;column:name" json:"name"`
	Code      string   `gorm:"size:50;uniqueIndex;not null;column:code" json:"code"`
	Phone     string   `gorm:"size:50;column:phone" json:"phone"`
	Address   string   `gorm:"type:text;column:address" json:"address"`
	Status    string   `gorm:"size:50;default:'active';column:status;index" json:"status"`
}

// Department inside a branch (Rule 46)
type Department struct {
	auth.BaseEntity
	BranchID uint64  `gorm:"not null;index;column:branch_id" json:"branch_id"`
	Branch   *Branch `gorm:"foreignKey:BranchID" json:"branch,omitempty"`
	Name     string  `gorm:"size:255;not null;column:name" json:"name"`
	Code     string  `gorm:"size:50;not null;column:code;index" json:"code"`
	Status   string  `gorm:"size:50;default:'active';column:status;index" json:"status"`
}

// Position defines employee title/grade (Rule 46)
type Position struct {
	auth.BaseEntity
	DepartmentID uint64      `gorm:"not null;index;column:department_id" json:"department_id"`
	Department   *Department `gorm:"foreignKey:DepartmentID" json:"department,omitempty"`
	Name         string      `gorm:"size:255;not null;column:name" json:"name"`
	Code         string      `gorm:"size:50;not null;column:code;index" json:"code"`
	Grade        string      `gorm:"size:50;column:grade" json:"grade"`
	Status       string      `gorm:"size:50;default:'active';column:status;index" json:"status"`
}
