package routes

import (
	"go-boilerplate/internal/middleware"
	authSvc "go-boilerplate/internal/modules/auth/service"
	"go-boilerplate/internal/modules/asset/controller"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, ctrl controller.AssetController, authSvc authSvc.AuthService) {
	assets := router.Group("/assets")
	{
		// Categories
		categories := assets.Group("/categories")
		{
			categories.POST("", middleware.RequirePermission(authSvc, "asset.create"), ctrl.CreateCategory)
			categories.GET("", middleware.RequirePermission(authSvc, "asset.view"), ctrl.ListCategories)
		}

		// Assets
		records := assets.Group("/records")
		{
			records.POST("", middleware.RequirePermission(authSvc, "asset.create"), ctrl.CreateAsset)
			records.GET("", middleware.RequirePermission(authSvc, "asset.view"), ctrl.ListAssets)
			records.GET("/:uuid", middleware.RequirePermission(authSvc, "asset.view"), ctrl.GetAsset)
			records.POST("/:uuid/depreciate", middleware.RequirePermission(authSvc, "asset.update"), ctrl.CalculateDepreciation)
			records.GET("/:uuid/depreciations", middleware.RequirePermission(authSvc, "asset.view"), ctrl.ListDepreciations)
		}
	}
}
