package dto

import "time"

// Company DTOs
type CompanyResponse struct {
	UUID      string    `json:"uuid"`
	Name      string    `json:"name"`
	TaxID     string    `json:"tax_id"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Address   string    `json:"address"`
	LogoURL   string    `json:"logo_url"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UpdateCompanyRequest struct {
	Name    string `json:"name" binding:"required,min=3,max=255"`
	TaxID   string `json:"tax_id" binding:"max=50"`
	Email   string `json:"email" binding:"omitempty,email"`
	Phone   string `json:"phone" binding:"max=50"`
	Address string `json:"address"`
	LogoURL string `json:"logo_url" binding:"omitempty,url"`
}

// Branch DTOs
type CreateBranchRequest struct {
	Name    string `json:"name" binding:"required,min=3,max=255"`
	Code    string `json:"code" binding:"required,min=2,max=50"`
	Phone   string `json:"phone" binding:"max=50"`
	Address string `json:"address"`
	Status  string `json:"status" binding:"omitempty,oneof=active inactive"`
}

type UpdateBranchRequest struct {
	Name    string `json:"name" binding:"required,min=3,max=255"`
	Code    string `json:"code" binding:"required,min=2,max=50"`
	Phone   string `json:"phone" binding:"max=50"`
	Address string `json:"address"`
	Status  string `json:"status" binding:"required,oneof=active inactive"`
}

type BranchResponse struct {
	UUID      string    `json:"uuid"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	Phone     string    `json:"phone"`
	Address   string    `json:"address"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Department DTOs
type CreateDepartmentRequest struct {
	BranchUUID string `json:"branch_uuid" binding:"required,uuid_custom"`
	Name       string `json:"name" binding:"required,min=3,max=255"`
	Code       string `json:"code" binding:"required,min=2,max=50"`
	Status     string `json:"status" binding:"omitempty,oneof=active inactive"`
}

type UpdateDepartmentRequest struct {
	BranchUUID string `json:"branch_uuid" binding:"required,uuid_custom"`
	Name       string `json:"name" binding:"required,min=3,max=255"`
	Code       string `json:"code" binding:"required,min=2,max=50"`
	Status     string `json:"status" binding:"required,oneof=active inactive"`
}

type DepartmentResponse struct {
	UUID      string          `json:"uuid"`
	Branch    *BranchResponse `json:"branch,omitempty"`
	Name      string          `json:"name"`
	Code      string          `json:"code"`
	Status    string          `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// Position DTOs
type CreatePositionRequest struct {
	DepartmentUUID string `json:"department_uuid" binding:"required,uuid_custom"`
	Name           string `json:"name" binding:"required,min=3,max=255"`
	Code           string `json:"code" binding:"required,min=2,max=50"`
	Grade          string `json:"grade" binding:"max=50"`
	Status         string `json:"status" binding:"omitempty,oneof=active inactive"`
}

type UpdatePositionRequest struct {
	DepartmentUUID string `json:"department_uuid" binding:"required,uuid_custom"`
	Name           string `json:"name" binding:"required,min=3,max=255"`
	Code           string `json:"code" binding:"required,min=2,max=50"`
	Grade          string `json:"grade" binding:"max=50"`
	Status         string `json:"status" binding:"required,oneof=active inactive"`
}

type PositionResponse struct {
	UUID       string              `json:"uuid"`
	Department *DepartmentResponse `json:"department,omitempty"`
	Name       string              `json:"name"`
	Code       string              `json:"code"`
	Grade      string              `json:"grade"`
	Status     string              `json:"status"`
	CreatedAt  time.Time           `json:"created_at"`
	UpdatedAt  time.Time           `json:"updated_at"`
}
