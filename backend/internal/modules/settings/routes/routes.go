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
		settings.GET("/sequences", middleware.RequirePermission(authSvc, "settings.view"), ctrl.ListSequences)
		settings.PUT("/sequences/:module", middleware.RequirePermission(authSvc, "settings.update"), ctrl.UpdateSequence)
	}
}
