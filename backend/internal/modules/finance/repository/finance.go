package repository

import (
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/finance/entity"

	"gorm.io/gorm"
)

type FinanceRepository interface {
	// COA
	CreateCOA(coa *entity.ChartOfAccount) error
	GetCOAByUUID(uuid string) (*entity.ChartOfAccount, error)
	GetCOAByCode(code string) (*entity.ChartOfAccount, error)
	ListCOA() ([]entity.ChartOfAccount, error)
	UpdateCOA(tx *gorm.DB, coa *entity.ChartOfAccount) error
	DeleteCOA(coa *entity.ChartOfAccount) error

	// Cash & Bank
	CreateCash(cash *entity.CashAccount) error
	GetCashByUUID(uuid string) (*entity.CashAccount, error)
	GetCashByCOA(coaID uint64) (*entity.CashAccount, error)
	ListCash(params helpers.PaginationParams) ([]entity.CashAccount, int64, error)
	UpdateCash(tx *gorm.DB, cash *entity.CashAccount) error

	CreateBank(bank *entity.BankAccount) error
	GetBankByUUID(uuid string) (*entity.BankAccount, error)
	GetBankByCOA(coaID uint64) (*entity.BankAccount, error)
	ListBank(params helpers.PaginationParams) ([]entity.BankAccount, int64, error)
	UpdateBank(tx *gorm.DB, bank *entity.BankAccount) error

	// Journals
	CreateJournal(tx *gorm.DB, journal *entity.Journal) error
	GetJournalByUUID(uuid string) (*entity.Journal, error)
	ListJournals(params helpers.PaginationParams) ([]entity.Journal, int64, error)

	// Transaction support
	Transaction(fn func(tx *gorm.DB) error) error
}

type financeRepository struct {
	db *gorm.DB
}

func NewFinanceRepository(db *gorm.DB) FinanceRepository {
	return &financeRepository{db: db}
}

func (r *financeRepository) Transaction(fn func(tx *gorm.DB) error) error {
	return r.db.Transaction(fn)
}

// COA
func (r *financeRepository) CreateCOA(coa *entity.ChartOfAccount) error {
	return r.db.Create(coa).Error
}
func (r *financeRepository) GetCOAByUUID(uuid string) (*entity.ChartOfAccount, error) {
	var res entity.ChartOfAccount
	err := r.db.Where("uuid = ? AND deleted_at IS NULL", uuid).First(&res).Error
	return &res, err
}
func (r *financeRepository) GetCOAByCode(code string) (*entity.ChartOfAccount, error) {
	var res entity.ChartOfAccount
	err := r.db.Where("code = ? AND deleted_at IS NULL", code).First(&res).Error
	return &res, err
}
func (r *financeRepository) ListCOA() ([]entity.ChartOfAccount, error) {
	var res []entity.ChartOfAccount
	err := r.db.Where("deleted_at IS NULL").Order("code asc").Find(&res).Error
	return res, err
}
func (r *financeRepository) UpdateCOA(tx *gorm.DB, coa *entity.ChartOfAccount) error {
	dbInstance := r.db
	if tx != nil {
		dbInstance = tx
	}
	return dbInstance.Save(coa).Error
}
func (r *financeRepository) DeleteCOA(coa *entity.ChartOfAccount) error {
	return r.db.Delete(coa).Error
}

// Cash
func (r *financeRepository) CreateCash(cash *entity.CashAccount) error {
	return r.db.Create(cash).Error
}
func (r *financeRepository) GetCashByUUID(uuid string) (*entity.CashAccount, error) {
	var res entity.CashAccount
	err := r.db.Preload("ChartOfAccount").Where("uuid = ? AND deleted_at IS NULL", uuid).First(&res).Error
	return &res, err
}
func (r *financeRepository) GetCashByCOA(coaID uint64) (*entity.CashAccount, error) {
	var res entity.CashAccount
	err := r.db.Where("chart_of_account_id = ? AND deleted_at IS NULL", coaID).First(&res).Error
	return &res, err
}
func (r *financeRepository) ListCash(params helpers.PaginationParams) ([]entity.CashAccount, int64, error) {
	var records []entity.CashAccount
	var total int64
	query := r.db.Model(&entity.CashAccount{}).Preload("ChartOfAccount").Where("deleted_at IS NULL")
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&records).Error
	return records, total, err
}
func (r *financeRepository) UpdateCash(tx *gorm.DB, cash *entity.CashAccount) error {
	dbInstance := r.db
	if tx != nil {
		dbInstance = tx
	}
	return dbInstance.Save(cash).Error
}

// Bank
func (r *financeRepository) CreateBank(bank *entity.BankAccount) error {
	return r.db.Create(bank).Error
}
func (r *financeRepository) GetBankByUUID(uuid string) (*entity.BankAccount, error) {
	var res entity.BankAccount
	err := r.db.Preload("ChartOfAccount").Where("uuid = ? AND deleted_at IS NULL", uuid).First(&res).Error
	return &res, err
}
func (r *financeRepository) GetBankByCOA(coaID uint64) (*entity.BankAccount, error) {
	var res entity.BankAccount
	err := r.db.Where("chart_of_account_id = ? AND deleted_at IS NULL", coaID).First(&res).Error
	return &res, err
}
func (r *financeRepository) ListBank(params helpers.PaginationParams) ([]entity.BankAccount, int64, error) {
	var records []entity.BankAccount
	var total int64
	query := r.db.Model(&entity.BankAccount{}).Preload("ChartOfAccount").Where("deleted_at IS NULL")
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&records).Error
	return records, total, err
}
func (r *financeRepository) UpdateBank(tx *gorm.DB, bank *entity.BankAccount) error {
	dbInstance := r.db
	if tx != nil {
		dbInstance = tx
	}
	return dbInstance.Save(bank).Error
}

// Journals
func (r *financeRepository) CreateJournal(tx *gorm.DB, journal *entity.Journal) error {
	dbInstance := r.db
	if tx != nil {
		dbInstance = tx
	}
	return dbInstance.Create(journal).Error
}
func (r *financeRepository) GetJournalByUUID(uuid string) (*entity.Journal, error) {
	var journal entity.Journal
	err := r.db.Preload("Entries.ChartOfAccount").Where("uuid = ? AND deleted_at IS NULL", uuid).First(&journal).Error
	return &journal, err
}
func (r *financeRepository) ListJournals(params helpers.PaginationParams) ([]entity.Journal, int64, error) {
	var records []entity.Journal
	var total int64
	query := r.db.Model(&entity.Journal{}).Where("deleted_at IS NULL")
	if params.Search != "" {
		p := "%" + params.Search + "%"
		query = query.Where("journal_number LIKE ? OR notes LIKE ?", p, p)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Offset(offset).Limit(params.Limit).Find(&records).Error
	return records, total, err
}
