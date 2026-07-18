package service

import (
	"errors"
	"time"

	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	financeDto "go-boilerplate/internal/modules/finance/dto"
	financeService "go-boilerplate/internal/modules/finance/service"
	inventoryEntity "go-boilerplate/internal/modules/inventory/entity"
	inventoryRepository "go-boilerplate/internal/modules/inventory/repository"
	masterRepository "go-boilerplate/internal/modules/master/repository"
	"go-boilerplate/internal/modules/purchase/dto"
	"go-boilerplate/internal/modules/purchase/entity"
	"go-boilerplate/internal/modules/purchase/repository"
	settingsRepository "go-boilerplate/internal/modules/settings/repository"

	inventoryDto "go-boilerplate/internal/modules/inventory/dto"
	masterDto "go-boilerplate/internal/modules/master/dto"

	"gorm.io/gorm"
)

type PurchaseService interface {
	// PR
	CreatePR(req dto.CreatePRRequest, createdByID *uint64) (*dto.PRResponse, error)
	GetPR(uuid string) (*dto.PRResponse, error)
	ListPR(params helpers.PaginationParams) ([]dto.PRResponse, int64, error)
	ApprovePR(uuid string, approvedByID *uint64) (*dto.PRResponse, error)

	// PO
	CreatePO(req dto.CreatePORequest, createdByID *uint64) (*dto.POResponse, error)
	GetPO(uuid string) (*dto.POResponse, error)
	ListPO(params helpers.PaginationParams) ([]dto.POResponse, int64, error)

	// Receipt
	CreateReceipt(req dto.CreateGRRequest, createdByID *uint64) (*dto.GRResponse, error)
	GetReceipt(uuid string) (*dto.GRResponse, error)
	ListReceipts(params helpers.PaginationParams) ([]dto.GRResponse, int64, error)

	// Invoices
	CreateInvoice(req dto.CreateInvoiceRequest, createdByID *uint64) (*dto.InvoiceResponse, error)
	GetInvoice(uuid string) (*dto.InvoiceResponse, error)
	ListInvoices(params helpers.PaginationParams) ([]dto.InvoiceResponse, int64, error)
}

type purchaseServiceImpl struct {
	repo       repository.PurchaseRepository
	masterRepo masterRepository.MasterRepository
	invRepo    inventoryRepository.InventoryRepository
	seqRepo    settingsRepository.SettingsRepository
	finSvc     financeService.FinanceService
}

func NewPurchaseService(
	repo repository.PurchaseRepository,
	masterRepo masterRepository.MasterRepository,
	invRepo inventoryRepository.InventoryRepository,
	seqRepo settingsRepository.SettingsRepository,
	finSvc financeService.FinanceService,
) PurchaseService {
	return &purchaseServiceImpl{
		repo:       repo,
		masterRepo: masterRepo,
		invRepo:    invRepo,
		seqRepo:    seqRepo,
		finSvc:     finSvc,
	}
}

// Map helpers
func (s *purchaseServiceImpl) mapProductResponse(p *inventoryEntity.Product) inventoryDto.ProductResponse {
	var unitRes *masterDto.UnitResponse
	if p.Unit != nil {
		unitRes = &masterDto.UnitResponse{
			UUID: p.Unit.UUID,
			Name: p.Unit.Name,
			Code: p.Unit.Code,
		}
	}
	return inventoryDto.ProductResponse{
		UUID:          p.UUID,
		Name:          p.Name,
		SKU:           p.SKU,
		Barcode:       p.Barcode,
		PurchasePrice: p.PurchasePrice,
		SalesPrice:    p.SalesPrice,
		Unit:          unitRes,
		Status:        p.Status,
	}
}

