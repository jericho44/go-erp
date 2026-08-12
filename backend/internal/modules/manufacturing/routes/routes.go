package routes

import (
	"go-boilerplate/internal/middleware"
	authSvc "go-boilerplate/internal/modules/auth/service"
	"go-boilerplate/internal/modules/manufacturing/controller"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, ctrl controller.ManufacturingController, authSvc authSvc.AuthService) {
	mfg := router.Group("/manufacturing")
	{
		// BOM
		bom := mfg.Group("/bom")
		{
			bom.POST("", middleware.RequirePermission(authSvc, "manufacturing.create"), ctrl.CreateBOM)
			bom.GET("", middleware.RequirePermission(authSvc, "manufacturing.view"), ctrl.ListBOMs)
			bom.GET("/:uuid", middleware.RequirePermission(authSvc, "manufacturing.view"), ctrl.GetBOM)
			bom.DELETE("/:uuid", middleware.RequirePermission(authSvc, "manufacturing.delete"), ctrl.DeleteBOM)
		}

		// Production Orders
		orders := mfg.Group("/orders")
		{
			orders.POST("", middleware.RequirePermission(authSvc, "manufacturing.create"), ctrl.CreateProductionOrder)
			orders.GET("", middleware.RequirePermission(authSvc, "manufacturing.view"), ctrl.ListProductionOrders)
			orders.GET("/:uuid", middleware.RequirePermission(authSvc, "manufacturing.view"), ctrl.GetProductionOrder)
			orders.POST("/:uuid/execute", middleware.RequirePermission(authSvc, "manufacturing.execute"), ctrl.ExecuteProduction)
		}
	}
}
