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
	GetTrialBalance(c *gin.Context)
	GetIncomeStatement(c *gin.Context)
	GetBalanceSheet(c *gin.Context)

	// Downloads
	ExportInventoryCSV(c *gin.Context)
	ExportSalesCSV(c *gin.Context)
	ExportPurchaseCSV(c *gin.Context)
	ExportFinanceCSV(c *gin.Context)
	ExportReportExcel(c *gin.Context)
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

func (ctrl *reportControllerImpl) GetTrialBalance(c *gin.Context) {
	from := c.Query("from")
	to := c.Query("to")
	res, err := ctrl.svc.GetTrialBalance(from, to)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Trial Balance retrieved successfully", res)
}

func (ctrl *reportControllerImpl) GetIncomeStatement(c *gin.Context) {
	from := c.Query("from")
	to := c.Query("to")
	res, err := ctrl.svc.GetIncomeStatement(from, to)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Income Statement retrieved successfully", res)
}

func (ctrl *reportControllerImpl) GetBalanceSheet(c *gin.Context) {
	asOf := c.Query("as_of")
	res, err := ctrl.svc.GetBalanceSheet(asOf)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), string(apperr.ErrCodeSystem), nil)
		return
	}
	response.Success(c, http.StatusOK, "Balance Sheet retrieved successfully", res)
}

func (ctrl *reportControllerImpl) ExportReportExcel(c *gin.Context) {
	reportType := c.DefaultQuery("type", "trial_balance")
	var data []map[string]interface{}
	var err error

	switch reportType {
	case "inventory":
		data, err = ctrl.svc.GetInventoryReport()
	case "sales":
		data, err = ctrl.svc.GetSalesReport()
	case "purchase":
		data, err = ctrl.svc.GetPurchaseReport()
	case "trial_balance":
		data, err = ctrl.svc.GetTrialBalance(c.Query("from"), c.Query("to"))
	default:
		data, err = ctrl.svc.GetFinanceReport()
	}

	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	excelBytes, err := ctrl.svc.ExportReportToExcel(reportType, data)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	filename := fmt.Sprintf("%s_report.xlsx", reportType)
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", excelBytes)
}

