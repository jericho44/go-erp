package routes

import (
	"go-boilerplate/internal/middleware"
	authSvc "go-boilerplate/internal/modules/auth/service"
	"go-boilerplate/internal/modules/inventory/controller"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, ctrl controller.InventoryController, authSvc authSvc.AuthService) {
	inventory := router.Group("/inventory")
	{
		// Products
		products := inventory.Group("/products")
		{
			products.POST("", middleware.RequirePermission(authSvc, "inventory.create"), ctrl.CreateProduct)
			products.GET("", middleware.RequirePermission(authSvc, "inventory.view"), ctrl.ListProducts)
			products.GET("/:uuid", middleware.RequirePermission(authSvc, "inventory.view"), ctrl.GetProduct)
			products.PUT("/:uuid", middleware.RequirePermission(authSvc, "inventory.update"), ctrl.UpdateProduct)
			products.DELETE("/:uuid", middleware.RequirePermission(authSvc, "inventory.delete"), ctrl.DeleteProduct)
			products.GET("/:uuid/movements", middleware.RequirePermission(authSvc, "inventory.view"), ctrl.ListMovements)
		}

		// Stock check
		inventory.GET("/stock", middleware.RequirePermission(authSvc, "inventory.view"), ctrl.GetStock)

		// Stock Adjustments
		adjustments := inventory.Group("/adjustments")
		{
			adjustments.POST("", middleware.RequirePermission(authSvc, "inventory.create"), ctrl.CreateAdjustment)
			adjustments.GET("", middleware.RequirePermission(authSvc, "inventory.view"), ctrl.ListAdjustments)
			adjustments.GET("/:uuid", middleware.RequirePermission(authSvc, "inventory.view"), ctrl.GetAdjustment)
			adjustments.POST("/:uuid/approve", middleware.RequirePermission(authSvc, "inventory.update"), ctrl.ApproveAdjustment)
		}

		// Stock Transfers
		transfers := inventory.Group("/transfers")
		{
			transfers.POST("", middleware.RequirePermission(authSvc, "inventory.create"), ctrl.CreateTransfer)
			transfers.GET("", middleware.RequirePermission(authSvc, "inventory.view"), ctrl.ListTransfers)
			transfers.GET("/:uuid", middleware.RequirePermission(authSvc, "inventory.view"), ctrl.GetTransfer)
			transfers.POST("/:uuid/approve", middleware.RequirePermission(authSvc, "inventory.update"), ctrl.ApproveTransfer)
		}
	}
}
