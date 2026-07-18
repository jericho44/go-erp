package service

import (
	"time"

	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/asset/dto"
	"go-boilerplate/internal/modules/asset/entity"
	"go-boilerplate/internal/modules/asset/repository"
	financeDto "go-boilerplate/internal/modules/finance/dto"
	financeService "go-boilerplate/internal/modules/finance/service"

	"gorm.io/gorm"
)

type AssetService interface {
	// Category
	CreateCategory(req dto.CreateAssetCategoryRequest, createdByID *uint64) (*dto.AssetCategoryResponse, error)
	ListCategories() ([]dto.AssetCategoryResponse, error)

	// Asset
	CreateAsset(req dto.CreateAssetRequest, createdByID *uint64) (*dto.AssetResponse, error)
	GetAsset(uuid string) (*dto.AssetResponse, error)
	ListAssets(params helpers.PaginationParams) ([]dto.AssetResponse, int64, error)

	// Depreciation calculation
	CalculateDepreciation(uuid string, updatedByID *uint64) (*dto.AssetResponse, error)
	ListDepreciations(uuid string) ([]dto.AssetDepreciationResponse, error)
}

type assetServiceImpl struct {
	repo   repository.AssetRepository
	finSvc financeService.FinanceService
}

func NewAssetService(repo repository.AssetRepository, finSvc financeService.FinanceService) AssetService {
	return &assetServiceImpl{repo: repo, finSvc: finSvc}
}

// Map helper
func (s *assetServiceImpl) mapCategoryResponse(c *entity.AssetCategory) dto.AssetCategoryResponse {
	return dto.AssetCategoryResponse{
		UUID:               c.UUID,
		Name:               c.Name,
		Code:               c.Code,
		DepreciationMethod: c.DepreciationMethod,
		UsefulLifeMonths:   c.UsefulLifeMonths,
	}
}

func (s *assetServiceImpl) mapAssetResponse(a *entity.Asset) dto.AssetResponse {
	return dto.AssetResponse{
		UUID:          a.UUID,
		Category:      s.mapCategoryResponse(a.AssetCategory),
		Code:          a.Code,
		Name:          a.Name,
		PurchaseDate:  a.PurchaseDate,
		PurchaseCost:  a.PurchaseCost,
		ResidualValue: a.ResidualValue,
		CurrentValue:  a.CurrentValue,
		Status:        a.Status,
	}
}

// Category
func (s *assetServiceImpl) CreateCategory(req dto.CreateAssetCategoryRequest, createdByID *uint64) (*dto.AssetCategoryResponse, error) {
	c := &entity.AssetCategory{
		Name:               req.Name,
		Code:               req.Code,
		DepreciationMethod: req.DepreciationMethod,
		UsefulLifeMonths:   req.UsefulLifeMonths,
	}
	c.UUID = helpers.GenerateUUID()
	c.CreatedBy = createdByID
	if err := s.repo.CreateCategory(c); err != nil {
		return nil, apperr.NewDatabaseError("Failed to create category", err)
	}
	res := s.mapCategoryResponse(c)
	return &res, nil
}

func (s *assetServiceImpl) ListCategories() ([]dto.AssetCategoryResponse, error) {
	records, err := s.repo.ListCategories()
	if err != nil {
		return nil, err
	}
	res := make([]dto.AssetCategoryResponse, len(records))
	for i, r := range records {
		res[i] = s.mapCategoryResponse(&r)
	}
	return res, nil
}

// Asset
func (s *assetServiceImpl) CreateAsset(req dto.CreateAssetRequest, createdByID *uint64) (*dto.AssetResponse, error) {
	cat, err := s.repo.GetCategoryByUUID(req.AssetCategoryUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Asset category not found")
	}
	a := &entity.Asset{
		AssetCategoryID: cat.ID,
		Code:            req.Code,
		Name:            req.Name,
		PurchaseDate:    req.PurchaseDate,
		PurchaseCost:    req.PurchaseCost,
		ResidualValue:   req.ResidualValue,
		CurrentValue:    req.PurchaseCost, // initially same as purchase cost
		Status:          "active",
	}
	a.UUID = helpers.GenerateUUID()
	a.CreatedBy = createdByID

	err = s.repo.Transaction(func(tx *gorm.DB) error {
		if err := s.repo.CreateAsset(a); err != nil {
			return err
		}

		// Double entry bookkeeping integration (Rule 63: Transactional)
		// Debit: Fixed Assets (120000)
		// Credit: Cash/Bank (111000)
		journalReq := financeDto.CreateJournalRequest{
			Reference:   "asset_purchase",
			ReferenceID: &a.ID,
			Notes:       "Fixed Asset Purchase: " + a.Name + " (" + a.Code + ")",
			Entries: []financeDto.JournalEntryRequest{
				{COACode: "120000", Debit: a.PurchaseCost, Credit: 0}, // Debit Fixed Assets
				{COACode: "111000", Debit: 0, Credit: a.PurchaseCost}, // Credit Cash
			},
		}
		_, finErr := s.finSvc.PostJournalEntry(tx, journalReq, createdByID)
		return finErr
	})

	if err != nil {
		return nil, apperr.NewDatabaseError("Failed to register asset and post journal entry", err)
	}

	a.AssetCategory = cat
	res := s.mapAssetResponse(a)
	return &res, nil
}

