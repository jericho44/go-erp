package routes

import (
	cfg "go-boilerplate/internal/config"
	"go-boilerplate/internal/middleware"
	"go-boilerplate/internal/modules/auth/controller"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes sets up the routing mapping for authentication module
func RegisterRoutes(router *gin.RouterGroup, ctrl controller.AuthController, config *cfg.Config) {
	authGroup := router.Group("/auth")
	{
		authGroup.POST("/register", ctrl.Register)
		authGroup.POST("/login", ctrl.Login)
		authGroup.POST("/refresh", ctrl.RefreshToken)

		// Protected profile route
		authGroup.GET("/me", middleware.AuthRequired(config.JWT.Secret), ctrl.Me)
	}
}
