package dto

import "time"

// Customer
type CustomerResponse struct {
	UUID      string    `json:"uuid"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Address   string    `json:"address"`
	TaxNumber string    `json:"tax_number"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateCustomerRequest struct {
	Name      string `json:"name" binding:"required,min=2,max=255"`
	Code      string `json:"code" binding:"required,min=2,max=50"`
	Email     string `json:"email" binding:"omitempty,email"`
	Phone     string `json:"phone" binding:"max=50"`
	Address   string `json:"address"`
	TaxNumber string `json:"tax_number" binding:"max=50"`
	Status    string `json:"status" binding:"omitempty,oneof=active inactive"`
}

// Supplier
type SupplierResponse struct {
	UUID      string    `json:"uuid"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Address   string    `json:"address"`
	TaxNumber string    `json:"tax_number"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateSupplierRequest struct {
	Name      string `json:"name" binding:"required,min=2,max=255"`
	Code      string `json:"code" binding:"required,min=2,max=50"`
	Email     string `json:"email" binding:"omitempty,email"`
	Phone     string `json:"phone" binding:"max=50"`
	Address   string `json:"address"`
	TaxNumber string `json:"tax_number" binding:"max=50"`
	Status    string `json:"status" binding:"omitempty,oneof=active inactive"`
}

// Category
type CategoryResponse struct {
	UUID        string    `json:"uuid"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type CreateCategoryRequest struct {
	Name        string `json:"name" binding:"required,min=2,max=255"`
	Code        string `json:"code" binding:"required,min=2,max=50"`
	Description string `json:"description"`
	Status      string `json:"status" binding:"omitempty,oneof=active inactive"`
}

// Brand
type BrandResponse struct {
	UUID        string    `json:"uuid"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type CreateBrandRequest struct {
	Name        string `json:"name" binding:"required,min=2,max=255"`
	Code        string `json:"code" binding:"required,min=2,max=50"`
	Description string `json:"description"`
	Status      string `json:"status" binding:"omitempty,oneof=active inactive"`
}

// Unit
type UnitResponse struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
	Code string `json:"code"`
}

type CreateUnitRequest struct {
	Name string `json:"name" binding:"required,min=1,max=255"`
	Code string `json:"code" binding:"required,min=1,max=50"`
}

// Warehouse
type WarehouseResponse struct {
	UUID       string `json:"uuid"`
	BranchUUID string `json:"branch_uuid"`
	BranchName string `json:"branch_name"`
	Name       string `json:"name"`
	Code       string `json:"code"`
	Address    string `json:"address"`
	Status     string `json:"status"`
}

type CreateWarehouseRequest struct {
	BranchUUID string `json:"branch_uuid" binding:"required,uuid_custom"`
	Name       string `json:"name" binding:"required,min=2,max=255"`
	Code       string `json:"code" binding:"required,min=2,max=50"`
	Address    string `json:"address"`
	Status     string `json:"status" binding:"omitempty,oneof=active inactive"`
}

// Tax
type TaxResponse struct {
	UUID string  `json:"uuid"`
	Name string  `json:"name"`
	Code string  `json:"code"`
	Rate float64 `json:"rate"`
}

type CreateTaxRequest struct {
	Name string  `json:"name" binding:"required,min=2,max=100"`
	Code string  `json:"code" binding:"required,min=2,max=50"`
	Rate float64 `json:"rate" binding:"required,min=0,max=100"`
}

// Currency
type CurrencyResponse struct {
	UUID         string  `json:"uuid"`
	Name         string  `json:"name"`
	Code         string  `json:"code"`
	Symbol       string  `json:"symbol"`
	ExchangeRate float64 `json:"exchange_rate"`
	IsDefault    bool    `json:"is_default"`
}

type CreateCurrencyRequest struct {
	Name         string  `json:"name" binding:"required,min=2,max=100"`
	Code         string  `json:"code" binding:"required,min=2,max=10"`
	Symbol       string  `json:"symbol" binding:"required,max=10"`
	ExchangeRate float64 `json:"exchange_rate" binding:"required,gt=0"`
	IsDefault    bool    `json:"is_default"`
}