// PR
func (s *purchaseServiceImpl) CreatePR(req dto.CreatePRRequest, createdByID *uint64) (*dto.PRResponse, error) {
	var code string
	err := s.repo.Transaction(func(tx *gorm.DB) error {
		c, seqErr := s.seqRepo.GetNextSequence(tx, "purchase_request")
		if seqErr != nil {
			return seqErr
		}
		code = c
		return nil
	})
	if err != nil {
		return nil, err
	}

	pr := &entity.PurchaseRequest{
		RequestNumber: code,
		RequestDate:   time.Now(),
		RequiredDate:  req.RequiredDate,
		Notes:         req.Notes,
		Status:        "draft",
	}
	pr.UUID = helpers.GenerateUUID()
	pr.CreatedBy = createdByID

	var items []*entity.PurchaseRequestItem
	for _, it := range req.Items {
		prod, err := s.invRepo.GetProductByUUID(it.ProductUUID)
		if err != nil {
			return nil, apperr.NewNotFoundError("Product not found: " + it.ProductUUID)
		}
		items = append(items, &entity.PurchaseRequestItem{
			ProductID: prod.ID,
			Quantity:  it.Quantity,
		})
	}

	pr.Items = items
	if err := s.repo.CreatePR(pr); err != nil {
		return nil, err
	}
	return s.GetPR(pr.UUID)
}

func (s *purchaseServiceImpl) GetPR(uuid string) (*dto.PRResponse, error) {
	pr, err := s.repo.GetPRByUUID(uuid)
	if err != nil {
		return nil, err
	}
	var itemsRes []dto.PRItemResponse
	for _, it := range pr.Items {
		itemsRes = append(itemsRes, dto.PRItemResponse{
			Product:  s.mapProductResponse(it.Product),
			Quantity: it.Quantity,
		})
	}
	return &dto.PRResponse{
		UUID:          pr.UUID,
		RequestNumber: pr.RequestNumber,
		RequestDate:   pr.RequestDate,
		RequiredDate:  pr.RequiredDate,
		Notes:         pr.Notes,
		Status:        pr.Status,
		Items:         itemsRes,
	}, nil
}

func (s *purchaseServiceImpl) ListPR(params helpers.PaginationParams) ([]dto.PRResponse, int64, error) {
	records, total, err := s.repo.ListPR(params)
	if err != nil {
		return nil, 0, err
	}
	res := make([]dto.PRResponse, len(records))
	for i, r := range records {
		res[i] = dto.PRResponse{
			UUID:          r.UUID,
			RequestNumber: r.RequestNumber,
			RequestDate:   r.RequestDate,
			RequiredDate:  r.RequiredDate,
			Notes:         r.Notes,
			Status:        r.Status,
		}
	}
	return res, total, nil
}

func (s *purchaseServiceImpl) ApprovePR(uuid string, approvedByID *uint64) (*dto.PRResponse, error) {
	pr, err := s.repo.GetPRByUUID(uuid)
	if err != nil {
		return nil, err
	}
	if pr.Status != "draft" {
		return nil, apperr.NewValidationError("Purchase request is not in draft status", nil)
	}
	pr.Status = "approved"
	pr.UpdatedBy = approvedByID
	if err := s.repo.UpdatePR(pr); err != nil {
		return nil, err
	}
	return s.GetPR(pr.UUID)
}

