package routes

import (
	"go-boilerplate/internal/middleware"
	authSvc "go-boilerplate/internal/modules/auth/service"
	"go-boilerplate/internal/modules/master/controller"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, ctrl controller.MasterController, authSvc authSvc.AuthService) {
	master := router.Group("/master")
	{
		// Customers
		customers := master.Group("/customers")
		{
			customers.POST("", middleware.RequirePermission(authSvc, "master.create"), ctrl.CreateCustomer)
			customers.GET("", middleware.RequirePermission(authSvc, "master.view"), ctrl.ListCustomers)
			customers.GET("/:uuid", middleware.RequirePermission(authSvc, "master.view"), ctrl.GetCustomer)
			customers.PUT("/:uuid", middleware.RequirePermission(authSvc, "master.update"), ctrl.UpdateCustomer)
			customers.DELETE("/:uuid", middleware.RequirePermission(authSvc, "master.delete"), ctrl.DeleteCustomer)
		}

		// Suppliers
		suppliers := master.Group("/suppliers")
		{
			suppliers.POST("", middleware.RequirePermission(authSvc, "master.create"), ctrl.CreateSupplier)
			suppliers.GET("", middleware.RequirePermission(authSvc, "master.view"), ctrl.ListSuppliers)
			suppliers.GET("/:uuid", middleware.RequirePermission(authSvc, "master.view"), ctrl.GetSupplier)
			suppliers.PUT("/:uuid", middleware.RequirePermission(authSvc, "master.update"), ctrl.UpdateSupplier)
			suppliers.DELETE("/:uuid", middleware.RequirePermission(authSvc, "master.delete"), ctrl.DeleteSupplier)
		}

		// Categories
		categories := master.Group("/categories")
		{
			categories.POST("", middleware.RequirePermission(authSvc, "master.create"), ctrl.CreateCategory)
			categories.GET("", middleware.RequirePermission(authSvc, "master.view"), ctrl.ListCategories)
			categories.GET("/:uuid", middleware.RequirePermission(authSvc, "master.view"), ctrl.GetCategory)
			categories.PUT("/:uuid", middleware.RequirePermission(authSvc, "master.update"), ctrl.UpdateCategory)
			categories.DELETE("/:uuid", middleware.RequirePermission(authSvc, "master.delete"), ctrl.DeleteCategory)
		}

		// Brands
		brands := master.Group("/brands")
		{
			brands.POST("", middleware.RequirePermission(authSvc, "master.create"), ctrl.CreateBrand)
			brands.GET("", middleware.RequirePermission(authSvc, "master.view"), ctrl.ListBrands)
			brands.GET("/:uuid", middleware.RequirePermission(authSvc, "master.view"), ctrl.GetBrand)
			brands.PUT("/:uuid", middleware.RequirePermission(authSvc, "master.update"), ctrl.UpdateBrand)
			brands.DELETE("/:uuid", middleware.RequirePermission(authSvc, "master.delete"), ctrl.DeleteBrand)
		}

		// Units
		units := master.Group("/units")
		{
			units.POST("", middleware.RequirePermission(authSvc, "master.create"), ctrl.CreateUnit)
			units.GET("", middleware.RequirePermission(authSvc, "master.view"), ctrl.ListUnits)
			units.GET("/:uuid", middleware.RequirePermission(authSvc, "master.view"), ctrl.GetUnit)
			units.PUT("/:uuid", middleware.RequirePermission(authSvc, "master.update"), ctrl.UpdateUnit)
			units.DELETE("/:uuid", middleware.RequirePermission(authSvc, "master.delete"), ctrl.DeleteUnit)
		}

		// Warehouses
		warehouses := master.Group("/warehouses")
		{
			warehouses.POST("", middleware.RequirePermission(authSvc, "master.create"), ctrl.CreateWarehouse)
			warehouses.GET("", middleware.RequirePermission(authSvc, "master.view"), ctrl.ListWarehouses)
			warehouses.GET("/:uuid", middleware.RequirePermission(authSvc, "master.view"), ctrl.GetWarehouse)
			warehouses.PUT("/:uuid", middleware.RequirePermission(authSvc, "master.update"), ctrl.UpdateWarehouse)
			warehouses.DELETE("/:uuid", middleware.RequirePermission(authSvc, "master.delete"), ctrl.DeleteWarehouse)
		}

		// Taxes
		taxes := master.Group("/taxes")
		{
			taxes.POST("", middleware.RequirePermission(authSvc, "master.create"), ctrl.CreateTax)
			taxes.GET("", middleware.RequirePermission(authSvc, "master.view"), ctrl.ListTaxes)
			taxes.GET("/:uuid", middleware.RequirePermission(authSvc, "master.view"), ctrl.GetTax)
			taxes.PUT("/:uuid", middleware.RequirePermission(authSvc, "master.update"), ctrl.UpdateTax)
			taxes.DELETE("/:uuid", middleware.RequirePermission(authSvc, "master.delete"), ctrl.DeleteTax)
		}

		// Currencies
		currencies := master.Group("/currencies")
		{
			currencies.POST("", middleware.RequirePermission(authSvc, "master.create"), ctrl.CreateCurrency)
			currencies.GET("", middleware.RequirePermission(authSvc, "master.view"), ctrl.ListCurrencies)
			currencies.GET("/:uuid", middleware.RequirePermission(authSvc, "master.view"), ctrl.GetCurrency)
			currencies.PUT("/:uuid", middleware.RequirePermission(authSvc, "master.update"), ctrl.UpdateCurrency)
			currencies.DELETE("/:uuid", middleware.RequirePermission(authSvc, "master.delete"), ctrl.DeleteCurrency)
		}
	}
}
