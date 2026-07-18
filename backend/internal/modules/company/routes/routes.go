package routes

import (
	"go-boilerplate/internal/middleware"
	authSvc "go-boilerplate/internal/modules/auth/service"
	"go-boilerplate/internal/modules/company/controller"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, ctrl controller.CompanyController, authSvc authSvc.AuthService) {
	companyGroup := router.Group("/company")
	{
		companyGroup.GET("", middleware.RequirePermission(authSvc, "company.view"), ctrl.GetCompany)
		companyGroup.POST("", middleware.RequirePermission(authSvc, "company.update"), ctrl.UpdateCompany)
		companyGroup.GET("/profile", middleware.RequirePermission(authSvc, "company.view"), ctrl.GetCompany)
		companyGroup.PUT("/profile", middleware.RequirePermission(authSvc, "company.update"), ctrl.UpdateCompany)

		// Branch
		branches := companyGroup.Group("/branches")
		{
			branches.POST("", middleware.RequirePermission(authSvc, "company.create"), ctrl.CreateBranch)
			branches.GET("", middleware.RequirePermission(authSvc, "company.view"), ctrl.ListBranches)
			branches.GET("/:uuid", middleware.RequirePermission(authSvc, "company.view"), ctrl.GetBranch)
			branches.PUT("/:uuid", middleware.RequirePermission(authSvc, "company.update"), ctrl.UpdateBranch)
			branches.DELETE("/:uuid", middleware.RequirePermission(authSvc, "company.delete"), ctrl.DeleteBranch)
		}

		// Department
		depts := companyGroup.Group("/departments")
		{
			depts.POST("", middleware.RequirePermission(authSvc, "company.create"), ctrl.CreateDepartment)
			depts.GET("", middleware.RequirePermission(authSvc, "company.view"), ctrl.ListDepartments)
			depts.GET("/:uuid", middleware.RequirePermission(authSvc, "company.view"), ctrl.GetDepartment)
			depts.PUT("/:uuid", middleware.RequirePermission(authSvc, "company.update"), ctrl.UpdateDepartment)
			depts.DELETE("/:uuid", middleware.RequirePermission(authSvc, "company.delete"), ctrl.DeleteDepartment)
		}

		// Position
		positions := companyGroup.Group("/positions")
		{
			positions.POST("", middleware.RequirePermission(authSvc, "company.create"), ctrl.CreatePosition)
			positions.GET("", middleware.RequirePermission(authSvc, "company.view"), ctrl.ListPositions)
			positions.GET("/:uuid", middleware.RequirePermission(authSvc, "company.view"), ctrl.GetPosition)
			positions.PUT("/:uuid", middleware.RequirePermission(authSvc, "company.update"), ctrl.UpdatePosition)
			positions.DELETE("/:uuid", middleware.RequirePermission(authSvc, "company.delete"), ctrl.DeletePosition)
		}
	}
}