// PO
func (s *purchaseServiceImpl) CreatePO(req dto.CreatePORequest, createdByID *uint64) (*dto.POResponse, error) {
	sup, err := s.masterRepo.GetSupplierByUUID(req.SupplierUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Supplier not found")
	}

	var prID *uint64
	if req.PurchaseRequestUUID != "" {
		pr, err := s.repo.GetPRByUUID(req.PurchaseRequestUUID)
		if err != nil {
			return nil, apperr.NewNotFoundError("Purchase Request not found")
		}
		if pr.Status != "approved" {
			return nil, apperr.NewValidationError("Purchase request must be approved first", nil)
		}
		prID = &pr.ID
	}

	var code string
	err = s.repo.Transaction(func(tx *gorm.DB) error {
		c, seqErr := s.seqRepo.GetNextSequence(tx, "purchase_order")
		if seqErr != nil {
			return seqErr
		}
		code = c
		return nil
	})
	if err != nil {
		return nil, err
	}

	po := &entity.PurchaseOrder{
		SupplierID:        sup.ID,
		PurchaseRequestID: prID,
		PONumber:          code,
		PODate:            time.Now(),
		Status:            "ordered",
	}
	po.UUID = helpers.GenerateUUID()
	po.CreatedBy = createdByID

	var subtotal, taxAmount, grandTotal float64
	var items []*entity.PurchaseOrderItem
	for _, it := range req.Items {
		prod, err := s.invRepo.GetProductByUUID(it.ProductUUID)
		if err != nil {
			return nil, apperr.NewNotFoundError("Product not found: " + it.ProductUUID)
		}

		itemTaxAmt := 0.0
		var taxID *uint64
		if it.TaxUUID != "" {
			tax, err := s.masterRepo.GetTaxByUUID(it.TaxUUID)
			if err != nil {
				return nil, apperr.NewNotFoundError("Tax rate not found: " + it.TaxUUID)
			}
			taxID = &tax.ID
			itemTaxAmt = (it.Price * it.Quantity) * (tax.Rate / 100.0)
		}

		itemTotal := (it.Price * it.Quantity) + itemTaxAmt
		subtotal += it.Price * it.Quantity
		taxAmount += itemTaxAmt
		grandTotal += itemTotal

		items = append(items, &entity.PurchaseOrderItem{
			ProductID: prod.ID,
			Quantity:  it.Quantity,
			Price:     it.Price,
			TaxID:     taxID,
			TaxAmount: itemTaxAmt,
			Total:     itemTotal,
		})
	}

	po.Subtotal = subtotal
	po.TaxAmount = taxAmount
	po.GrandTotal = grandTotal
	po.Items = items

	if err := s.repo.CreatePO(po); err != nil {
		return nil, err
	}
	return s.GetPO(po.UUID)
}

func (s *purchaseServiceImpl) GetPO(uuid string) (*dto.POResponse, error) {
	po, err := s.repo.GetPOByUUID(uuid)
	if err != nil {
		return nil, err
	}
	var itemsRes []dto.POItemResponse
	for _, it := range po.Items {
		itemsRes = append(itemsRes, dto.POItemResponse{
			Product:   s.mapProductResponse(it.Product),
			Quantity:  it.Quantity,
			Price:     it.Price,
			TaxAmount: it.TaxAmount,
			Total:     it.Total,
		})
	}
	return &dto.POResponse{
		UUID:     po.UUID,
		PONumber: po.PONumber,
		PODate:   po.PODate,
		Supplier: &masterDto.SupplierResponse{
			UUID: po.Supplier.UUID,
			Name: po.Supplier.Name,
			Code: po.Supplier.Code,
		},
		Subtotal:   po.Subtotal,
		TaxAmount:  po.TaxAmount,
		GrandTotal: po.GrandTotal,
		Status:     po.Status,
		Items:      itemsRes,
	}, nil
}

func (s *purchaseServiceImpl) ListPO(params helpers.PaginationParams) ([]dto.POResponse, int64, error) {
	records, total, err := s.repo.ListPO(params)
	if err != nil {
		return nil, 0, err
	}
	res := make([]dto.POResponse, len(records))
	for i, r := range records {
		res[i] = dto.POResponse{
			UUID:       r.UUID,
			PONumber:   r.PONumber,
			PODate:     r.PODate,
			Subtotal:   r.Subtotal,
			TaxAmount:  r.TaxAmount,
			GrandTotal: r.GrandTotal,
			Status:     r.Status,
		}
	}
	return res, total, nil
}

