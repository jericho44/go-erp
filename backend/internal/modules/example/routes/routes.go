package routes

import (
	"go-boilerplate/internal/modules/example/controller"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes sets up the routing mapping for the example CRUD module
func RegisterRoutes(router *gin.RouterGroup, ctrl controller.ExampleController) {
	examplesGroup := router.Group("/examples")
	{
		examplesGroup.POST("", ctrl.Create)
		examplesGroup.GET("", ctrl.List)
		examplesGroup.GET("/:uuid", ctrl.Get)
		examplesGroup.PUT("/:uuid", ctrl.Update)
		examplesGroup.DELETE("/:uuid", ctrl.Delete)
	}
}
