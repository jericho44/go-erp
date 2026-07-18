package service

import (
	"errors"
	"time"

	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	masterRepository "go-boilerplate/internal/modules/master/repository"
	settingsRepository "go-boilerplate/internal/modules/settings/repository"
	"go-boilerplate/internal/modules/inventory/dto"
	"go-boilerplate/internal/modules/inventory/entity"
	"go-boilerplate/internal/modules/inventory/repository"

	masterDto "go-boilerplate/internal/modules/master/dto"

	"gorm.io/gorm"
)

type InventoryService interface {
	// Product
	CreateProduct(req dto.CreateProductRequest, createdByID *uint64) (*dto.ProductResponse, error)
	GetProductByUUID(uuid string) (*dto.ProductResponse, error)
	ListProducts(params helpers.PaginationParams) ([]dto.ProductResponse, int64, error)
	UpdateProduct(uuid string, req dto.CreateProductRequest, updatedByID *uint64) (*dto.ProductResponse, error)
	DeleteProduct(uuid string, deletedByID *uint64) error

	// Stock
	GetStock(productUUID, warehouseUUID string) (*dto.StockResponse, error)
	ListMovements(productUUID string) ([]dto.StockMovementResponse, error)

	// Adjustment
	CreateAdjustment(req dto.CreateAdjustmentRequest, createdByID *uint64) (*dto.AdjustmentResponse, error)
	GetAdjustment(uuid string) (*dto.AdjustmentResponse, error)
	ListAdjustments(params helpers.PaginationParams) ([]dto.AdjustmentResponse, int64, error)
	ApproveAdjustment(uuid string, approvedByID *uint64) (*dto.AdjustmentResponse, error)

	// Transfer
	CreateTransfer(req dto.CreateTransferRequest, createdByID *uint64) (*dto.TransferResponse, error)
	GetTransfer(uuid string) (*dto.TransferResponse, error)
	ListTransfers(params helpers.PaginationParams) ([]dto.TransferResponse, int64, error)
	ApproveTransfer(uuid string, status string, updatedByID *uint64) (*dto.TransferResponse, error)
}

type inventoryServiceImpl struct {
	repo       repository.InventoryRepository
	masterRepo masterRepository.MasterRepository
	seqRepo    settingsRepository.SettingsRepository
}

func NewInventoryService(
	repo repository.InventoryRepository,
	masterRepo masterRepository.MasterRepository,
	seqRepo settingsRepository.SettingsRepository,
) InventoryService {
	return &inventoryServiceImpl{
		repo:       repo,
		masterRepo: masterRepo,
		seqRepo:    seqRepo,
	}
}

// Map helper
func (s *inventoryServiceImpl) mapProductResponse(p *entity.Product) dto.ProductResponse {
	var catRes *masterDto.CategoryResponse
	if p.Category != nil {
		catRes = &masterDto.CategoryResponse{
			UUID:        p.Category.UUID,
			Name:        p.Category.Name,
			Code:        p.Category.Code,
			Description: p.Category.Description,
		}
	}
	var brandRes *masterDto.BrandResponse
	if p.Brand != nil {
		brandRes = &masterDto.BrandResponse{
			UUID:        p.Brand.UUID,
			Name:        p.Brand.Name,
			Code:        p.Brand.Code,
			Description: p.Brand.Description,
		}
	}
	var unitRes *masterDto.UnitResponse
	if p.Unit != nil {
		unitRes = &masterDto.UnitResponse{
			UUID: p.Unit.UUID,
			Name: p.Unit.Name,
			Code: p.Unit.Code,
		}
	}
	var taxRes *masterDto.TaxResponse
	if p.Tax != nil {
		taxRes = &masterDto.TaxResponse{
			UUID: p.Tax.UUID,
			Name: p.Tax.Name,
			Code: p.Tax.Code,
			Rate: p.Tax.Rate,
		}
	}
	return dto.ProductResponse{
		UUID:          p.UUID,
		Name:          p.Name,
		SKU:           p.SKU,
		Barcode:       p.Barcode,
		PurchasePrice: p.PurchasePrice,
		SalesPrice:    p.SalesPrice,
		Category:      catRes,
		Brand:         brandRes,
		Unit:          unitRes,
		Tax:           taxRes,
		Status:        p.Status,
	}
}