// Goods Receipt (Stock intake)
func (s *purchaseServiceImpl) CreateReceipt(req dto.CreateGRRequest, createdByID *uint64) (*dto.GRResponse, error) {
	po, err := s.repo.GetPOByUUID(req.PurchaseOrderUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Purchase Order not found")
	}
	w, err := s.masterRepo.GetWarehouseByUUID(req.WarehouseUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Warehouse not found")
	}

	var code string
	err = s.repo.Transaction(func(tx *gorm.DB) error {
		c, seqErr := s.seqRepo.GetNextSequence(tx, "goods_receipt")
		if seqErr != nil {
			return seqErr
		}
		code = c
		return nil
	})
	if err != nil {
		return nil, err
	}

	gr := &entity.GoodsReceipt{
		PurchaseOrderID: po.ID,
		ReceiptNumber:   code,
		ReceiptDate:     time.Now(),
		Status:          "received",
	}
	gr.UUID = helpers.GenerateUUID()
	gr.CreatedBy = createdByID

	var items []*entity.GoodsReceiptItem
	err = s.repo.Transaction(func(tx *gorm.DB) error {
		for _, it := range req.Items {
			prod, err := s.invRepo.GetProductByUUID(it.ProductUUID)
			if err != nil {
				return errors.New("product not found")
			}

			// Find PO item to get ordered quantity
			orderedQty := 0.0
			for _, poIt := range po.Items {
				if poIt.ProductID == prod.ID {
					orderedQty = poIt.Quantity
					break
				}
			}

			items = append(items, &entity.GoodsReceiptItem{
				ProductID:        prod.ID,
				QuantityOrdered:  orderedQty,
				QuantityReceived: it.QuantityReceived,
			})

			// Increment stock (Rule 63: Transactional)
			stock, err := s.invRepo.GetStock(prod.ID, w.ID)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					stock = &inventoryEntity.Stock{
						ProductID:   prod.ID,
						WarehouseID: w.ID,
						Quantity:    0,
					}
					stock.UUID = helpers.GenerateUUID()
				} else {
					return err
				}
			}
			stock.Quantity += it.QuantityReceived
			if err := s.invRepo.SaveStock(tx, stock); err != nil {
				return err
			}

			// Add StockMovement log
			mv := &inventoryEntity.StockMovement{
				ProductID:     prod.ID,
				WarehouseID:   w.ID,
				ReferenceType: "purchase",
				ReferenceID:   gr.ID,
				Quantity:      it.QuantityReceived,
				Balance:       stock.Quantity,
				MovementDate:  time.Now(),
			}
			mv.UUID = helpers.GenerateUUID()
			mv.CreatedBy = createdByID
			if err := s.invRepo.CreateMovement(tx, mv); err != nil {
				return err
			}
		}

		gr.Items = items
		if err := s.repo.CreateReceipt(tx, gr); err != nil {
			return err
		}

		// Update PO status to completed
		po.Status = "completed"
		po.UpdatedBy = createdByID
		return s.repo.UpdatePO(tx, po)
	})

	if err != nil {
		return nil, apperr.NewDatabaseError("Goods Receipt transaction failed", err)
	}

	return s.GetReceipt(gr.UUID)
}

func (s *purchaseServiceImpl) GetReceipt(uuid string) (*dto.GRResponse, error) {
	gr, err := s.repo.GetReceiptByUUID(uuid)
	if err != nil {
		return nil, err
	}
	var itemsRes []dto.GRItemResponse
	for _, it := range gr.Items {
		itemsRes = append(itemsRes, dto.GRItemResponse{
			Product:          s.mapProductResponse(it.Product),
			QuantityOrdered:  it.QuantityOrdered,
			QuantityReceived: it.QuantityReceived,
		})
	}
	return &dto.GRResponse{
		UUID:          gr.UUID,
		ReceiptNumber: gr.ReceiptNumber,
		ReceiptDate:   gr.ReceiptDate,
		PONumber:      gr.PurchaseOrder.PONumber,
		Status:        gr.Status,
		Items:         itemsRes,
	}, nil
}

func (s *purchaseServiceImpl) ListReceipts(params helpers.PaginationParams) ([]dto.GRResponse, int64, error) {
	records, total, err := s.repo.ListReceipts(params)
	if err != nil {
		return nil, 0, err
	}
	res := make([]dto.GRResponse, len(records))
	for i, r := range records {
		res[i] = dto.GRResponse{
			UUID:          r.UUID,
			ReceiptNumber: r.ReceiptNumber,
			ReceiptDate:   r.ReceiptDate,
			PONumber:      r.PurchaseOrder.PONumber,
			Status:        r.Status,
		}
	}
	return res, total, nil
}

