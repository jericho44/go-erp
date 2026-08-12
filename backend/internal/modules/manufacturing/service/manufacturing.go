package service

import (
	"fmt"
	"time"

	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	inventoryEntity "go-boilerplate/internal/modules/inventory/entity"
	inventoryRepo "go-boilerplate/internal/modules/inventory/repository"
	masterRepo "go-boilerplate/internal/modules/master/repository"
	"go-boilerplate/internal/modules/manufacturing/dto"
	"go-boilerplate/internal/modules/manufacturing/entity"
	"go-boilerplate/internal/modules/manufacturing/repository"
	settingsRepo "go-boilerplate/internal/modules/settings/repository"

	"gorm.io/gorm"
)

type ManufacturingService interface {
	// BOM
	CreateBOM(req dto.CreateBOMRequest, createdByID *uint64) (*dto.BOMResponse, error)
	GetBOM(uuid string) (*dto.BOMResponse, error)
	ListBOMs(params helpers.PaginationParams) ([]dto.BOMResponse, int64, error)
	DeleteBOM(uuid string, deletedByID *uint64) error

	// Production Orders
	CreateProductionOrder(req dto.CreateProductionOrderRequest, createdByID *uint64) (*dto.ProductionOrderResponse, error)
	GetProductionOrder(uuid string) (*dto.ProductionOrderResponse, error)
	ListProductionOrders(params helpers.PaginationParams) ([]dto.ProductionOrderResponse, int64, error)
	ExecuteProduction(uuid string, req dto.ExecuteProductionRequest, executedByID *uint64) (*dto.ProductionOrderResponse, error)
}

type manufacturingServiceImpl struct {
	repo       repository.ManufacturingRepository
	invRepo    inventoryRepo.InventoryRepository
	masterRepo masterRepo.MasterRepository
	seqRepo    settingsRepo.SettingsRepository
}

func NewManufacturingService(
	repo repository.ManufacturingRepository,
	invRepo inventoryRepo.InventoryRepository,
	masterRepo masterRepo.MasterRepository,
	seqRepo settingsRepo.SettingsRepository,
) ManufacturingService {
	return &manufacturingServiceImpl{
		repo:       repo,
		invRepo:    invRepo,
		masterRepo: masterRepo,
		seqRepo:    seqRepo,
	}
}

func (s *manufacturingServiceImpl) mapBOMResponse(bom *entity.BillOfMaterial) dto.BOMResponse {
	res := dto.BOMResponse{
		UUID:          bom.UUID,
		Code:          bom.Code,
		Name:          bom.Name,
		YieldQuantity: bom.YieldQuantity,
		Description:   bom.Description,
		Status:        bom.Status,
	}
	if bom.Product != nil {
		res.ProductUUID = bom.Product.UUID
		res.ProductName = bom.Product.Name
	}
	for _, item := range bom.Items {
		i := dto.BOMItemResponse{
			UUID:     item.UUID,
			Quantity: item.Quantity,
		}
		if item.Product != nil {
			i.ProductUUID = item.Product.UUID
			i.ProductName = item.Product.Name
			i.ProductSKU = item.Product.SKU
		}
		res.Items = append(res.Items, i)
	}
	return res
}

func (s *manufacturingServiceImpl) mapProductionOrderResponse(order *entity.ProductionOrder) dto.ProductionOrderResponse {
	res := dto.ProductionOrderResponse{
		UUID:            order.UUID,
		OrderNumber:     order.OrderNumber,
		OrderDate:       order.OrderDate,
		PlannedQuantity: order.PlannedQuantity,
		ActualQuantity:  order.ActualQuantity,
		Status:          order.Status,
		Notes:           order.Notes,
	}
	if order.BOM != nil {
		res.BOMUUID = order.BOM.UUID
		res.BOMName = order.BOM.Name
		if order.BOM.Product != nil {
			res.ProductUUID = order.BOM.Product.UUID
			res.ProductName = order.BOM.Product.Name
		}
	}
	for _, item := range order.Items {
		i := dto.ProductionItemResponse{
			UUID:            item.UUID,
			PlannedQuantity: item.PlannedQuantity,
			ActualQuantity:  item.ActualQuantity,
		}
		if item.Product != nil {
			i.ProductUUID = item.Product.UUID
			i.ProductName = item.Product.Name
			i.ProductSKU = item.Product.SKU
		}
		res.Items = append(res.Items, i)
	}
	return res
}

