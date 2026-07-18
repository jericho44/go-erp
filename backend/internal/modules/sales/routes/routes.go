package routes

import (
	"go-boilerplate/internal/middleware"
	authSvc "go-boilerplate/internal/modules/auth/service"
	"go-boilerplate/internal/modules/sales/controller"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, ctrl controller.SalesController, authSvc authSvc.AuthService) {
	sales := router.Group("/sales")
	{
		// SQ
		quotations := sales.Group("/quotations")
		{
			quotations.POST("", middleware.RequirePermission(authSvc, "sales.create"), ctrl.CreateSQ)
			quotations.GET("", middleware.RequirePermission(authSvc, "sales.view"), ctrl.ListSQ)
			quotations.GET("/:uuid", middleware.RequirePermission(authSvc, "sales.view"), ctrl.GetSQ)
			quotations.POST("/:uuid/accept", middleware.RequirePermission(authSvc, "sales.update"), ctrl.AcceptSQ)
		}

		// SO
		orders := sales.Group("/orders")
		{
			orders.POST("", middleware.RequirePermission(authSvc, "sales.create"), ctrl.CreateSO)
			orders.GET("", middleware.RequirePermission(authSvc, "sales.view"), ctrl.ListSO)
			orders.GET("/:uuid", middleware.RequirePermission(authSvc, "sales.view"), ctrl.GetSO)
		}

		// Delivery Orders
		deliveries := sales.Group("/deliveries")
		{
			deliveries.POST("", middleware.RequirePermission(authSvc, "sales.create"), ctrl.CreateDelivery)
			deliveries.GET("", middleware.RequirePermission(authSvc, "sales.view"), ctrl.ListDeliveries)
			deliveries.GET("/:uuid", middleware.RequirePermission(authSvc, "sales.view"), ctrl.GetDelivery)
		}

		// Invoices
		invoices := sales.Group("/invoices")
		{
			invoices.POST("", middleware.RequirePermission(authSvc, "sales.create"), ctrl.CreateInvoice)
			invoices.GET("", middleware.RequirePermission(authSvc, "sales.view"), ctrl.ListInvoices)
			invoices.GET("/:uuid", middleware.RequirePermission(authSvc, "sales.view"), ctrl.GetInvoice)
		}
	}
}
