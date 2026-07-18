package dto

import "time"

// Chart of Account
type COAResponse struct {
	UUID    string  `json:"uuid"`
	Code    string  `json:"code"`
	Name    string  `json:"name"`
	Type    string  `json:"type"`
	Balance float64 `json:"balance"`
	Status  string  `json:"status"`
}

type CreateCOARequest struct {
	Code       string `json:"code" binding:"required,min=2,max=50"`
	Name       string `json:"name" binding:"required,min=2,max=255"`
	Type       string `json:"type" binding:"required,oneof=asset liability equity revenue expense"`
	ParentUUID string `json:"parent_uuid" binding:"omitempty,uuid_custom"`
	Status     string `json:"status" binding:"omitempty,oneof=active inactive"`
}

// Cash Account
type CashResponse struct {
	UUID    string      `json:"uuid"`
	COA     COAResponse `json:"coa"`
	Name    string      `json:"name"`
	Code    string      `json:"code"`
	Balance float64     `json:"balance"`
}

type CreateCashRequest struct {
	ChartOfAccountUUID string `json:"chart_of_account_uuid" binding:"required,uuid_custom"`
	Name               string `json:"name" binding:"required,min=2,max=255"`
	Code               string `json:"code" binding:"required,min=2,max=50"`
}

// Bank Account
type BankResponse struct {
	UUID          string      `json:"uuid"`
	COA           COAResponse `json:"coa"`
	BankName      string      `json:"bank_name"`
	AccountNumber string      `json:"account_number"`
	AccountName   string      `json:"account_name"`
	Balance       float64     `json:"balance"`
}

type CreateBankRequest struct {
	ChartOfAccountUUID string `json:"chart_of_account_uuid" binding:"required,uuid_custom"`
	BankName           string `json:"bank_name" binding:"required,min=2,max=255"`
	AccountNumber      string `json:"account_number" binding:"required,min=2,max=100"`
	AccountName        string `json:"account_name" binding:"required,min=2,max=255"`
}

// Journal
type CreateJournalRequest struct {
	Reference   string                `json:"reference" binding:"required"` // e.g. "sales", "purchase", "general"
	ReferenceID *uint64               `json:"reference_id,omitempty"`
	Notes       string                `json:"notes"`
	Entries     []JournalEntryRequest `json:"entries" binding:"required,dive"`
}

type JournalEntryRequest struct {
	COACode string  `json:"coa_code" binding:"required"`
	Debit   float64 `json:"debit" binding:"min=0"`
	Credit  float64 `json:"credit" binding:"min=0"`
}

type JournalEntryResponse struct {
	COACode string  `json:"coa_code"`
	COAName string  `json:"coa_name"`
	Debit   float64 `json:"debit"`
	Credit  float64 `json:"credit"`
}

type JournalResponse struct {
	UUID          string                 `json:"uuid"`
	JournalNumber string                 `json:"journal_number"`
	JournalDate   time.Time              `json:"journal_date"`
	Reference     string                 `json:"reference"`
	Notes         string                 `json:"notes"`
	IsPosted      bool                   `json:"is_posted"`
	Entries       []JournalEntryResponse `json:"entries,omitempty"`
}
