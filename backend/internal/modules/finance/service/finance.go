package service

import (
	"errors"
	"time"

	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/finance/dto"
	"go-boilerplate/internal/modules/finance/entity"
	"go-boilerplate/internal/modules/finance/repository"
	settingsRepository "go-boilerplate/internal/modules/settings/repository"

	"gorm.io/gorm"
)

type FinanceService interface {
	// COA
	CreateCOA(req dto.CreateCOARequest, createdByID *uint64) (*dto.COAResponse, error)
	GetCOAByUUID(uuid string) (*dto.COAResponse, error)
	ListCOA() ([]dto.COAResponse, error)
	DeleteCOA(uuid string, deletedByID *uint64) error

	// Cash Account
	CreateCash(req dto.CreateCashRequest, createdByID *uint64) (*dto.CashResponse, error)
	ListCash(params helpers.PaginationParams) ([]dto.CashResponse, int64, error)

	// Bank Account
	CreateBank(req dto.CreateBankRequest, createdByID *uint64) (*dto.BankResponse, error)
	ListBank(params helpers.PaginationParams) ([]dto.BankResponse, int64, error)

	// Posting Journal Entries (Transactional API)
	PostJournalEntry(tx *gorm.DB, req dto.CreateJournalRequest, createdByID *uint64) (*dto.JournalResponse, error)
	GetJournal(uuid string) (*dto.JournalResponse, error)
	ListJournals(params helpers.PaginationParams) ([]dto.JournalResponse, int64, error)
}

type financeServiceImpl struct {
	repo    repository.FinanceRepository
	seqRepo settingsRepository.SettingsRepository
}

func NewFinanceService(repo repository.FinanceRepository, seqRepo settingsRepository.SettingsRepository) FinanceService {
	return &financeServiceImpl{repo: repo, seqRepo: seqRepo}
}

// Map helper
func (s *financeServiceImpl) mapCOAResponse(c *entity.ChartOfAccount) dto.COAResponse {
	return dto.COAResponse{
		UUID:    c.UUID,
		Code:    c.Code,
		Name:    c.Name,
		Type:    c.Type,
		Balance: c.Balance,
		Status:  c.Status,
	}
}

// COA CRUD
func (s *financeServiceImpl) CreateCOA(req dto.CreateCOARequest, createdByID *uint64) (*dto.COAResponse, error) {
	var parentID *uint64
	if req.ParentUUID != "" {
		p, err := s.repo.GetCOAByUUID(req.ParentUUID)
		if err != nil {
			return nil, apperr.NewNotFoundError("Parent account not found")
		}
		parentID = &p.ID
	}
	st := req.Status
	if st == "" {
		st = "active"
	}
	coa := &entity.ChartOfAccount{
		Code:     req.Code,
		Name:     req.Name,
		Type:     req.Type,
		ParentID: parentID,
		Balance:  0,
		Status:   st,
	}
	coa.UUID = helpers.GenerateUUID()
	coa.CreatedBy = createdByID

	if err := s.repo.CreateCOA(coa); err != nil {
		return nil, apperr.NewDatabaseError("Failed to create chart of account", err)
	}
	res := s.mapCOAResponse(coa)
	return &res, nil
}

func (s *financeServiceImpl) GetCOAByUUID(uuid string) (*dto.COAResponse, error) {
	c, err := s.repo.GetCOAByUUID(uuid)
	if err != nil {
		return nil, apperr.NewNotFoundError("Chart of account not found")
	}
	res := s.mapCOAResponse(c)
	return &res, nil
}

func (s *financeServiceImpl) ListCOA() ([]dto.COAResponse, error) {
	records, err := s.repo.ListCOA()
	if err != nil {
		return nil, err
	}
	res := make([]dto.COAResponse, len(records))
	for i, r := range records {
		res[i] = s.mapCOAResponse(&r)
	}
	return res, nil
}

func (s *financeServiceImpl) DeleteCOA(uuid string, deletedByID *uint64) error {
	c, err := s.repo.GetCOAByUUID(uuid)
	if err != nil {
		return err
	}
	c.DeletedBy = deletedByID
	s.repo.UpdateCOA(nil, c)
	return s.repo.DeleteCOA(c)
}

