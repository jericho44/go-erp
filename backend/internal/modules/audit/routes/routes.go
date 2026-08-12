package routes

import (
	"go-boilerplate/internal/middleware"
	authSvc "go-boilerplate/internal/modules/auth/service"
	"go-boilerplate/internal/modules/audit/controller"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, ctrl controller.AuditController, authSvc authSvc.AuthService) {
	audit := router.Group("/audit")
	{
		audit.GET("/logs", middleware.RequirePermission(authSvc, "audit.view"), ctrl.ListLogs)
		audit.GET("/logs/:uuid", middleware.RequirePermission(authSvc, "audit.view"), ctrl.GetLog)
	}
}
