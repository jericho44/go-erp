package routes

import (
	"go-boilerplate/internal/middleware"
	authSvc "go-boilerplate/internal/modules/auth/service"
	"go-boilerplate/internal/modules/finance/controller"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, ctrl controller.FinanceController, authSvc authSvc.AuthService) {
	finance := router.Group("/finance")
	{
		// Chart of Accounts
		coa := finance.Group("/coa")
		{
			coa.POST("", middleware.RequirePermission(authSvc, "finance.create"), ctrl.CreateCOA)
			coa.GET("", middleware.RequirePermission(authSvc, "finance.view"), ctrl.ListCOA)
			coa.GET("/:uuid", middleware.RequirePermission(authSvc, "finance.view"), ctrl.GetCOA)
			coa.DELETE("/:uuid", middleware.RequirePermission(authSvc, "finance.delete"), ctrl.DeleteCOA)
		}

		// Cash Account
		cash := finance.Group("/cash")
		{
			cash.POST("", middleware.RequirePermission(authSvc, "finance.create"), ctrl.CreateCash)
			cash.GET("", middleware.RequirePermission(authSvc, "finance.view"), ctrl.ListCash)
		}

		// Bank Account
		bank := finance.Group("/bank")
		{
			bank.POST("", middleware.RequirePermission(authSvc, "finance.create"), ctrl.CreateBank)
			bank.GET("", middleware.RequirePermission(authSvc, "finance.view"), ctrl.ListBank)
		}

		// Journals
		journals := finance.Group("/journals")
		{
			journals.POST("", middleware.RequirePermission(authSvc, "finance.create"), ctrl.PostJournal)
			journals.GET("", middleware.RequirePermission(authSvc, "finance.view"), ctrl.ListJournals)
			journals.GET("/:uuid", middleware.RequirePermission(authSvc, "finance.view"), ctrl.GetJournal)
		}
	}
}