// Purchase Invoice (Finance Integration)
func (s *purchaseServiceImpl) CreateInvoice(req dto.CreateInvoiceRequest, createdByID *uint64) (*dto.InvoiceResponse, error) {
	po, err := s.repo.GetPOByUUID(req.PurchaseOrderUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Purchase Order not found")
	}

	inv := &entity.PurchaseInvoice{
		PurchaseOrderID: po.ID,
		InvoiceNumber:   req.InvoiceNumber,
		InvoiceDate:     req.InvoiceDate,
		DueDate:         req.DueDate,
		Subtotal:        po.Subtotal,
		TaxAmount:       po.TaxAmount,
		GrandTotal:      po.GrandTotal,
		Status:          "unpaid",
	}
	inv.UUID = helpers.GenerateUUID()
	inv.CreatedBy = createdByID

	err = s.repo.Transaction(func(tx *gorm.DB) error {
		if err := s.repo.CreateInvoice(tx, inv); err != nil {
			return err
		}

		// Double entry bookkeeping integration (Rule 63: Transactional)
		// Debit: Inventory Assets (114000) for Subtotal
		// Debit: Vat Out/In (Or simple tax expense / Asset if applicable - let's debit COA code 114000 for total)
		// Credit: Accounts Payable (211000) for GrandTotal
		journalReq := financeDto.CreateJournalRequest{
			Reference:   "purchase",
			ReferenceID: &inv.ID,
			Notes:       "Purchase Invoice: " + inv.InvoiceNumber + " from supplier " + po.Supplier.Name,
			Entries: []financeDto.JournalEntryRequest{
				{COACode: "114000", Debit: inv.GrandTotal, Credit: 0}, // Debit Inventory Assets
				{COACode: "211000", Debit: 0, Credit: inv.GrandTotal}, // Credit Accounts Payable
			},
		}

		_, finErr := s.finSvc.PostJournalEntry(tx, journalReq, createdByID)
		return finErr
	})

	if err != nil {
		return nil, apperr.NewDatabaseError("Failed to create invoice and post ledger entries", err)
	}

	return &dto.InvoiceResponse{
		UUID:          inv.UUID,
		InvoiceNumber: inv.InvoiceNumber,
		InvoiceDate:   inv.InvoiceDate,
		DueDate:       inv.DueDate,
		PONumber:      po.PONumber,
		GrandTotal:    inv.GrandTotal,
		Status:        inv.Status,
	}, nil
}

func (s *purchaseServiceImpl) GetInvoice(uuid string) (*dto.InvoiceResponse, error) {
	inv, err := s.repo.GetInvoiceByUUID(uuid)
	if err != nil {
		return nil, err
	}
	return &dto.InvoiceResponse{
		UUID:          inv.UUID,
		InvoiceNumber: inv.InvoiceNumber,
		InvoiceDate:   inv.InvoiceDate,
		DueDate:       inv.DueDate,
		PONumber:      inv.PurchaseOrder.PONumber,
		GrandTotal:    inv.GrandTotal,
		Status:        inv.Status,
	}, nil
}

func (s *purchaseServiceImpl) ListInvoices(params helpers.PaginationParams) ([]dto.InvoiceResponse, int64, error) {
	records, total, err := s.repo.ListInvoices(params)
	if err != nil {
		return nil, 0, err
	}
	res := make([]dto.InvoiceResponse, len(records))
	for i, r := range records {
		res[i] = dto.InvoiceResponse{
			UUID:          r.UUID,
			InvoiceNumber: r.InvoiceNumber,
			InvoiceDate:   r.InvoiceDate,
			DueDate:       r.DueDate,
			PONumber:      r.PurchaseOrder.PONumber,
			GrandTotal:    r.GrandTotal,
			Status:        r.Status,
		}
	}
	return res, total, nil
}
