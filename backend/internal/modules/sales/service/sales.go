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
	"go-boilerplate/internal/modules/sales/dto"
	"go-boilerplate/internal/modules/sales/entity"
	"go-boilerplate/internal/modules/sales/repository"
	settingsRepository "go-boilerplate/internal/modules/settings/repository"

	inventoryDto "go-boilerplate/internal/modules/inventory/dto"
	masterDto "go-boilerplate/internal/modules/master/dto"

	"gorm.io/gorm"
)

type SalesService interface {
	// SQ
	CreateSQ(req dto.CreateSQRequest, createdByID *uint64) (*dto.SQResponse, error)
	GetSQ(uuid string) (*dto.SQResponse, error)
	ListSQ(params helpers.PaginationParams) ([]dto.SQResponse, int64, error)
	AcceptSQ(uuid string, updatedByID *uint64) (*dto.SQResponse, error)

	// SO
	CreateSO(req dto.CreateSORequest, createdByID *uint64) (*dto.SOResponse, error)
	GetSO(uuid string) (*dto.SOResponse, error)
	ListSO(params helpers.PaginationParams) ([]dto.SOResponse, int64, error)

	// Delivery
	CreateDelivery(req dto.CreateDORequest, createdByID *uint64) (*dto.DOResponse, error)
	GetDelivery(uuid string) (*dto.DOResponse, error)
	ListDeliveries(params helpers.PaginationParams) ([]dto.DOResponse, int64, error)

	// Invoices
	CreateInvoice(req dto.CreateSalesInvoiceRequest, createdByID *uint64) (*dto.SalesInvoiceResponse, error)
	GetInvoice(uuid string) (*dto.SalesInvoiceResponse, error)
	ListInvoices(params helpers.PaginationParams) ([]dto.SalesInvoiceResponse, int64, error)
}

type salesServiceImpl struct {
	repo       repository.SalesRepository
	masterRepo masterRepository.MasterRepository
	invRepo    inventoryRepository.InventoryRepository
	seqRepo    settingsRepository.SettingsRepository
	finSvc     financeService.FinanceService
}

func NewSalesService(
	repo repository.SalesRepository,
	masterRepo masterRepository.MasterRepository,
	invRepo inventoryRepository.InventoryRepository,
	seqRepo settingsRepository.SettingsRepository,
	finSvc financeService.FinanceService,
) SalesService {
	return &salesServiceImpl{
		repo:       repo,
		masterRepo: masterRepo,
		invRepo:    invRepo,
		seqRepo:    seqRepo,
		finSvc:     finSvc,
	}
}

