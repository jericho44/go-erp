package routes

import (
	"go-boilerplate/internal/middleware"
	authSvc "go-boilerplate/internal/modules/auth/service"
	"go-boilerplate/internal/modules/report/controller"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, ctrl controller.ReportController, authSvc authSvc.AuthService) {
	// Dashboard endpoints
	router.GET("/dashboard/statistics", middleware.RequirePermission(authSvc, "report.view"), ctrl.GetDashboard)

	// Report listings
	reports := router.Group("/reports")
	{
		reports.GET("/inventory", middleware.RequirePermission(authSvc, "report.view"), ctrl.GetInventoryReport)
		reports.GET("/sales", middleware.RequirePermission(authSvc, "report.view"), ctrl.GetSalesReport)
		reports.GET("/purchase", middleware.RequirePermission(authSvc, "report.view"), ctrl.GetPurchaseReport)
		reports.GET("/finance", middleware.RequirePermission(authSvc, "report.view"), ctrl.GetFinanceReport)
		reports.GET("/trial-balance", middleware.RequirePermission(authSvc, "report.view"), ctrl.GetTrialBalance)
		reports.GET("/income-statement", middleware.RequirePermission(authSvc, "report.view"), ctrl.GetIncomeStatement)
		reports.GET("/balance-sheet", middleware.RequirePermission(authSvc, "report.view"), ctrl.GetBalanceSheet)

		// Exports
		reports.GET("/inventory/export", middleware.RequirePermission(authSvc, "report.view"), ctrl.ExportInventoryCSV)
		reports.GET("/sales/export", middleware.RequirePermission(authSvc, "report.view"), ctrl.ExportSalesCSV)
		reports.GET("/purchase/export", middleware.RequirePermission(authSvc, "report.view"), ctrl.ExportPurchaseCSV)
		reports.GET("/finance/export", middleware.RequirePermission(authSvc, "report.view"), ctrl.ExportFinanceCSV)
		reports.GET("/excel/export", middleware.RequirePermission(authSvc, "report.view"), ctrl.ExportReportExcel)
	}
}

