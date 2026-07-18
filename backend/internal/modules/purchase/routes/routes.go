package routes

import (
	"go-boilerplate/internal/middleware"
	authSvc "go-boilerplate/internal/modules/auth/service"
	"go-boilerplate/internal/modules/purchase/controller"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, ctrl controller.PurchaseController, authSvc authSvc.AuthService) {
	purchasing := router.Group("/purchasing")
	{
		// PR
		requests := purchasing.Group("/requests")
		{
			requests.POST("", middleware.RequirePermission(authSvc, "purchase.create"), ctrl.CreatePR)
			requests.GET("", middleware.RequirePermission(authSvc, "purchase.view"), ctrl.ListPR)
			requests.GET("/:uuid", middleware.RequirePermission(authSvc, "purchase.view"), ctrl.GetPR)
			requests.POST("/:uuid/approve", middleware.RequirePermission(authSvc, "purchase.update"), ctrl.ApprovePR)
		}

		// PO
		orders := purchasing.Group("/orders")
		{
			orders.POST("", middleware.RequirePermission(authSvc, "purchase.create"), ctrl.CreatePO)
			orders.GET("", middleware.RequirePermission(authSvc, "purchase.view"), ctrl.ListPO)
			orders.GET("/:uuid", middleware.RequirePermission(authSvc, "purchase.view"), ctrl.GetPO)
		}

		// Goods Receipts
		receipts := purchasing.Group("/receipts")
		{
			receipts.POST("", middleware.RequirePermission(authSvc, "purchase.create"), ctrl.CreateReceipt)
			receipts.GET("", middleware.RequirePermission(authSvc, "purchase.view"), ctrl.ListReceipts)
			receipts.GET("/:uuid", middleware.RequirePermission(authSvc, "purchase.view"), ctrl.GetReceipt)
		}

		// Invoices
		invoices := purchasing.Group("/invoices")
		{
			invoices.POST("", middleware.RequirePermission(authSvc, "purchase.create"), ctrl.CreateInvoice)
			invoices.GET("", middleware.RequirePermission(authSvc, "purchase.view"), ctrl.ListInvoices)
			invoices.GET("/:uuid", middleware.RequirePermission(authSvc, "purchase.view"), ctrl.GetInvoice)
		}
	}
}