// Products
func (s *inventoryServiceImpl) CreateProduct(req dto.CreateProductRequest, createdByID *uint64) (*dto.ProductResponse, error) {
	cat, err := s.masterRepo.GetCategoryByUUID(req.CategoryUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Category not found")
	}
	brand, err := s.masterRepo.GetBrandByUUID(req.BrandUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Brand not found")
	}
	unit, err := s.masterRepo.GetUnitByUUID(req.UnitUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Unit not found")
	}
	var taxID *uint64
	if req.TaxUUID != "" {
		tax, err := s.masterRepo.GetTaxByUUID(req.TaxUUID)
		if err != nil {
			return nil, apperr.NewNotFoundError("Tax not found")
		}
		taxID = &tax.ID
	}

	st := req.Status
	if st == "" {
		st = "active"
	}

	p := &entity.Product{
		CategoryID:    cat.ID,
		BrandID:       brand.ID,
		UnitID:        unit.ID,
		TaxID:         taxID,
		Name:          req.Name,
		SKU:           req.SKU,
		Barcode:       req.Barcode,
		PurchasePrice: req.PurchasePrice,
		SalesPrice:    req.SalesPrice,
		Status:        st,
	}
	p.UUID = helpers.GenerateUUID()
	p.CreatedBy = createdByID

	if err := s.repo.CreateProduct(p); err != nil {
		return nil, apperr.NewDatabaseError("Failed to create product", err)
	}

	p.Category = cat
	p.Brand = brand
	p.Unit = unit

	res := s.mapProductResponse(p)
	return &res, nil
}

func (s *inventoryServiceImpl) GetProductByUUID(uuid string) (*dto.ProductResponse, error) {
	p, err := s.repo.GetProductByUUID(uuid)
	if err != nil {
		return nil, apperr.NewNotFoundError("Product not found")
	}
	res := s.mapProductResponse(p)
	return &res, nil
}

func (s *inventoryServiceImpl) ListProducts(params helpers.PaginationParams) ([]dto.ProductResponse, int64, error) {
	records, total, err := s.repo.ListProducts(params)
	if err != nil {
		return nil, 0, err
	}
	res := make([]dto.ProductResponse, len(records))
	for i, r := range records {
		res[i] = s.mapProductResponse(&r)
	}
	return res, total, nil
}

func (s *inventoryServiceImpl) UpdateProduct(uuid string, req dto.CreateProductRequest, updatedByID *uint64) (*dto.ProductResponse, error) {
	p, err := s.repo.GetProductByUUID(uuid)
	if err != nil {
		return nil, err
	}
	cat, _ := s.masterRepo.GetCategoryByUUID(req.CategoryUUID)
	brand, _ := s.masterRepo.GetBrandByUUID(req.BrandUUID)
	unit, _ := s.masterRepo.GetUnitByUUID(req.UnitUUID)
	var taxID *uint64
	if req.TaxUUID != "" {
		tax, _ := s.masterRepo.GetTaxByUUID(req.TaxUUID)
		taxID = &tax.ID
	}

	p.CategoryID = cat.ID
	p.BrandID = brand.ID
	p.UnitID = unit.ID
	p.TaxID = taxID
	p.Name = req.Name
	p.SKU = req.SKU
	p.Barcode = req.Barcode
	p.PurchasePrice = req.PurchasePrice
	p.SalesPrice = req.SalesPrice
	p.Status = req.Status
	p.UpdatedBy = updatedByID

	s.repo.UpdateProduct(p)
	return s.GetProductByUUID(p.UUID)
}

func (s *inventoryServiceImpl) DeleteProduct(uuid string, deletedByID *uint64) error {
	p, err := s.repo.GetProductByUUID(uuid)
	if err != nil {
		return err
	}
	p.DeletedBy = deletedByID
	s.repo.UpdateProduct(p)
	return s.repo.DeleteProduct(p)
}

// Stock
func (s *inventoryServiceImpl) GetStock(productUUID, warehouseUUID string) (*dto.StockResponse, error) {
	p, err := s.repo.GetProductByUUID(productUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Product not found")
	}
	w, err := s.masterRepo.GetWarehouseByUUID(warehouseUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Warehouse not found")
	}

	stock, err := s.repo.GetStock(p.ID, w.ID)
	qty := 0.0
	if err == nil {
		qty = stock.Quantity
	}

	return &dto.StockResponse{
		Product: s.mapProductResponse(p),
		Warehouse: masterDto.WarehouseResponse{
			UUID: w.UUID,
			Name: w.Name,
			Code: w.Code,
		},
		Quantity: qty,
	}, nil
}