// Cash Account
func (s *financeServiceImpl) CreateCash(req dto.CreateCashRequest, createdByID *uint64) (*dto.CashResponse, error) {
	coa, err := s.repo.GetCOAByUUID(req.ChartOfAccountUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Chart of account not found")
	}
	cash := &entity.CashAccount{
		ChartOfAccountID: coa.ID,
		Name:             req.Name,
		Code:             req.Code,
		Balance:          0.0,
	}
	cash.UUID = helpers.GenerateUUID()
	cash.CreatedBy = createdByID

	if err := s.repo.CreateCash(cash); err != nil {
		return nil, err
	}
	return &dto.CashResponse{
		UUID: cash.UUID,
		COA:  s.mapCOAResponse(coa),
		Name: cash.Name,
		Code: cash.Code,
	}, nil
}

func (s *financeServiceImpl) ListCash(params helpers.PaginationParams) ([]dto.CashResponse, int64, error) {
	records, total, err := s.repo.ListCash(params)
	if err != nil {
		return nil, 0, err
	}
	res := make([]dto.CashResponse, len(records))
	for i, r := range records {
		res[i] = dto.CashResponse{
			UUID:    r.UUID,
			COA:     s.mapCOAResponse(r.ChartOfAccount),
			Name:    r.Name,
			Code:    r.Code,
			Balance: r.Balance,
		}
	}
	return res, total, nil
}

// Bank Account
func (s *financeServiceImpl) CreateBank(req dto.CreateBankRequest, createdByID *uint64) (*dto.BankResponse, error) {
	coa, err := s.repo.GetCOAByUUID(req.ChartOfAccountUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Chart of account not found")
	}
	bank := &entity.BankAccount{
		ChartOfAccountID: coa.ID,
		BankName:         req.BankName,
		AccountNumber:    req.AccountNumber,
		AccountName:      req.AccountName,
		Balance:          0.0,
	}
	bank.UUID = helpers.GenerateUUID()
	bank.CreatedBy = createdByID

	if err := s.repo.CreateBank(bank); err != nil {
		return nil, err
	}
	return &dto.BankResponse{
		UUID:          bank.UUID,
		COA:           s.mapCOAResponse(coa),
		BankName:      bank.BankName,
		AccountNumber: bank.AccountNumber,
		AccountName:   bank.AccountName,
	}, nil
}

func (s *financeServiceImpl) ListBank(params helpers.PaginationParams) ([]dto.BankResponse, int64, error) {
	records, total, err := s.repo.ListBank(params)
	if err != nil {
		return nil, 0, err
	}
	res := make([]dto.BankResponse, len(records))
	for i, r := range records {
		res[i] = dto.BankResponse{
			UUID:          r.UUID,
			COA:           s.mapCOAResponse(r.ChartOfAccount),
			BankName:      r.BankName,
			AccountNumber: r.AccountNumber,
			AccountName:   r.AccountName,
			Balance:       r.Balance,
		}
	}
	return res, total, nil
}

// Ledger posting calculations helper
func (s *financeServiceImpl) calculateCOABalanceChange(coaType string, debit, credit float64) float64 {
	switch coaType {
	case "asset", "expense":
		return debit - credit
	case "liability", "equity", "revenue":
		return credit - debit
	default:
		return 0
	}
}

