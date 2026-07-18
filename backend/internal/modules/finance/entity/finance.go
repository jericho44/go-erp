package entity

import (
	"time"

	auth "go-boilerplate/internal/modules/auth/entity"
)

// ChartOfAccount (COA) for financial records (Rule 46)
type ChartOfAccount struct {
	auth.BaseEntity
	Code     string            `gorm:"size:50;uniqueIndex;not null;column:code" json:"code"`
	Name     string            `gorm:"size:255;not null;column:name" json:"name"`
	Type     string            `gorm:"size:50;not null;column:type;index" json:"type"` // asset, liability, equity, revenue, expense
	ParentID *uint64           `gorm:"index;column:parent_id" json:"parent_id,omitempty"`
	Parent   *ChartOfAccount   `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	Balance  float64           `gorm:"type:decimal(15,4);not null;default:0.0;column:balance" json:"balance"`
	Status   string            `gorm:"size:50;default:'active';column:status;index" json:"status"`
	Children []*ChartOfAccount `gorm:"foreignKey:ParentID" json:"children,omitempty"`
}

// CashAccount links cash to a COA (Rule 46)
type CashAccount struct {
	auth.BaseEntity
	ChartOfAccountID uint64          `gorm:"not null;index;column:chart_of_account_id" json:"chart_of_account_id"`
	ChartOfAccount   *ChartOfAccount `gorm:"foreignKey:ChartOfAccountID" json:"chart_of_account,omitempty"`
	Name             string          `gorm:"size:255;not null;column:name" json:"name"`
	Code             string          `gorm:"size:50;uniqueIndex;not null;column:code" json:"code"`
	Balance          float64         `gorm:"type:decimal(15,4);not null;default:0.0;column:balance" json:"balance"`
}

// BankAccount links bank details to a COA (Rule 46)
type BankAccount struct {
	auth.BaseEntity
	ChartOfAccountID uint64          `gorm:"not null;index;column:chart_of_account_id" json:"chart_of_account_id"`
	ChartOfAccount   *ChartOfAccount `gorm:"foreignKey:ChartOfAccountID" json:"chart_of_account,omitempty"`
	BankName         string          `gorm:"size:255;not null;column:bank_name" json:"bank_name"`
	AccountNumber    string          `gorm:"size:100;uniqueIndex;not null;column:account_number" json:"account_number"`
	AccountName      string          `gorm:"size:255;not null;column:account_name" json:"account_name"`
	Balance          float64         `gorm:"type:decimal(15,4);not null;default:0.0;column:balance" json:"balance"`
}

// Journal transaction header (Rule 46)
type Journal struct {
	auth.BaseEntity
	JournalNumber string          `gorm:"size:100;uniqueIndex;not null;column:journal_number" json:"journal_number"`
	JournalDate   time.Time       `gorm:"column:journal_date;index" json:"journal_date"`
	Reference     string          `gorm:"size:100;column:reference;index" json:"reference"` // sales, purchase, general
	ReferenceID   *uint64         `gorm:"column:reference_id" json:"reference_id,omitempty"`
	Notes         string          `gorm:"type:text;column:notes" json:"notes"`
	IsPosted      bool            `gorm:"default:false;column:is_posted" json:"is_posted"`
	Entries       []*JournalEntry `gorm:"foreignKey:JournalID" json:"entries,omitempty"`
}

// JournalEntry details (Rule 46)
type JournalEntry struct {
	auth.BaseEntity
	JournalID        uint64          `gorm:"not null;index;column:journal_id" json:"journal_id"`
	ChartOfAccountID uint64          `gorm:"not null;index;column:chart_of_account_id" json:"chart_of_account_id"`
	ChartOfAccount   *ChartOfAccount `gorm:"foreignKey:ChartOfAccountID" json:"chart_of_account,omitempty"`
	Debit            float64         `gorm:"type:decimal(15,4);not null;default:0.0;column:debit" json:"debit"`
	Credit           float64         `gorm:"type:decimal(15,4);not null;default:0.0;column:credit" json:"credit"`
}