// Map helper
func (s *salesServiceImpl) mapProductResponse(p *inventoryEntity.Product) inventoryDto.ProductResponse {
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

// SQ
func (s *salesServiceImpl) CreateSQ(req dto.CreateSQRequest, createdByID *uint64) (*dto.SQResponse, error) {
	cust, err := s.masterRepo.GetCustomerByUUID(req.CustomerUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Customer not found")
	}

	var code string
	err = s.repo.Transaction(func(tx *gorm.DB) error {
		c, seqErr := s.seqRepo.GetNextSequence(tx, "sales_quotation")
		if seqErr != nil {
			return seqErr
		}
		code = c
		return nil
	})
	if err != nil {
		return nil, err
	}

	sq := &entity.SalesQuotation{
		CustomerID:      cust.ID,
		QuotationNumber: code,
		QuotationDate:   time.Now(),
		ExpiryDate:      req.ExpiryDate,
		Status:          "draft",
	}
	sq.UUID = helpers.GenerateUUID()
	sq.CreatedBy = createdByID

	var total float64
	var items []*entity.SalesQuotationItem
	for _, it := range req.Items {
		prod, err := s.invRepo.GetProductByUUID(it.ProductUUID)
		if err != nil {
			return nil, apperr.NewNotFoundError("Product not found: " + it.ProductUUID)
		}
		itemTotal := it.Price * it.Quantity
		total += itemTotal

		items = append(items, &entity.SalesQuotationItem{
			ProductID: prod.ID,
			Quantity:  it.Quantity,
			Price:     it.Price,
			Total:     itemTotal,
		})
	}
	sq.GrandTotal = total
	sq.Items = items

	if err := s.repo.CreateSQ(sq); err != nil {
		return nil, err
	}
	return s.GetSQ(sq.UUID)
}

func (s *salesServiceImpl) GetSQ(uuid string) (*dto.SQResponse, error) {
	sq, err := s.repo.GetSQByUUID(uuid)
	if err != nil {
		return nil, err
	}
	var itemsRes []dto.SQItemResponse
	for _, it := range sq.Items {
		itemsRes = append(itemsRes, dto.SQItemResponse{
			Product:  s.mapProductResponse(it.Product),
			Quantity: it.Quantity,
			Price:     it.Price,
			Total:     it.Total,
		})
	}
	return &dto.SQResponse{
		UUID:            sq.UUID,
		QuotationNumber: sq.QuotationNumber,
		QuotationDate:   sq.QuotationDate,
		ExpiryDate:      sq.ExpiryDate,
		Customer: &masterDto.CustomerResponse{
			UUID: sq.Customer.UUID,
			Name: sq.Customer.Name,
			Code: sq.Customer.Code,
		},
		GrandTotal: sq.GrandTotal,
		Status:     sq.Status,
		Items:      itemsRes,
	}, nil
}

func (s *salesServiceImpl) ListSQ(params helpers.PaginationParams) ([]dto.SQResponse, int64, error) {
	records, total, err := s.repo.ListSQ(params)
	if err != nil {
		return nil, 0, err
	}
	res := make([]dto.SQResponse, len(records))
	for i, r := range records {
		res[i] = dto.SQResponse{
			UUID:            r.UUID,
			QuotationNumber: r.QuotationNumber,
			QuotationDate:   r.QuotationDate,
			ExpiryDate:      r.ExpiryDate,
			GrandTotal:      r.GrandTotal,
			Status:          r.Status,
		}
	}
	return res, total, nil
}

func (s *salesServiceImpl) AcceptSQ(uuid string, updatedByID *uint64) (*dto.SQResponse, error) {
	sq, err := s.repo.GetSQByUUID(uuid)
	if err != nil {
		return nil, err
	}
	if sq.Status != "draft" {
		return nil, apperr.NewValidationError("Quotation is not in draft status", nil)
	}
	sq.Status = "accepted"
	sq.UpdatedBy = updatedByID
	s.repo.UpdateSQ(sq)
	return s.GetSQ(sq.UUID)
}

// SO
func (s *salesServiceImpl) CreateSO(req dto.CreateSORequest, createdByID *uint64) (*dto.SOResponse, error) {
	cust, err := s.masterRepo.GetCustomerByUUID(req.CustomerUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Customer not found")
	}

	var sqID *uint64
	if req.SalesQuotationUUID != "" {
		sq, err := s.repo.GetSQByUUID(req.SalesQuotationUUID)
		if err != nil {
			return nil, apperr.NewNotFoundError("Quotation not found")
		}
		sqID = &sq.ID
	}

	var code string
	err = s.repo.Transaction(func(tx *gorm.DB) error {
		c, seqErr := s.seqRepo.GetNextSequence(tx, "sales_order")
		if seqErr != nil {
			return seqErr
		}
		code = c
		return nil
	})
	if err != nil {
		return nil, err
	}

	so := &entity.SalesOrder{
		CustomerID:       cust.ID,
		SalesQuotationID: sqID,
		SONumber:         code,
		SODate:           time.Now(),
		Status:           "confirmed",
	}
	so.UUID = helpers.GenerateUUID()
	so.CreatedBy = createdByID

	var total float64
	var items []*entity.SalesOrderItem
	for _, it := range req.Items {
		prod, err := s.invRepo.GetProductByUUID(it.ProductUUID)
		if err != nil {
			return nil, apperr.NewNotFoundError("Product not found: " + it.ProductUUID)
		}
		itemTotal := it.Price * it.Quantity
		total += itemTotal

		items = append(items, &entity.SalesOrderItem{
			ProductID: prod.ID,
			Quantity:  it.Quantity,
			Price:     it.Price,
			Total:     itemTotal,
		})
	}
	so.GrandTotal = total
	so.Items = items

	if err := s.repo.CreateSO(so); err != nil {
		return nil, err
	}
	return s.GetSO(so.UUID)
}

func (s *salesServiceImpl) GetSO(uuid string) (*dto.SOResponse, error) {
	so, err := s.repo.GetSOByUUID(uuid)
	if err != nil {
		return nil, err
	}
	var itemsRes []dto.SOItemResponse
	for _, it := range so.Items {
		itemsRes = append(itemsRes, dto.SOItemResponse{
			Product:  s.mapProductResponse(it.Product),
			Quantity: it.Quantity,
			Price:     it.Price,
			Total:     it.Total,
		})
	}
	return &dto.SOResponse{
		UUID:     so.UUID,
		SONumber: so.SONumber,
		SODate:   so.SODate,
		Customer: &masterDto.CustomerResponse{
			UUID: so.Customer.UUID,
			Name: so.Customer.Name,
			Code: so.Customer.Code,
		},
		GrandTotal: so.GrandTotal,
		Status:     so.Status,
		Items:      itemsRes,
	}, nil
}

func (s *salesServiceImpl) ListSO(params helpers.PaginationParams) ([]dto.SOResponse, int64, error) {
	records, total, err := s.repo.ListSO(params)
	if err != nil {
		return nil, 0, err
	}
	res := make([]dto.SOResponse, len(records))
	for i, r := range records {
		res[i] = dto.SOResponse{
			UUID:       r.UUID,
			SONumber:   r.SONumber,
			SODate:     r.SODate,
			GrandTotal: r.GrandTotal,
			Status:     r.Status,
		}
	}
	return res, total, nil
}

// Delivery Order (Deduct stocks)
func (s *salesServiceImpl) CreateDelivery(req dto.CreateDORequest, createdByID *uint64) (*dto.DOResponse, error) {
	so, err := s.repo.GetSOByUUID(req.SalesOrderUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Sales Order not found")
	}
	w, err := s.masterRepo.GetWarehouseByUUID(req.WarehouseUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Warehouse not found")
	}

	var code string
	err = s.repo.Transaction(func(tx *gorm.DB) error {
		c, seqErr := s.seqRepo.GetNextSequence(tx, "delivery_order")
		if seqErr != nil {
			return seqErr
		}
		code = c
		return nil
	})
	if err != nil {
		return nil, err
	}

	do := &entity.DeliveryOrder{
		SalesOrderID:   so.ID,
		DeliveryNumber: code,
		DeliveryDate:   time.Now(),
		Status:         "delivered",
	}
	do.UUID = helpers.GenerateUUID()
	do.CreatedBy = createdByID

	var items []*entity.DeliveryOrderItem
	err = s.repo.Transaction(func(tx *gorm.DB) error {
		for _, it := range req.Items {
			prod, err := s.invRepo.GetProductByUUID(it.ProductUUID)
			if err != nil {
				return errors.New("product not found")
			}

			// Validate warehouse stock level (Rule 63: Transactional check)
			stock, err := s.invRepo.GetStock(prod.ID, w.ID)
			if err != nil || stock.Quantity < it.QuantityShipped {
				return errors.New("insufficient stock for product " + prod.SKU + " in warehouse " + w.Name)
			}

			items = append(items, &entity.DeliveryOrderItem{
				ProductID:       prod.ID,
				QuantityShipped: it.QuantityShipped,
			})

			// Deduct stock
			stock.Quantity -= it.QuantityShipped
			if err := s.invRepo.SaveStock(tx, stock); err != nil {
				return err
			}

			// Add StockMovement log
			mv := &inventoryEntity.StockMovement{
				ProductID:     prod.ID,
				WarehouseID:   w.ID,
				ReferenceType: "sales",
				ReferenceID:   do.ID,
				Quantity:      -it.QuantityShipped,
				Balance:       stock.Quantity,
				MovementDate:  time.Now(),
			}
			mv.UUID = helpers.GenerateUUID()
			mv.CreatedBy = createdByID
			if err := s.invRepo.CreateMovement(tx, mv); err != nil {
				return err
			}
		}

		do.Items = items
		if err := s.repo.CreateDelivery(tx, do); err != nil {
			return err
		}

		// Update SO status to completed
		so.Status = "completed"
		so.UpdatedBy = createdByID
		return s.repo.UpdateSO(tx, so)
	})

	if err != nil {
		return nil, apperr.NewDatabaseError("Delivery transaction failed", err)
	}

	return s.GetDelivery(do.UUID)
}

func (s *salesServiceImpl) GetDelivery(uuid string) (*dto.DOResponse, error) {
	do, err := s.repo.GetDeliveryByUUID(uuid)
	if err != nil {
		return nil, err
	}
	var itemsRes []dto.DOItemResponse
	for _, it := range do.Items {
		itemsRes = append(itemsRes, dto.DOItemResponse{
			Product:         s.mapProductResponse(it.Product),
			QuantityShipped: it.QuantityShipped,
		})
	}
	return &dto.DOResponse{
		UUID:           do.UUID,
		DeliveryNumber: do.DeliveryNumber,
		DeliveryDate:   do.DeliveryDate,
		SONumber:       do.SalesOrder.SONumber,
		Status:         do.Status,
		Items:          itemsRes,
	}, nil
}

func (s *salesServiceImpl) ListDeliveries(params helpers.PaginationParams) ([]dto.DOResponse, int64, error) {
	records, total, err := s.repo.ListDeliveries(params)
	if err != nil {
		return nil, 0, err
	}
	res := make([]dto.DOResponse, len(records))
	for i, r := range records {
		res[i] = dto.DOResponse{
			UUID:           r.UUID,
			DeliveryNumber: r.DeliveryNumber,
			DeliveryDate:   r.DeliveryDate,
			SONumber:       r.SalesOrder.SONumber,
			Status:         r.Status,
		}
	}
	return res, total, nil
}

// Sales Invoice (Finance Ledger Bookkeeping Integration)
func (s *salesServiceImpl) CreateInvoice(req dto.CreateSalesInvoiceRequest, createdByID *uint64) (*dto.SalesInvoiceResponse, error) {
	so, err := s.repo.GetSOByUUID(req.SalesOrderUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Sales Order not found")
	}

	inv := &entity.SalesInvoice{
		SalesOrderID:  so.ID,
		InvoiceNumber: req.InvoiceNumber,
		InvoiceDate:   req.InvoiceDate,
		DueDate:       req.DueDate,
		GrandTotal:    so.GrandTotal,
		Status:        "unpaid",
	}
	inv.UUID = helpers.GenerateUUID()
	inv.CreatedBy = createdByID

	err = s.repo.Transaction(func(tx *gorm.DB) error {
		if err := s.repo.CreateInvoice(tx, inv); err != nil {
			return err
		}

		// Double entry bookkeeping integration (Rule 63: Transactional)
		// Debit: Accounts Receivable (113000) for GrandTotal
		// Credit: Sales Revenue (411000) for GrandTotal
		journalReq := financeDto.CreateJournalRequest{
			Reference:   "sales",
			ReferenceID: &inv.ID,
			Notes:       "Sales Invoice: " + inv.InvoiceNumber + " to customer " + so.Customer.Name,
			Entries: []financeDto.JournalEntryRequest{
				{COACode: "113000", Debit: inv.GrandTotal, Credit: 0}, // Debit Accounts Receivable
				{COACode: "411000", Debit: 0, Credit: inv.GrandTotal}, // Credit Sales Revenue
			},
		}

		_, finErr := s.finSvc.PostJournalEntry(tx, journalReq, createdByID)
		return finErr
	})

	if err != nil {
		return nil, apperr.NewDatabaseError("Failed to create invoice and post ledger entries", err)
	}

	return &dto.SalesInvoiceResponse{
		UUID:          inv.UUID,
		InvoiceNumber: inv.InvoiceNumber,
		InvoiceDate:   inv.InvoiceDate,
		DueDate:       inv.DueDate,
		SONumber:      so.SONumber,
		GrandTotal:    inv.GrandTotal,
		Status:        inv.Status,
	}, nil
}

func (s *salesServiceImpl) GetInvoice(uuid string) (*dto.SalesInvoiceResponse, error) {
	inv, err := s.repo.GetInvoiceByUUID(uuid)
	if err != nil {
		return nil, err
	}
	return &dto.SalesInvoiceResponse{
		UUID:          inv.UUID,
		InvoiceNumber: inv.InvoiceNumber,
		InvoiceDate:   inv.InvoiceDate,
		DueDate:       inv.DueDate,
		SONumber:      inv.SalesOrder.SONumber,
		GrandTotal:    inv.GrandTotal,
		Status:        inv.Status,
	}, nil
}

func (s *salesServiceImpl) ListInvoices(params helpers.PaginationParams) ([]dto.SalesInvoiceResponse, int64, error) {
	records, total, err := s.repo.ListInvoices(params)
	if err != nil {
		return nil, 0, err
	}
	res := make([]dto.SalesInvoiceResponse, len(records))
	for i, r := range records {
		res[i] = dto.SalesInvoiceResponse{
			UUID:          r.UUID,
			InvoiceNumber: r.InvoiceNumber,
			InvoiceDate:   r.InvoiceDate,
			DueDate:       r.DueDate,
			SONumber:      r.SalesOrder.SONumber,
			GrandTotal:    r.GrandTotal,
			Status:        r.Status,
		}
	}
	return res, total, nil
}
