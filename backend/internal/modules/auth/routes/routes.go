package routes

import (
	cfg "go-boilerplate/internal/config"
	"go-boilerplate/internal/middleware"
	"go-boilerplate/internal/modules/auth/controller"
	authSvc "go-boilerplate/internal/modules/auth/service"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes sets up the routing mapping for authentication module
func RegisterRoutes(router *gin.RouterGroup, ctrl controller.AuthController, config *cfg.Config, aSvc authSvc.AuthService) {
	authGroup := router.Group("/auth")
	{
		authGroup.POST("/register", ctrl.Register)
		authGroup.POST("/login", ctrl.Login)
		authGroup.POST("/refresh", ctrl.RefreshToken)

		// Protected profile route
		authGroup.GET("/me", middleware.AuthRequired(config.JWT.Secret), ctrl.Me)
	}

	// User Management & RBAC
	users := router.Group("/users")
	users.Use(middleware.AuthRequired(config.JWT.Secret))
	{
		users.GET("", middleware.RequirePermission(aSvc, "users.view"), ctrl.ListUsers)
		users.GET("/:uuid", middleware.RequirePermission(aSvc, "users.view"), ctrl.GetUserDetail)
		users.PUT("/:uuid/status", middleware.RequirePermission(aSvc, "users.update"), ctrl.UpdateUserStatus)
		users.POST("/:uuid/roles", middleware.RequirePermission(aSvc, "users.update"), ctrl.AssignRoles)
		users.POST("/:uuid/permissions", middleware.RequirePermission(aSvc, "users.update"), ctrl.AssignPermissions)
	}

	roles := router.Group("/roles")
	roles.Use(middleware.AuthRequired(config.JWT.Secret))
	{
		roles.GET("", middleware.RequirePermission(aSvc, "roles.view"), ctrl.ListRoles)
	}

	permissions := router.Group("/permissions")
	permissions.Use(middleware.AuthRequired(config.JWT.Secret))
	{
		permissions.GET("", middleware.RequirePermission(aSvc, "permissions.view"), ctrl.ListPermissions)
	}
}

