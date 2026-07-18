package entity

import (
	"time"

	auth "go-boilerplate/internal/modules/auth/entity"
	company "go-boilerplate/internal/modules/company/entity"
)

// EmployeeProfile links a user to employee details (Rule 46)
type EmployeeProfile struct {
	auth.BaseEntity
	UserID         *uint64           `gorm:"index;column:user_id" json:"user_id,omitempty"`
	User           *auth.User        `gorm:"foreignKey:UserID" json:"user,omitempty"`
	PositionID     uint64            `gorm:"not null;index;column:position_id" json:"position_id"`
	Position       *company.Position `gorm:"foreignKey:PositionID" json:"position,omitempty"`
	EmployeeNumber string            `gorm:"size:100;uniqueIndex;not null;column:employee_number" json:"employee_number"`
	FirstName      string            `gorm:"size:100;not null;column:first_name" json:"first_name"`
	LastName       string            `gorm:"size:100;column:last_name" json:"last_name"`
	Gender         string            `gorm:"size:20;column:gender" json:"gender"`
	BirthDate      *time.Time        `gorm:"column:birth_date" json:"birth_date"`
	JoinDate       time.Time         `gorm:"column:join_date" json:"join_date"`
	Status         string            `gorm:"size:50;default:'active';column:status;index" json:"status"`
}

// EmployeeContract tracks employment terms (Rule 46)
type EmployeeContract struct {
	auth.BaseEntity
	EmployeeProfileID uint64           `gorm:"not null;index;column:employee_profile_id" json:"employee_profile_id"`
	EmployeeProfile   *EmployeeProfile `gorm:"foreignKey:EmployeeProfileID" json:"employee_profile,omitempty"`
	ContractNumber    string           `gorm:"size:100;uniqueIndex;not null;column:contract_number" json:"contract_number"`
	StartDate         time.Time        `gorm:"column:start_date" json:"start_date"`
	EndDate           time.Time        `gorm:"column:end_date" json:"end_date"`
	Type              string           `gorm:"size:50;column:type" json:"type"` // e.g. permanent, contract
	Status            string           `gorm:"size:50;default:'active';column:status;index" json:"status"`
}

// EmployeeEducation record (Rule 46)
type EmployeeEducation struct {
	auth.BaseEntity
	EmployeeProfileID uint64           `gorm:"not null;index;column:employee_profile_id" json:"employee_profile_id"`
	EmployeeProfile   *EmployeeProfile `gorm:"foreignKey:EmployeeProfileID" json:"employee_profile,omitempty"`
	Institution       string           `gorm:"size:255;not null;column:institution" json:"institution"`
	Degree            string           `gorm:"size:100;not null;column:degree" json:"degree"`
	Major             string           `gorm:"size:100;column:major" json:"major"`
	StartYear         int              `gorm:"column:start_year" json:"start_year"`
	EndYear           int              `gorm:"column:end_year" json:"end_year"`
}

// EmployeeExperience record (Rule 46)
type EmployeeExperience struct {
	auth.BaseEntity
	EmployeeProfileID uint64           `gorm:"not null;index;column:employee_profile_id" json:"employee_profile_id"`
	EmployeeProfile   *EmployeeProfile `gorm:"foreignKey:EmployeeProfileID" json:"employee_profile,omitempty"`
	CompanyName       string           `gorm:"size:255;not null;column:company_name" json:"company_name"`
	Position          string           `gorm:"size:255;not null;column:position" json:"position"`
	StartDate         time.Time        `gorm:"column:start_date" json:"start_date"`
	EndDate           time.Time        `gorm:"column:end_date" json:"end_date"`
	Description       string           `gorm:"type:text;column:description" json:"description"`
}

// EmployeeFamily relations (Rule 46)
type EmployeeFamily struct {
	auth.BaseEntity
	EmployeeProfileID uint64           `gorm:"not null;index;column:employee_profile_id" json:"employee_profile_id"`
	EmployeeProfile   *EmployeeProfile `gorm:"foreignKey:EmployeeProfileID" json:"employee_profile,omitempty"`
	Name              string           `gorm:"size:255;not null;column:name" json:"name"`
	Relationship      string           `gorm:"size:100;not null;column:relationship" json:"relationship"` // spouse, child, parent
	Gender            string           `gorm:"size:20;column:gender" json:"gender"`
	BirthDate         *time.Time       `gorm:"column:birth_date" json:"birth_date"`
}

// EmployeeDocument uploads (Rule 46)
type EmployeeDocument struct {
	auth.BaseEntity
	EmployeeProfileID uint64           `gorm:"not null;index;column:employee_profile_id" json:"employee_profile_id"`
	EmployeeProfile   *EmployeeProfile `gorm:"foreignKey:EmployeeProfileID" json:"employee_profile,omitempty"`
	DocumentType      string           `gorm:"size:100;not null;column:document_type" json:"document_type"` // ID card, resume, certificate
	DocumentName      string           `gorm:"size:255;not null;column:document_name" json:"document_name"`
	FileURL           string           `gorm:"size:500;not null;column:file_url" json:"file_url"`
}
