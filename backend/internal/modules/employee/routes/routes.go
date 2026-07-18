package routes

import (
	"go-boilerplate/internal/middleware"
	authSvc "go-boilerplate/internal/modules/auth/service"
	"go-boilerplate/internal/modules/employee/controller"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, ctrl controller.EmployeeController, authSvc authSvc.AuthService) {
	employees := router.Group("/employees")
	{
		employees.POST("", middleware.RequirePermission(authSvc, "employee.create"), ctrl.CreateProfile)
		employees.GET("", middleware.RequirePermission(authSvc, "employee.view"), ctrl.ListProfiles)
		employees.GET("/:uuid", middleware.RequirePermission(authSvc, "employee.view"), ctrl.GetProfile)
		employees.PUT("/:uuid", middleware.RequirePermission(authSvc, "employee.update"), ctrl.UpdateProfile)
		employees.DELETE("/:uuid", middleware.RequirePermission(authSvc, "employee.delete"), ctrl.DeleteProfile)

		// Contracts
		employees.POST("/:uuid/contracts", middleware.RequirePermission(authSvc, "employee.create"), ctrl.AddContract)
		employees.GET("/:uuid/contracts", middleware.RequirePermission(authSvc, "employee.view"), ctrl.ListContracts)

		// Educations
		employees.POST("/:uuid/educations", middleware.RequirePermission(authSvc, "employee.create"), ctrl.AddEducation)
		employees.GET("/:uuid/educations", middleware.RequirePermission(authSvc, "employee.view"), ctrl.ListEducations)

		// Experiences
		employees.POST("/:uuid/experiences", middleware.RequirePermission(authSvc, "employee.create"), ctrl.AddExperience)
		employees.GET("/:uuid/experiences", middleware.RequirePermission(authSvc, "employee.view"), ctrl.ListExperiences)

		// Families
		employees.POST("/:uuid/families", middleware.RequirePermission(authSvc, "employee.create"), ctrl.AddFamily)
		employees.GET("/:uuid/families", middleware.RequirePermission(authSvc, "employee.view"), ctrl.ListFamily)

		// Documents
		employees.POST("/:uuid/documents", middleware.RequirePermission(authSvc, "employee.create"), ctrl.AddDocument)
		employees.GET("/:uuid/documents", middleware.RequirePermission(authSvc, "employee.view"), ctrl.ListDocuments)
	}
}