func (s *inventoryServiceImpl) ListMovements(productUUID string) ([]dto.StockMovementResponse, error) {
	p, err := s.repo.GetProductByUUID(productUUID)
	if err != nil {
		return nil, err
	}
	movements, err := s.repo.ListMovements(p.ID)
	if err != nil {
		return nil, err
	}
	res := make([]dto.StockMovementResponse, len(movements))
	for i, m := range movements {
		res[i] = dto.StockMovementResponse{
			ProductSKU:    p.SKU,
			ProductName:   p.Name,
			WarehouseName: m.Warehouse.Name,
			ReferenceType: m.ReferenceType,
			Quantity:      m.Quantity,
			Balance:       m.Balance,
			MovementDate:  m.MovementDate,
		}
	}
	return res, nil
}

// Adjustments
func (s *inventoryServiceImpl) CreateAdjustment(req dto.CreateAdjustmentRequest, createdByID *uint64) (*dto.AdjustmentResponse, error) {
	w, err := s.masterRepo.GetWarehouseByUUID(req.WarehouseUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Warehouse not found")
	}

	var code string
	err = s.repo.Transaction(func(tx *gorm.DB) error {
		c, seqErr := s.seqRepo.GetNextSequence(tx, "stock_adjustment")
		if seqErr != nil {
			return seqErr
		}
		code = c
		return nil
	})
	if err != nil {
		return nil, err
	}

	adj := &entity.StockAdjustment{
		WarehouseID:      w.ID,
		AdjustmentNumber: code,
		AdjustmentDate:   time.Now(),
		Notes:            req.Notes,
		Status:           "draft",
	}
	adj.UUID = helpers.GenerateUUID()
	adj.CreatedBy = createdByID

	// Prepare items
	var items []*entity.StockAdjustmentItem
	for _, it := range req.Items {
		prod, err := s.repo.GetProductByUUID(it.ProductUUID)
		if err != nil {
			return nil, apperr.NewNotFoundError("Product not found: " + it.ProductUUID)
		}
		stock, err := s.repo.GetStock(prod.ID, w.ID)
		qtyBefore := 0.0
		if err == nil {
			qtyBefore = stock.Quantity
		}

		qtyAfter := qtyBefore
		if it.Type == "in" {
			qtyAfter += it.QuantityAdjusted
		} else {
			qtyAfter -= it.QuantityAdjusted
		}

		items = append(items, &entity.StockAdjustmentItem{
			ProductID:        prod.ID,
			QuantityBefore:   qtyBefore,
			QuantityAdjusted: it.QuantityAdjusted,
			QuantityAfter:    qtyAfter,
			Type:             it.Type,
		})
	}

	adj.Items = items
	if err := s.repo.CreateAdjustment(nil, adj); err != nil {
		return nil, err
	}

	return s.GetAdjustment(adj.UUID)
}

func (s *inventoryServiceImpl) GetAdjustment(uuid string) (*dto.AdjustmentResponse, error) {
	adj, err := s.repo.GetAdjustmentByUUID(uuid)
	if err != nil {
		return nil, err
	}

	var itemResponses []dto.AdjustmentItemResponse
	for _, it := range adj.Items {
		itemResponses = append(itemResponses, dto.AdjustmentItemResponse{
			Product:        s.mapProductResponse(it.Product),
			QuantityBefore: it.QuantityBefore,
			QuantityAdjust: it.QuantityAdjusted,
			QuantityAfter:  it.QuantityAfter,
			Type:           it.Type,
		})
	}

	return &dto.AdjustmentResponse{
		UUID:             adj.UUID,
		AdjustmentNumber: adj.AdjustmentNumber,
		AdjustmentDate:   adj.AdjustmentDate,
		Notes:            adj.Notes,
		Status:           adj.Status,
		WarehouseName:    adj.Warehouse.Name,
		Items:            itemResponses,
	}, nil
}

func (s *inventoryServiceImpl) ListAdjustments(params helpers.PaginationParams) ([]dto.AdjustmentResponse, int64, error) {
	records, total, err := s.repo.ListAdjustments(params)
	if err != nil {
		return nil, 0, err
	}
	res := make([]dto.AdjustmentResponse, len(records))
	for i, r := range records {
		res[i] = dto.AdjustmentResponse{
			UUID:             r.UUID,
			AdjustmentNumber: r.AdjustmentNumber,
			AdjustmentDate:   r.AdjustmentDate,
			Notes:            r.Notes,
			Status:           r.Status,
			WarehouseName:    r.Warehouse.Name,
		}
	}
	return res, total, nil
}