func (s *assetServiceImpl) GetAsset(uuid string) (*dto.AssetResponse, error) {
	a, err := s.repo.GetAssetByUUID(uuid)
	if err != nil {
		return nil, apperr.NewNotFoundError("Asset not found")
	}
	res := s.mapAssetResponse(a)
	return &res, nil
}

func (s *assetServiceImpl) ListAssets(params helpers.PaginationParams) ([]dto.AssetResponse, int64, error) {
	records, total, err := s.repo.ListAssets(params)
	if err != nil {
		return nil, 0, err
	}
	res := make([]dto.AssetResponse, len(records))
	for i, r := range records {
		res[i] = s.mapAssetResponse(&r)
	}
	return res, total, nil
}

// Depreciation straight-line method
func (s *assetServiceImpl) CalculateDepreciation(uuid string, updatedByID *uint64) (*dto.AssetResponse, error) {
	a, err := s.repo.GetAssetByUUID(uuid)
	if err != nil {
		return nil, apperr.NewNotFoundError("Asset not found")
	}
	if a.Status != "active" {
		return nil, apperr.NewValidationError("Asset is not active", nil)
	}

	// Calculate monthly depreciation amount
	if a.AssetCategory.UsefulLifeMonths <= 0 {
		return nil, apperr.NewValidationError("Invalid useful life months configuration", nil)
	}

	monthlyDep := (a.PurchaseCost - a.ResidualValue) / float64(a.AssetCategory.UsefulLifeMonths)
	if monthlyDep <= 0 {
		return nil, apperr.NewValidationError("No depreciation required for this asset", nil)
	}

	if a.CurrentValue <= a.ResidualValue {
		return nil, apperr.NewValidationError("Asset is already depreciated to residual value", nil)
	}

	// Calculate final depreciation amount
	depAmt := monthlyDep
	if a.CurrentValue-depAmt < a.ResidualValue {
		depAmt = a.CurrentValue - a.ResidualValue
	}

	err = s.repo.Transaction(func(tx *gorm.DB) error {
		// Log depreciation detail
		dep := &entity.AssetDepreciation{
			AssetID:                 a.ID,
			DepreciationDate:        time.Now(),
			Amount:                  depAmt,
			AccumulatedDepreciation: a.PurchaseCost - (a.CurrentValue - depAmt),
		}
		dep.UUID = helpers.GenerateUUID()
		dep.CreatedBy = updatedByID
		if err := s.repo.CreateDepreciation(tx, dep); err != nil {
			return err
		}

		// Update asset current value
		a.CurrentValue -= depAmt
		a.UpdatedBy = updatedByID
		if err := s.repo.UpdateAsset(tx, a); err != nil {
			return err
		}

		// Bookkeeping entry (Rule 63: Transactional)
		// Debit: Depreciation Expense (512000)
		// Credit: Accumulated Depreciation / Fixed Assets (120000)
		journalReq := financeDto.CreateJournalRequest{
			Reference:   "asset_depreciation",
			ReferenceID: &a.ID,
			Notes:       "Asset Monthly Depreciation: " + a.Name + " (" + a.Code + ")",
			Entries: []financeDto.JournalEntryRequest{
				{COACode: "512000", Debit: depAmt, Credit: 0}, // Debit Depreciation Expense
				{COACode: "120000", Debit: 0, Credit: depAmt}, // Credit Fixed Assets (reducing value)
			},
		}
		_, finErr := s.finSvc.PostJournalEntry(tx, journalReq, updatedByID)
		return finErr
	})

	if err != nil {
		return nil, apperr.NewDatabaseError("Depreciation transaction failed", err)
	}

	return s.GetAsset(a.UUID)
}

func (s *assetServiceImpl) ListDepreciations(uuid string) ([]dto.AssetDepreciationResponse, error) {
	a, err := s.repo.GetAssetByUUID(uuid)
	if err != nil {
		return nil, err
	}
	records, err := s.repo.ListDepreciations(a.ID)
	if err != nil {
		return nil, err
	}
	res := make([]dto.AssetDepreciationResponse, len(records))
	for i, r := range records {
		res[i] = dto.AssetDepreciationResponse{
			UUID:             r.UUID,
			DepreciationDate: r.DepreciationDate,
			Amount:           r.Amount,
			Accumulated:      r.AccumulatedDepreciation,
		}
	}
	return res, nil
}