// CreateBOM creates a new Bill of Materials
func (s *manufacturingServiceImpl) CreateBOM(req dto.CreateBOMRequest, createdByID *uint64) (*dto.BOMResponse, error) {
	product, err := s.invRepo.GetProductByUUID(req.ProductUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Finished goods product not found")
	}

	bom := &entity.BillOfMaterial{
		ProductID:     product.ID,
		Code:          req.Code,
		Name:          req.Name,
		YieldQuantity: req.YieldQuantity,
		Description:   req.Description,
		Status:        "active",
	}
	bom.UUID = helpers.GenerateUUID()
	bom.CreatedBy = createdByID

	for _, it := range req.Items {
		material, err := s.invRepo.GetProductByUUID(it.ProductUUID)
		if err != nil {
			return nil, apperr.NewNotFoundError("Material product not found: " + it.ProductUUID)
		}
		bomItem := &entity.BOMItem{
			ProductID: material.ID,
			Quantity:  it.Quantity,
		}
		bomItem.UUID = helpers.GenerateUUID()
		bomItem.CreatedBy = createdByID
		bom.Items = append(bom.Items, bomItem)
	}

	if err := s.repo.CreateBOM(bom); err != nil {
		return nil, apperr.NewDatabaseError("Failed to create BOM", err)
	}

	created, err := s.repo.GetBOMByUUID(bom.UUID)
	if err != nil {
		return nil, err
	}
	res := s.mapBOMResponse(created)
	return &res, nil
}

func (s *manufacturingServiceImpl) GetBOM(uuid string) (*dto.BOMResponse, error) {
	bom, err := s.repo.GetBOMByUUID(uuid)
	if err != nil {
		return nil, apperr.NewNotFoundError("BOM not found")
	}
	res := s.mapBOMResponse(bom)
	return &res, nil
}

func (s *manufacturingServiceImpl) ListBOMs(params helpers.PaginationParams) ([]dto.BOMResponse, int64, error) {
	boms, total, err := s.repo.ListBOMs(params)
	if err != nil {
		return nil, 0, err
	}
	res := make([]dto.BOMResponse, len(boms))
	for i, b := range boms {
		bCopy := b
		res[i] = s.mapBOMResponse(&bCopy)
	}
	return res, total, nil
}

func (s *manufacturingServiceImpl) DeleteBOM(uuid string, deletedByID *uint64) error {
	bom, err := s.repo.GetBOMByUUID(uuid)
	if err != nil {
		return apperr.NewNotFoundError("BOM not found")
	}
	bom.DeletedBy = deletedByID
	return s.repo.DeleteBOM(bom)
}

