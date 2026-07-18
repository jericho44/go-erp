package service

import (
	"gorm.io/gorm"
)

type ReportService interface {
	GetDashboardKPI() (map[string]interface{}, error)
	GetInventoryReport() ([]map[string]interface{}, error)
	GetSalesReport() ([]map[string]interface{}, error)
	GetPurchaseReport() ([]map[string]interface{}, error)
	GetFinanceReport() ([]map[string]interface{}, error)
}

type reportServiceImpl struct {
	db *gorm.DB
}

func NewReportService(db *gorm.DB) ReportService {
	return &reportServiceImpl{db: db}
}

func (s *reportServiceImpl) GetDashboardKPI() (map[string]interface{}, error) {
	var salesCount int64
	var salesTotal float64
	s.db.Table("sales_orders").Where("deleted_at IS NULL").Count(&salesCount)
	s.db.Table("sales_orders").Where("deleted_at IS NULL").Select("COALESCE(SUM(grand_total), 0)").Scan(&salesTotal)

	var purchaseCount int64
	var purchaseTotal float64
	s.db.Table("purchase_orders").Where("deleted_at IS NULL").Count(&purchaseCount)
	s.db.Table("purchase_orders").Where("deleted_at IS NULL").Select("COALESCE(SUM(grand_total), 0)").Scan(&purchaseTotal)

	var stockCount int64
	s.db.Table("stocks").Where("deleted_at IS NULL").Select("COALESCE(SUM(quantity), 0)").Scan(&stockCount)

	var activeEmployees int64
	s.db.Table("employee_profiles").Where("status = 'active' AND deleted_at IS NULL").Count(&activeEmployees)

	// Low stock warnings (products with quantity < 10)
	type LowStock struct {
		SKU      string  `json:"sku"`
		Name     string  `json:"name"`
		Quantity float64 `json:"quantity"`
	}
	var lowStocks []LowStock
	s.db.Table("stocks").
		Select("products.sku, products.name, stocks.quantity").
		Joins("join products on products.id = stocks.product_id").
		Where("stocks.quantity < 10 AND stocks.deleted_at IS NULL").
		Limit(5).
		Scan(&lowStocks)

	return map[string]interface{}{
		"sales_count":      salesCount,
		"sales_total":      salesTotal,
		"purchase_count":   purchaseCount,
		"purchase_total":   purchaseTotal,
		"stock_items":      stockCount,
		"employees_count":  activeEmployees,
		"low_stock_alerts": lowStocks,
		"recent_activities": []map[string]interface{}{
			{"activity": "Sales Order created", "time": "Just now"},
			{"activity": "Inventory stock adjustment approved", "time": "1 hour ago"},
			{"activity": "New employee profile registered", "time": "3 hours ago"},
			{"activity": "Depreciation posted for machinery", "time": "1 day ago"},
		},
	}, nil
}

func (s *reportServiceImpl) GetInventoryReport() ([]map[string]interface{}, error) {
	var results []map[string]interface{}
	err := s.db.Table("stocks").
		Select("products.sku, products.name, categories.name as category_name, warehouses.name as warehouse_name, stocks.quantity, products.purchase_price, (stocks.quantity * products.purchase_price) as valuation").
		Joins("join products on products.id = stocks.product_id").
		Joins("join categories on categories.id = products.category_id").
		Joins("join warehouses on warehouses.id = stocks.warehouse_id").
		Where("stocks.deleted_at IS NULL").
		Scan(&results).Error
	return results, err
}

func (s *reportServiceImpl) GetSalesReport() ([]map[string]interface{}, error) {
	var results []map[string]interface{}
	err := s.db.Table("sales_orders").
		Select("sales_orders.so_number, sales_orders.so_date, customers.name as customer_name, sales_orders.grand_total, sales_orders.status").
		Joins("join customers on customers.id = sales_orders.customer_id").
		Where("sales_orders.deleted_at IS NULL").
		Scan(&results).Error
	return results, err
}

func (s *reportServiceImpl) GetPurchaseReport() ([]map[string]interface{}, error) {
	var results []map[string]interface{}
	err := s.db.Table("purchase_orders").
		Select("purchase_orders.po_number, purchase_orders.po_date, suppliers.name as supplier_name, purchase_orders.grand_total, purchase_orders.status").
		Joins("join suppliers on suppliers.id = purchase_orders.supplier_id").
		Where("purchase_orders.deleted_at IS NULL").
		Scan(&results).Error
	return results, err
}

func (s *reportServiceImpl) GetFinanceReport() ([]map[string]interface{}, error) {
	var results []map[string]interface{}
	err := s.db.Table("chart_of_accounts").
		Select("code, name, type, balance, status").
		Where("deleted_at IS NULL").
		Order("code asc").
		Scan(&results).Error
	return results, err
}
