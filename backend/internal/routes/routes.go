package routes

import (
	"net/http"

	cfg "go-boilerplate/internal/config"
	"go-boilerplate/internal/database"
	"go-boilerplate/internal/middleware"
	"go-boilerplate/internal/response"

	authCtrl "go-boilerplate/internal/modules/auth/controller"
	authRoutes "go-boilerplate/internal/modules/auth/routes"
	authSvc "go-boilerplate/internal/modules/auth/service"
	exampleCtrl "go-boilerplate/internal/modules/example/controller"
	exampleRoutes "go-boilerplate/internal/modules/example/routes"

	companyCtrl "go-boilerplate/internal/modules/company/controller"
	companyRoutes "go-boilerplate/internal/modules/company/routes"
	employeeCtrl "go-boilerplate/internal/modules/employee/controller"
	employeeRoutes "go-boilerplate/internal/modules/employee/routes"
	masterCtrl "go-boilerplate/internal/modules/master/controller"
	masterRoutes "go-boilerplate/internal/modules/master/routes"
	inventoryCtrl "go-boilerplate/internal/modules/inventory/controller"
	inventoryRoutes "go-boilerplate/internal/modules/inventory/routes"
	purchaseCtrl "go-boilerplate/internal/modules/purchase/controller"
	purchaseRoutes "go-boilerplate/internal/modules/purchase/routes"
	salesCtrl "go-boilerplate/internal/modules/sales/controller"
	salesRoutes "go-boilerplate/internal/modules/sales/routes"
	financeCtrl "go-boilerplate/internal/modules/finance/controller"
	financeRoutes "go-boilerplate/internal/modules/finance/routes"
	assetCtrl "go-boilerplate/internal/modules/asset/controller"
	assetRoutes "go-boilerplate/internal/modules/asset/routes"
	reportCtrl "go-boilerplate/internal/modules/report/controller"
	reportRoutes "go-boilerplate/internal/modules/report/routes"
	settingsCtrl "go-boilerplate/internal/modules/settings/controller"
	settingsRoutes "go-boilerplate/internal/modules/settings/routes"

	auditCtrl "go-boilerplate/internal/modules/audit/controller"
	auditRoutes "go-boilerplate/internal/modules/audit/routes"
	mfgCtrl "go-boilerplate/internal/modules/manufacturing/controller"
	mfgRoutes "go-boilerplate/internal/modules/manufacturing/routes"

	"github.com/gin-gonic/gin"
)

// SetupRouter initializes and structures all system route mappings
func SetupRouter(
	config *cfg.Config,
	aCtrl authCtrl.AuthController,
	exCtrl exampleCtrl.ExampleController,
	compCtrl companyCtrl.CompanyController,
	empCtrl employeeCtrl.EmployeeController,
	mstCtrl masterCtrl.MasterController,
	invCtrl inventoryCtrl.InventoryController,
	purCtrl purchaseCtrl.PurchaseController,
	salCtrl salesCtrl.SalesController,
	finCtrl financeCtrl.FinanceController,
	astCtrl assetCtrl.AssetController,
	repCtrl reportCtrl.ReportController,
	setCtrl settingsCtrl.SettingsController,
	audCtrl auditCtrl.AuditController,
	mfgCtrl_ mfgCtrl.ManufacturingController,
	aSvc authSvc.AuthService,
) *gin.Engine {
	// Set Gin mode
	if config.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	router := gin.New()

	// 1. Mount Global Middlewares
	router.Use(middleware.RequestID())
	router.Use(middleware.RequestLogger())
	router.Use(middleware.Recovery())
	router.Use(middleware.CORS())
	router.Use(middleware.RateLimiter(10.0, 20.0))

	// Serve static uploads (company logos, etc.)
	router.Static("/uploads", "./uploads")

	// 2. Health & Readiness checks
	router.GET("/health", func(c *gin.Context) {
		response.Success(c, http.StatusOK, "Application is healthy", gin.H{
			"status": "UP",
			"env":    config.App.Env,
		})
	})

	router.GET("/ready", func(c *gin.Context) {
		sqlDB, err := database.DB.DB()
		if err != nil || sqlDB.Ping() != nil {
			response.Error(c, http.StatusServiceUnavailable, "Database not reachable", "SYSTEM_001", nil)
			return
		}

		response.Success(c, http.StatusOK, "Application is ready", gin.H{
			"status": "READY",
		})
	})

	// 3. API Versioning Root: /api/v1
	v1Group := router.Group("/api/v1")
	{
		// Wires up authentication module endpoints
		authRoutes.RegisterRoutes(v1Group, aCtrl, config, aSvc)

		// Wires up example CRUD endpoints
		exampleRoutes.RegisterRoutes(v1Group, exCtrl)

		// Apply authentication check to all ERP core modules
		protectedGroup := v1Group.Group("")
		protectedGroup.Use(middleware.AuthRequired(config.JWT.Secret))
		{
			companyRoutes.RegisterRoutes(protectedGroup, compCtrl, aSvc)
			employeeRoutes.RegisterRoutes(protectedGroup, empCtrl, aSvc)
			masterRoutes.RegisterRoutes(protectedGroup, mstCtrl, aSvc)
			inventoryRoutes.RegisterRoutes(protectedGroup, invCtrl, aSvc)
			purchaseRoutes.RegisterRoutes(protectedGroup, purCtrl, aSvc)
			salesRoutes.RegisterRoutes(protectedGroup, salCtrl, aSvc)
			financeRoutes.RegisterRoutes(protectedGroup, finCtrl, aSvc)
			assetRoutes.RegisterRoutes(protectedGroup, astCtrl, aSvc)
			reportRoutes.RegisterRoutes(protectedGroup, repCtrl, aSvc)
			settingsRoutes.RegisterRoutes(protectedGroup, setCtrl, aSvc)
			auditRoutes.RegisterRoutes(protectedGroup, audCtrl, aSvc)
			mfgRoutes.RegisterRoutes(protectedGroup, mfgCtrl_, aSvc)
		}
	}

	return router
}
