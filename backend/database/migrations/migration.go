package migrations

import (
	audit "go-boilerplate/internal/modules/audit/entity"
	auth "go-boilerplate/internal/modules/auth/entity"
	example "go-boilerplate/internal/modules/example/entity"
	company "go-boilerplate/internal/modules/company/entity"
	employee "go-boilerplate/internal/modules/employee/entity"
	master "go-boilerplate/internal/modules/master/entity"
	inventory "go-boilerplate/internal/modules/inventory/entity"
	purchase "go-boilerplate/internal/modules/purchase/entity"
	sales "go-boilerplate/internal/modules/sales/entity"
	finance "go-boilerplate/internal/modules/finance/entity"
	asset "go-boilerplate/internal/modules/asset/entity"
	manufacturing "go-boilerplate/internal/modules/manufacturing/entity"
	settings "go-boilerplate/internal/modules/settings/entity"
	"go-boilerplate/internal/logger"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// MigrateUp creates the tables and sets up relations
func MigrateUp(db *gorm.DB) error {
	logger.Info("Starting database migrations (up)...")

	// Migrate in dependent order
	err := db.AutoMigrate(
		&auth.User{},
		&auth.Role{},
		&auth.Permission{},
		&auth.UserRole{},
		&auth.RolePermission{},
		&auth.UserPermission{},
		&example.Example{},
		
		// Company Module
		&company.Company{},
		&company.Branch{},
		&company.Department{},
		&company.Position{},

		// Employee Module
		&employee.EmployeeProfile{},
		&employee.EmployeeContract{},
		&employee.EmployeeEducation{},
		&employee.EmployeeExperience{},
		&employee.EmployeeFamily{},
		&employee.EmployeeDocument{},

		// Master Data Module
		&master.Customer{},
		&master.Supplier{},
		&master.Category{},
		&master.Brand{},
		&master.Unit{},
		&master.Warehouse{},
		&master.Tax{},
		&master.Currency{},

		// Inventory Module
		&inventory.Product{},
		&inventory.Stock{},
		&inventory.StockAdjustment{},
		&inventory.StockAdjustmentItem{},
		&inventory.StockTransfer{},
		&inventory.StockTransferItem{},
		&inventory.StockMovement{},

		// Purchasing Module
		&purchase.PurchaseRequest{},
		&purchase.PurchaseRequestItem{},
		&purchase.PurchaseOrder{},
		&purchase.PurchaseOrderItem{},
		&purchase.GoodsReceipt{},
		&purchase.GoodsReceiptItem{},
		&purchase.PurchaseInvoice{},

		// Sales Module
		&sales.SalesQuotation{},
		&sales.SalesQuotationItem{},
		&sales.SalesOrder{},
		&sales.SalesOrderItem{},
		&sales.DeliveryOrder{},
		&sales.DeliveryOrderItem{},
		&sales.SalesInvoice{},

		// Finance Module
		&finance.ChartOfAccount{},
		&finance.CashAccount{},
		&finance.BankAccount{},
		&finance.Journal{},
		&finance.JournalEntry{},

		// Asset Module
		&asset.AssetCategory{},
		&asset.Asset{},
		&asset.AssetDepreciation{},

		// Settings Module
		&settings.NumberingSequence{},
		&settings.CompanyProfile{},
		&settings.SystemConfig{},

		// Manufacturing Module
		&manufacturing.BillOfMaterial{},
		&manufacturing.BOMItem{},
		&manufacturing.ProductionOrder{},
		&manufacturing.ProductionItem{},

		// Audit Module
		&audit.AuditLog{},
	)
	if err != nil {
		logger.Error("Database migrations (up) failed", zap.Error(err))
		return err
	}

	logger.Info("Database migrations (up) completed successfully.")
	return nil
}

// MigrateDown drops tables in reverse dependency order (Rollback support)
func MigrateDown(db *gorm.DB) error {
	logger.Info("Starting database migrations rollback (down)...")

	// Drop tables with dependencies first to avoid constraint violation errors
	tables := []interface{}{
		&audit.AuditLog{},

		&manufacturing.ProductionItem{},
		&manufacturing.ProductionOrder{},
		&manufacturing.BOMItem{},
		&manufacturing.BillOfMaterial{},

		&settings.SystemConfig{},
		&settings.CompanyProfile{},
		&settings.NumberingSequence{},

		&asset.AssetDepreciation{},
		&asset.Asset{},
		&asset.AssetCategory{},

		&finance.JournalEntry{},
		&finance.Journal{},
		&finance.BankAccount{},
		&finance.CashAccount{},
		&finance.ChartOfAccount{},

		&sales.SalesInvoice{},
		&sales.DeliveryOrderItem{},
		&sales.DeliveryOrder{},
		&sales.SalesOrderItem{},
		&sales.SalesOrder{},
		&sales.SalesQuotationItem{},
		&sales.SalesQuotation{},

		&purchase.PurchaseInvoice{},
		&purchase.GoodsReceiptItem{},
		&purchase.GoodsReceipt{},
		&purchase.PurchaseOrderItem{},
		&purchase.PurchaseOrder{},
		&purchase.PurchaseRequestItem{},
		&purchase.PurchaseRequest{},

		&inventory.StockMovement{},
		&inventory.StockTransferItem{},
		&inventory.StockTransfer{},
		&inventory.StockAdjustmentItem{},
		&inventory.StockAdjustment{},
		&inventory.Stock{},
		&inventory.Product{},

		&master.Currency{},
		&master.Tax{},
		&master.Warehouse{},
		&master.Unit{},
		&master.Brand{},
		&master.Category{},
		&master.Supplier{},
		&master.Customer{},

		&employee.EmployeeDocument{},
		&employee.EmployeeFamily{},
		&employee.EmployeeExperience{},
		&employee.EmployeeEducation{},
		&employee.EmployeeContract{},
		&employee.EmployeeProfile{},

		&company.Position{},
		&company.Department{},
		&company.Branch{},
		&company.Company{},

		&auth.UserPermission{},
		&auth.RolePermission{},
		&auth.UserRole{},
		&example.Example{},
		&auth.Permission{},
		&auth.Role{},
		&auth.User{},
	}

	for _, table := range tables {
		if err := db.Migrator().DropTable(table); err != nil {
			logger.Error("Failed to drop table", zap.Error(err))
			return err
		}
	}

	logger.Info("Database migrations rollback (down) completed successfully.")
	return nil
}