func (s *inventoryServiceImpl) ApproveAdjustment(uuid string, approvedByID *uint64) (*dto.AdjustmentResponse, error) {
	adj, err := s.repo.GetAdjustmentByUUID(uuid)
	if err != nil {
		return nil, err
	}
	if adj.Status == "approved" {
		return nil, apperr.NewValidationError("Adjustment is already approved", nil)
	}

	err = s.repo.Transaction(func(tx *gorm.DB) error {
		for _, it := range adj.Items {
			// Update stocks (Rule 63: Transactional)
			stock, err := s.repo.GetStock(it.ProductID, adj.WarehouseID)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					stock = &entity.Stock{
						ProductID:   it.ProductID,
						WarehouseID: adj.WarehouseID,
						Quantity:    0,
					}
					stock.UUID = helpers.GenerateUUID()
				} else {
					return err
				}
			}

			// Adjust stock quantity
			qtyChange := it.QuantityAdjusted
			if it.Type == "out" {
				qtyChange = -qtyChange
			}
			stock.Quantity += qtyChange
			if err := s.repo.SaveStock(tx, stock); err != nil {
				return err
			}

			// Create movement audit trail
			mv := &entity.StockMovement{
				ProductID:     it.ProductID,
				WarehouseID:   adj.WarehouseID,
				ReferenceType: "adjustment",
				ReferenceID:   adj.ID,
				Quantity:      qtyChange,
				Balance:       stock.Quantity,
				MovementDate:  time.Now(),
			}
			mv.UUID = helpers.GenerateUUID()
			mv.CreatedBy = approvedByID
			if err := s.repo.CreateMovement(tx, mv); err != nil {
				return err
			}
		}

		adj.Status = "approved"
		adj.UpdatedBy = approvedByID
		return s.repo.UpdateAdjustment(tx, adj)
	})

	if err != nil {
		return nil, apperr.NewDatabaseError("Failed to approve adjustment", err)
	}

	return s.GetAdjustment(adj.UUID)
}

// Stock Transfers
func (s *inventoryServiceImpl) CreateTransfer(req dto.CreateTransferRequest, createdByID *uint64) (*dto.TransferResponse, error) {
	src, err := s.masterRepo.GetWarehouseByUUID(req.SourceWarehouseUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Source warehouse not found")
	}
	dest, err := s.masterRepo.GetWarehouseByUUID(req.DestinationWarehouseUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Destination warehouse not found")
	}

	var code string
	err = s.repo.Transaction(func(tx *gorm.DB) error {
		c, seqErr := s.seqRepo.GetNextSequence(tx, "stock_transfer")
		if seqErr != nil {
			return seqErr
		}
		code = c
		return nil
	})
	if err != nil {
		return nil, err
	}

	transfer := &entity.StockTransfer{
		SourceWarehouseID:      src.ID,
		DestinationWarehouseID: dest.ID,
		TransferNumber:         code,
		TransferDate:           time.Now(),
		Status:                 "draft",
	}
	transfer.UUID = helpers.GenerateUUID()
	transfer.CreatedBy = createdByID

	var items []*entity.StockTransferItem
	for _, it := range req.Items {
		prod, err := s.repo.GetProductByUUID(it.ProductUUID)
		if err != nil {
			return nil, apperr.NewNotFoundError("Product not found: " + it.ProductUUID)
		}
		// Validate source warehouse stock level
		stk, err := s.repo.GetStock(prod.ID, src.ID)
		if err != nil || stk.Quantity < it.Quantity {
			return nil, apperr.NewValidationError("Insufficient stock for product "+prod.SKU, nil)
		}

		items = append(items, &entity.StockTransferItem{
			ProductID: prod.ID,
			Quantity:  it.Quantity,
		})
	}

	transfer.Items = items
	if err := s.repo.CreateTransfer(nil, transfer); err != nil {
		return nil, err
	}

	return s.GetTransfer(transfer.UUID)
}

