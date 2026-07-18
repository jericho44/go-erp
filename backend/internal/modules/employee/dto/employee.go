package dto

import (
	"time"

	companyDto "go-boilerplate/internal/modules/company/dto"
)

type EmployeeProfileResponse struct {
	UUID           string                      `json:"uuid"`
	EmployeeNumber string                      `json:"employee_number"`
	FirstName      string                      `json:"first_name"`
	LastName       string                      `json:"last_name"`
	Gender         string                      `json:"gender"`
	BirthDate      *time.Time                  `json:"birth_date"`
	JoinDate       time.Time                   `json:"join_date"`
	Status         string                      `json:"status"`
	Position       *companyDto.PositionResponse `json:"position,omitempty"`
	CreatedAt      time.Time                   `json:"created_at"`
	UpdatedAt      time.Time                   `json:"updated_at"`
}

type CreateEmployeeProfileRequest struct {
	UserUUID       string     `json:"user_uuid" binding:"omitempty,uuid_custom"`
	PositionUUID   string     `json:"position_uuid" binding:"required,uuid_custom"`
	EmployeeNumber string     `json:"employee_number" binding:"required,min=2,max=100"`
	FirstName      string     `json:"first_name" binding:"required,min=2,max=100"`
	LastName       string     `json:"last_name" binding:"max=100"`
	Gender         string     `json:"gender" binding:"required,oneof=male female"`
	BirthDate      *time.Time `json:"birth_date" binding:"required"`
	JoinDate       time.Time  `json:"join_date" binding:"required"`
	Status         string     `json:"status" binding:"omitempty,oneof=active inactive"`
}

type UpdateEmployeeProfileRequest struct {
	PositionUUID   string     `json:"position_uuid" binding:"required,uuid_custom"`
	EmployeeNumber string     `json:"employee_number" binding:"required,min=2,max=100"`
	FirstName      string     `json:"first_name" binding:"required,min=2,max=100"`
	LastName       string     `json:"last_name" binding:"max=100"`
	Gender         string     `json:"gender" binding:"required,oneof=male female"`
	BirthDate      *time.Time `json:"birth_date" binding:"required"`
	JoinDate       time.Time  `json:"join_date" binding:"required"`
	Status         string     `json:"status" binding:"required,oneof=active inactive"`
}

// Contract DTOs
type CreateContractRequest struct {
	ContractNumber string    `json:"contract_number" binding:"required,min=2,max=100"`
	StartDate      time.Time `json:"start_date" binding:"required"`
	EndDate        time.Time `json:"end_date" binding:"required"`
	Type           string    `json:"type" binding:"required"` // permanent, contract
}

type ContractResponse struct {
	UUID           string    `json:"uuid"`
	ContractNumber string    `json:"contract_number"`
	StartDate      time.Time `json:"start_date"`
	EndDate        time.Time `json:"end_date"`
	Type           string    `json:"type"`
	Status         string    `json:"status"`
}

// Education DTOs
type CreateEducationRequest struct {
	Institution string `json:"institution" binding:"required,min=2,max=255"`
	Degree      string `json:"degree" binding:"required,min=2,max=100"`
	Major       string `json:"major" binding:"required,min=2,max=100"`
	StartYear   int    `json:"start_year" binding:"required"`
	EndYear     int    `json:"end_year" binding:"required"`
}

type EducationResponse struct {
	UUID        string `json:"uuid"`
	Institution string `json:"institution"`
	Degree      string `json:"degree"`
	Major       string `json:"major"`
	StartYear   int    `json:"start_year"`
	EndYear     int    `json:"end_year"`
}

// Experience DTOs
type CreateExperienceRequest struct {
	CompanyName string    `json:"company_name" binding:"required,min=2,max=255"`
	Position    string    `json:"position" binding:"required,min=2,max=255"`
	StartDate   time.Time `json:"start_date" binding:"required"`
	EndDate     time.Time `json:"end_date" binding:"required"`
	Description string    `json:"description"`
}

type ExperienceResponse struct {
	UUID        string    `json:"uuid"`
	CompanyName string    `json:"company_name"`
	Position    string    `json:"position"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	Description string    `json:"description"`
}

// Family DTOs
type CreateFamilyRequest struct {
	Name         string     `json:"name" binding:"required,min=2,max=255"`
	Relationship string     `json:"relationship" binding:"required,oneof=spouse child parent sibling"`
	Gender       string     `json:"gender" binding:"required,oneof=male female"`
	BirthDate    *time.Time `json:"birth_date"`
}

type FamilyResponse struct {
	UUID         string     `json:"uuid"`
	Name         string     `json:"name"`
	Relationship string     `json:"relationship"`
	Gender       string     `json:"gender"`
	BirthDate    *time.Time `json:"birth_date"`
}

// Document DTOs
type CreateDocumentRequest struct {
	DocumentType string `json:"document_type" binding:"required"`
	DocumentName string `json:"document_name" binding:"required,min=2,max=255"`
	FileURL      string `json:"file_url" binding:"required,url"`
}

type DocumentResponse struct {
	UUID         string `json:"uuid"`
	DocumentType string `json:"document_type"`
	DocumentName string `json:"document_name"`
	FileURL      string `json:"file_url"`
}
