package routes

import (
	"go-boilerplate/internal/middleware"
	authSvc "go-boilerplate/internal/modules/auth/service"
	"go-boilerplate/internal/modules/settings/controller"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, ctrl controller.SettingsController, authSvc authSvc.AuthService) {
	settings := router.Group("/settings")
	{
		// Numbering Sequences
		settings.GET("/sequences", middleware.RequirePermission(authSvc, "settings.view"), ctrl.ListSequences)
		settings.PUT("/sequences/:module", middleware.RequirePermission(authSvc, "settings.update"), ctrl.UpdateSequence)

		// Company Profile
		settings.GET("/company", middleware.RequirePermission(authSvc, "settings.view"), ctrl.GetCompanyProfile)
		settings.PUT("/company", middleware.RequirePermission(authSvc, "settings.update"), ctrl.UpdateCompanyProfile)
		settings.POST("/company/logo", middleware.RequirePermission(authSvc, "settings.update"), ctrl.UploadCompanyLogo)

		// System Config
		settings.GET("/config", middleware.RequirePermission(authSvc, "settings.view"), ctrl.ListSystemConfigs)
		settings.POST("/config", middleware.RequirePermission(authSvc, "settings.update"), ctrl.UpsertSystemConfig)
		settings.PUT("/config/:key", middleware.RequirePermission(authSvc, "settings.update"), ctrl.UpdateSystemConfigValue)
	}
}