func (s *inventoryServiceImpl) GetTransfer(uuid string) (*dto.TransferResponse, error) {
	tr, err := s.repo.GetTransferByUUID(uuid)
	if err != nil {
		return nil, err
	}

	var itemResponses []dto.TransferItemResponse
	for _, it := range tr.Items {
		itemResponses = append(itemResponses, dto.TransferItemResponse{
			Product:  s.mapProductResponse(it.Product),
			Quantity: it.Quantity,
		})
	}

	return &dto.TransferResponse{
		UUID:                     tr.UUID,
		TransferNumber:           tr.TransferNumber,
		TransferDate:             tr.TransferDate,
		SourceWarehouseName:      tr.SourceWarehouse.Name,
		DestinationWarehouseName: tr.DestinationWarehouse.Name,
		Status:                   tr.Status,
		Items:                    itemResponses,
	}, nil
}

func (s *inventoryServiceImpl) ListTransfers(params helpers.PaginationParams) ([]dto.TransferResponse, int64, error) {
	records, total, err := s.repo.ListTransfers(params)
	if err != nil {
		return nil, 0, err
	}
	res := make([]dto.TransferResponse, len(records))
	for i, r := range records {
		res[i] = dto.TransferResponse{
			UUID:                     r.UUID,
			TransferNumber:           r.TransferNumber,
			TransferDate:             r.TransferDate,
			SourceWarehouseName:      r.SourceWarehouse.Name,
			DestinationWarehouseName: r.DestinationWarehouse.Name,
			Status:                   r.Status,
		}
	}
	return res, total, nil
}

func (s *inventoryServiceImpl) ApproveTransfer(uuid string, status string, updatedByID *uint64) (*dto.TransferResponse, error) {
	tr, err := s.repo.GetTransferByUUID(uuid)
	if err != nil {
		return nil, err
	}

	// Status transitions: draft -> shipped -> received
	if tr.Status == "received" {
		return nil, apperr.NewValidationError("Transfer is already completed", nil)
	}

	err = s.repo.Transaction(func(tx *gorm.DB) error {
		if status == "shipped" && tr.Status == "draft" {
			// Shipped: deduct from source warehouse
			for _, it := range tr.Items {
				srcStock, err := s.repo.GetStock(it.ProductID, tr.SourceWarehouseID)
				if err != nil || srcStock.Quantity < it.Quantity {
					return errors.New("insufficient stock at source warehouse")
				}
				srcStock.Quantity -= it.Quantity
				if err := s.repo.SaveStock(tx, srcStock); err != nil {
					return err
				}

				// Create source warehouse stock movement
				mv := &entity.StockMovement{
					ProductID:     it.ProductID,
					WarehouseID:   tr.SourceWarehouseID,
					ReferenceType: "transfer_out",
					ReferenceID:   tr.ID,
					Quantity:      -it.Quantity,
					Balance:       srcStock.Quantity,
					MovementDate:  time.Now(),
				}
				mv.UUID = helpers.GenerateUUID()
				mv.CreatedBy = updatedByID
				if err := s.repo.CreateMovement(tx, mv); err != nil {
					return err
				}
			}
			tr.Status = "shipped"
		} else if status == "received" && tr.Status == "shipped" {
			// Received: add to destination warehouse
			for _, it := range tr.Items {
				destStock, err := s.repo.GetStock(it.ProductID, tr.DestinationWarehouseID)
				if err != nil {
					if errors.Is(err, gorm.ErrRecordNotFound) {
						destStock = &entity.Stock{
							ProductID:   it.ProductID,
							WarehouseID: tr.DestinationWarehouseID,
							Quantity:    0,
						}
						destStock.UUID = helpers.GenerateUUID()
					} else {
						return err
					}
				}
				destStock.Quantity += it.Quantity
				if err := s.repo.SaveStock(tx, destStock); err != nil {
					return err
				}

				// Create destination warehouse stock movement
				mv := &entity.StockMovement{
					ProductID:     it.ProductID,
					WarehouseID:   tr.DestinationWarehouseID,
					ReferenceType: "transfer_in",
					ReferenceID:   tr.ID,
					Quantity:      it.Quantity,
					Balance:       destStock.Quantity,
					MovementDate:  time.Now(),
				}
				mv.UUID = helpers.GenerateUUID()
				mv.CreatedBy = updatedByID
				if err := s.repo.CreateMovement(tx, mv); err != nil {
					return err
				}
			}
			tr.Status = "received"
		} else {
			return errors.New("invalid status transition")
		}

		tr.UpdatedBy = updatedByID
		return s.repo.UpdateTransfer(tx, tr)
	})

	if err != nil {
		return nil, apperr.NewDatabaseError("Failed to update transfer state", err)
	}

	return s.GetTransfer(tr.UUID)
}