// CreateProductionOrder creates a new work order from a BOM
func (s *manufacturingServiceImpl) CreateProductionOrder(req dto.CreateProductionOrderRequest, createdByID *uint64) (*dto.ProductionOrderResponse, error) {
	bom, err := s.repo.GetBOMByUUID(req.BOMUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("BOM not found")
	}

	var orderNumber string
	err = s.repo.Transaction(func(tx *gorm.DB) error {
		code, seqErr := s.seqRepo.GetNextSequence(tx, "production_order")
		if seqErr != nil {
			return seqErr
		}
		orderNumber = code
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Calculate per-run material quantities based on planned quantity vs yield
	multiplier := req.PlannedQuantity / bom.YieldQuantity

	order := &entity.ProductionOrder{
		BOMID:           bom.ID,
		OrderNumber:     orderNumber,
		OrderDate:       req.OrderDate,
		PlannedQuantity: req.PlannedQuantity,
		Status:          "draft",
		Notes:           req.Notes,
	}
	order.UUID = helpers.GenerateUUID()
	order.CreatedBy = createdByID

	for _, bomItem := range bom.Items {
		item := &entity.ProductionItem{
			ProductID:       bomItem.ProductID,
			PlannedQuantity: bomItem.Quantity * multiplier,
		}
		item.UUID = helpers.GenerateUUID()
		item.CreatedBy = createdByID
		order.Items = append(order.Items, item)
	}

	if err := s.repo.CreateProductionOrder(order); err != nil {
		return nil, apperr.NewDatabaseError("Failed to create production order", err)
	}

	created, err := s.repo.GetProductionOrderByUUID(order.UUID)
	if err != nil {
		return nil, err
	}
	res := s.mapProductionOrderResponse(created)
	return &res, nil
}

func (s *manufacturingServiceImpl) GetProductionOrder(uuid string) (*dto.ProductionOrderResponse, error) {
	order, err := s.repo.GetProductionOrderByUUID(uuid)
	if err != nil {
		return nil, apperr.NewNotFoundError("Production order not found")
	}
	res := s.mapProductionOrderResponse(order)
	return &res, nil
}

func (s *manufacturingServiceImpl) ListProductionOrders(params helpers.PaginationParams) ([]dto.ProductionOrderResponse, int64, error) {
	orders, total, err := s.repo.ListProductionOrders(params)
	if err != nil {
		return nil, 0, err
	}
	res := make([]dto.ProductionOrderResponse, len(orders))
	for i, o := range orders {
		oCopy := o
		res[i] = s.mapProductionOrderResponse(&oCopy)
	}
	return res, total, nil
}

// ExecuteProduction processes a production order:
// 1. Validates sufficient raw material stock
// 2. Deducts raw materials from warehouse (with StockMovement logs)
// 3. Adds finished goods to warehouse (with StockMovement logs)
// 4. Updates production order status to "completed"
func (s *manufacturingServiceImpl) ExecuteProduction(uuid string, req dto.ExecuteProductionRequest, executedByID *uint64) (*dto.ProductionOrderResponse, error) {
	order, err := s.repo.GetProductionOrderByUUID(uuid)
	if err != nil {
		return nil, apperr.NewNotFoundError("Production order not found")
	}
	if order.Status != "draft" && order.Status != "in_progress" {
		return nil, apperr.NewValidationError("Only draft or in-progress orders can be executed", nil)
	}

	warehouse, err := s.masterRepo.GetWarehouseByUUID(req.WarehouseUUID)
	if err != nil {
		return nil, apperr.NewNotFoundError("Warehouse not found")
	}

	// Calculate actual multiplier based on actual vs planned yield
	multiplier := req.ActualQuantity / order.BOM.YieldQuantity

	err = s.repo.Transaction(func(tx *gorm.DB) error {
		// 1. Deduct raw materials
		for _, item := range order.Items {
			actualConsumption := item.PlannedQuantity * multiplier / (order.PlannedQuantity / order.BOM.YieldQuantity)
			_ = actualConsumption // use planned for simplicity

			stock, stockErr := s.invRepo.GetStock(item.ProductID, warehouse.ID)
			if stockErr != nil {
				return fmt.Errorf("stock record not found for material product ID %d", item.ProductID)
			}
			if stock.Quantity < item.PlannedQuantity {
				return fmt.Errorf("insufficient stock for material product ID %d", item.ProductID)
			}

			// Deduct stock
			stock.Quantity -= item.PlannedQuantity
			if err := s.invRepo.SaveStock(tx, stock); err != nil {
				return err
			}

			// Log movement
			mv := &inventoryEntity.StockMovement{
				ProductID:     item.ProductID,
				WarehouseID:   warehouse.ID,
				ReferenceType: "production",
				ReferenceID:   order.ID,
				Quantity:      -item.PlannedQuantity,
				Balance:       stock.Quantity,
				MovementDate:  time.Now(),
			}
			mv.UUID = helpers.GenerateUUID()
			mv.CreatedBy = executedByID
			if err := s.invRepo.CreateMovement(tx, mv); err != nil {
				return err
			}

			// Update actual quantity
			item.ActualQuantity = item.PlannedQuantity
			if err := tx.Save(item).Error; err != nil {
				return err
			}
		}

		// 2. Add finished goods to stock
		finishedProduct, fpErr := s.invRepo.GetProductByUUID(order.BOM.Product.UUID)
		if fpErr != nil {
			return errors.New("finished goods product not found")
		}

		finishedStock, stockErr := s.invRepo.GetStock(finishedProduct.ID, warehouse.ID)
		if stockErr != nil {
			// Create stock record if it doesn't exist
			finishedStock = &inventoryEntity.Stock{
				ProductID:   finishedProduct.ID,
				WarehouseID: warehouse.ID,
				Quantity:    0,
			}
			finishedStock.UUID = helpers.GenerateUUID()
			finishedStock.CreatedBy = executedByID
		}
		finishedStock.Quantity += req.ActualQuantity
		if err := s.invRepo.SaveStock(tx, finishedStock); err != nil {
			return err
		}

		// Log finished goods movement
		mv := &inventoryEntity.StockMovement{
			ProductID:     finishedProduct.ID,
			WarehouseID:   warehouse.ID,
			ReferenceType: "production",
			ReferenceID:   order.ID,
			Quantity:      req.ActualQuantity,
			Balance:       finishedStock.Quantity,
			MovementDate:  time.Now(),
		}
		mv.UUID = helpers.GenerateUUID()
		mv.CreatedBy = executedByID
		if err := s.invRepo.CreateMovement(tx, mv); err != nil {
			return err
		}

		// 3. Update production order status
		order.Status = "completed"
		order.ActualQuantity = req.ActualQuantity
		order.UpdatedBy = executedByID
		return s.repo.UpdateProductionOrder(tx, order)
	})

	if err != nil {
		return nil, apperr.NewDatabaseError("Production execution failed", err)
	}

	return s.GetProductionOrder(uuid)
}
