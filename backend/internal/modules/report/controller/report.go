package controller

import (
	"encoding/csv"
	"fmt"
	"net/http"

	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/modules/report/service"
	"go-boilerplate/internal/response"

	"github.com/gin-gonic/gin"
)

type ReportController interface {
	GetDashboard(c *gin.Context)
	GetInventoryReport(c *gin.Context)
	GetSalesReport(c *gin.Context)
	GetPurchaseReport(c *gin.Context)
	GetFinanceReport(c *gin.Context)

	// CSV downloads
	ExportInventoryCSV(c *gin.Context)
	ExportSalesCSV(c *gin.Context)
	ExportPurchaseCSV(c *gin.Context)
	ExportFinanceCSV(c *gin.Context)
}

type reportControllerImpl struct {
	svc service.ReportService
}

func NewReportController(svc service.ReportService) ReportController {
	return &reportControllerImpl{svc: svc}
}

func (ctrl *reportControllerImpl) GetDashboard(c *gin.Context) {
	res, err := ctrl.svc.GetDashboardKPI()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Dashboard statistics retrieved successfully", res)
}

func (ctrl *reportControllerImpl) GetInventoryReport(c *gin.Context) {
	res, err := ctrl.svc.GetInventoryReport()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Inventory report data retrieved successfully", res)
}

func (ctrl *reportControllerImpl) GetSalesReport(c *gin.Context) {
	res, err := ctrl.svc.GetSalesReport()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Sales report data retrieved successfully", res)
}

func (ctrl *reportControllerImpl) GetPurchaseReport(c *gin.Context) {
	res, err := ctrl.svc.GetPurchaseReport()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Purchase report data retrieved successfully", res)
}

func (ctrl *reportControllerImpl) GetFinanceReport(c *gin.Context) {
	res, err := ctrl.svc.GetFinanceReport()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Finance report data retrieved successfully", res)
}

// CSV Exports
func (ctrl *reportControllerImpl) ExportInventoryCSV(c *gin.Context) {
	res, err := ctrl.svc.GetInventoryReport()
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	c.Header("Content-Disposition", "attachment; filename=inventory_report.csv")
	c.Header("Content-Type", "text/csv")

	writer := csv.NewWriter(c.Writer)
	_ = writer.Write([]string{"SKU", "Product Name", "Category", "Warehouse", "Quantity", "Purchase Price", "Valuation"})

	for _, row := range res {
		_ = writer.Write([]string{
			fmt.Sprintf("%v", row["sku"]),
			fmt.Sprintf("%v", row["name"]),
			fmt.Sprintf("%v", row["category_name"]),
			fmt.Sprintf("%v", row["warehouse_name"]),
			fmt.Sprintf("%v", row["quantity"]),
			fmt.Sprintf("%v", row["purchase_price"]),
			fmt.Sprintf("%v", row["valuation"]),
		})
	}
	writer.Flush()
}

func (ctrl *reportControllerImpl) ExportSalesCSV(c *gin.Context) {
	res, err := ctrl.svc.GetSalesReport()
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	c.Header("Content-Disposition", "attachment; filename=sales_report.csv")
	c.Header("Content-Type", "text/csv")

	writer := csv.NewWriter(c.Writer)
	_ = writer.Write([]string{"SO Number", "SO Date", "Customer", "Grand Total", "Status"})

	for _, row := range res {
		_ = writer.Write([]string{
			fmt.Sprintf("%v", row["so_number"]),
			fmt.Sprintf("%v", row["so_date"]),
			fmt.Sprintf("%v", row["customer_name"]),
			fmt.Sprintf("%v", row["grand_total"]),
			fmt.Sprintf("%v", row["status"]),
		})
	}
	writer.Flush()
}

func (ctrl *reportControllerImpl) ExportPurchaseCSV(c *gin.Context) {
	res, err := ctrl.svc.GetPurchaseReport()
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	c.Header("Content-Disposition", "attachment; filename=purchase_report.csv")
	c.Header("Content-Type", "text/csv")

	writer := csv.NewWriter(c.Writer)
	_ = writer.Write([]string{"PO Number", "PO Date", "Supplier", "Grand Total", "Status"})

	for _, row := range res {
		_ = writer.Write([]string{
			fmt.Sprintf("%v", row["po_number"]),
			fmt.Sprintf("%v", row["po_date"]),
			fmt.Sprintf("%v", row["supplier_name"]),
			fmt.Sprintf("%v", row["grand_total"]),
			fmt.Sprintf("%v", row["status"]),
		})
	}
	writer.Flush()
}

func (ctrl *reportControllerImpl) ExportFinanceCSV(c *gin.Context) {
	res, err := ctrl.svc.GetFinanceReport()
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	c.Header("Content-Disposition", "attachment; filename=finance_report.csv")
	c.Header("Content-Type", "text/csv")

	writer := csv.NewWriter(c.Writer)
	_ = writer.Write([]string{"Account Code", "Account Name", "Account Type", "Balance", "Status"})

	for _, row := range res {
		_ = writer.Write([]string{
			fmt.Sprintf("%v", row["code"]),
			fmt.Sprintf("%v", row["name"]),
			fmt.Sprintf("%v", row["type"]),
			fmt.Sprintf("%v", row["balance"]),
			fmt.Sprintf("%v", row["status"]),
		})
	}
	writer.Flush()
}