// Post Journal Vouchers
func (s *financeServiceImpl) PostJournalEntry(tx *gorm.DB, req dto.CreateJournalRequest, createdByID *uint64) (*dto.JournalResponse, error) {
	// Verify double entry balancing (Debits must equal Credits)
	var sumDebit, sumCredit float64
	for _, it := range req.Entries {
		sumDebit += it.Debit
		sumCredit += it.Credit
	}
	if sumDebit != sumCredit {
		return nil, apperr.NewValidationError("Journal entries are not balanced. Total debits must equal total credits.", nil)
	}

	var code string
	err := s.repo.Transaction(func(dbTx *gorm.DB) error {
		c, seqErr := s.seqRepo.GetNextSequence(dbTx, "journal")
		if seqErr != nil {
			return seqErr
		}
		code = c
		return nil
	})
	if err != nil {
		return nil, err
	}

	journal := &entity.Journal{
		JournalNumber: code,
		JournalDate:   time.Now(),
		Reference:     req.Reference,
		ReferenceID:   req.ReferenceID,
		Notes:         req.Notes,
		IsPosted:      true,
	}
	journal.UUID = helpers.GenerateUUID()
	journal.CreatedBy = createdByID

	var dbExecutor = tx
	var runLocalTx = false
	if dbExecutor == nil {
		runLocalTx = true
	}

	fn := func(activeTx *gorm.DB) error {
		// Save journal voucher header
		if err := s.repo.CreateJournal(activeTx, journal); err != nil {
			return err
		}

		// Save voucher details and update ledger accounts
		for _, it := range req.Entries {
			coa, err := s.repo.GetCOAByCode(it.COACode)
			if err != nil {
				return errors.New("Chart of account code not found: " + it.COACode)
			}

			// Add details
			detail := &entity.JournalEntry{
				JournalID:        journal.ID,
				ChartOfAccountID: coa.ID,
				Debit:            it.Debit,
				Credit:           it.Credit,
			}
			detail.UUID = helpers.GenerateUUID()
			detail.CreatedBy = createdByID
			if err := activeTx.Create(detail).Error; err != nil {
				return err
			}

			// Calculate adjustments and update balance
			delta := s.calculateCOABalanceChange(coa.Type, it.Debit, it.Credit)
			coa.Balance += delta
			if err := s.repo.UpdateCOA(activeTx, coa); err != nil {
				return err
			}

			// Update Cash account if linked
			cash, err := s.repo.GetCashByCOA(coa.ID)
			if err == nil {
				cash.Balance += delta
				if err := s.repo.UpdateCash(activeTx, cash); err != nil {
					return err
				}
			}

			// Update Bank account if linked
			bank, err := s.repo.GetBankByCOA(coa.ID)
			if err == nil {
				bank.Balance += delta
				if err := s.repo.UpdateBank(activeTx, bank); err != nil {
					return err
				}
			}
		}
		return nil
	}

	if runLocalTx {
		if err := s.repo.Transaction(fn); err != nil {
			return nil, apperr.NewDatabaseError("Journal posting transaction failed", err)
		}
	} else {
		if err := fn(dbExecutor); err != nil {
			return nil, err
		}
	}

	return s.GetJournal(journal.UUID)
}

func (s *financeServiceImpl) GetJournal(uuid string) (*dto.JournalResponse, error) {
	j, err := s.repo.GetJournalByUUID(uuid)
	if err != nil {
		return nil, err
	}
	var entryResponses []dto.JournalEntryResponse
	for _, it := range j.Entries {
		entryResponses = append(entryResponses, dto.JournalEntryResponse{
			COACode: it.ChartOfAccount.Code,
			COAName: it.ChartOfAccount.Name,
			Debit:   it.Debit,
			Credit:  it.Credit,
		})
	}
	return &dto.JournalResponse{
		UUID:          j.UUID,
		JournalNumber: j.JournalNumber,
		JournalDate:   j.JournalDate,
		Reference:     j.Reference,
		Notes:         j.Notes,
		IsPosted:      j.IsPosted,
		Entries:       entryResponses,
	}, nil
}

func (s *financeServiceImpl) ListJournals(params helpers.PaginationParams) ([]dto.JournalResponse, int64, error) {
	records, total, err := s.repo.ListJournals(params)
	if err != nil {
		return nil, 0, err
	}
	res := make([]dto.JournalResponse, len(records))
	for i, r := range records {
		res[i] = dto.JournalResponse{
			UUID:          r.UUID,
			JournalNumber: r.JournalNumber,
			JournalDate:   r.JournalDate,
			Reference:     r.Reference,
			Notes:         r.Notes,
			IsPosted:      r.IsPosted,
		}
	}
	return res, total, nil
}
