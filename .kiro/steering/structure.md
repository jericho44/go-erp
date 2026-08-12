# Project Structure and Architecture

## Directory Organization

```
backend/
├── cmd/
│   └── api/
│       └── main.go              # Application entry point
├── database/
│   ├── migrations/              # AutoMigrate up/down logic
│   └── seeders/                 # Idempotent database seeding
├── internal/
│   ├── config/                  # Viper configuration loader
│   ├── constants/               # Application-wide constants (context keys)
│   ├── database/                # GORM DB connection & pooling
│   ├── errors/                  # Structured error types & error codes
│   ├── helpers/                 # Shared utilities (JWT, hash, pagination, UUID)
│   ├── logger/                  # Zap logger wrapper
│   ├── middleware/              # HTTP middlewares (auth, CORS, recovery, rate limit)
│   ├── response/                # Standardized API response envelopes
│   ├── routes/                  # Global router setup & version routing
│   ├── validator/               # Custom validation rules
│   └── modules/                 # Business domain modules (see below)
├── config.yaml                  # Default configuration
├── .env.example                 # Environment variables template
├── Makefile                     # Build and development commands
├── docker-compose.yml           # Local infrastructure (PostgreSQL)
└── Dockerfile                   # Production container image
```

## Module Structure Pattern

Every business domain follows this identical structure within `internal/modules/<module>/`:

```
<module>/
├── controller/
│   └── <module>.go              # HTTP handlers (bind DTOs, call service)
├── dto/
│   └── <module>.go              # Request/Response data transfer objects
├── entity/
│   └── <module>.go              # GORM database models
├── repository/
│   └── <module>.go              # Database operations (CRUD)
├── routes/
│   └── routes.go                # Module route registration
└── service/
    └── <module>.go              # Business logic & transactions
```

## Existing Modules

- **auth** - Authentication, users, roles, permissions, RBAC
- **company** - Multi-tenant company/organization management
- **employee** - Employee records and HR data
- **master** - Master data (customers, vendors, products, categories, units)
- **inventory** - Stock management, warehouses, stock movements
- **purchase** - Purchase orders, vendor management
- **sales** - Sales orders, customer management
- **finance** - Accounting, journals, ledgers, transactions
- **asset** - Fixed asset tracking and depreciation
- **report** - Cross-module reporting and analytics
- **settings** - Application settings and sequence generators
- **example** - Blueprint/template module for developers

## Architectural Layers

### Request Flow

```
HTTP Request
    ↓
Controller (HTTP layer)
    ├── Bind request to DTO
    ├── Validate input
    └── Call Service
        ↓
Service (Business logic layer)
    ├── Transaction management
    ├── Business rules enforcement
    ├── Cross-entity operations
    └── Call Repository
        ↓
Repository (Data access layer)
    ├── GORM queries
    ├── Database operations
    └── Return Entity
        ↓
Entity (Data model)
    └── Maps to database table
```

### Dependency Injection

All dependencies are instantiated in `cmd/api/main.go` and injected top-down:
1. Repository initialized with `*gorm.DB`
2. Service initialized with repository(ies) and config
3. Controller initialized with service
4. Routes registered with controller

## Naming Conventions

### Files and Packages

- Package names match directory names (e.g., `package controller` in `controller/` directory)
- One primary file per layer named after the module (e.g., `employee.go`)

### Types and Interfaces

- **Entities**: Singular noun (e.g., `User`, `Company`, `Product`)
- **DTOs**: Request/Response suffix (e.g., `CreateUserRequest`, `UserResponse`)
- **Interfaces**: Prefixed with module name (e.g., `AuthService`, `EmployeeRepository`)
- **Implementations**: Lowercase private struct (e.g., `authService`, `employeeRepository`)

### Functions

- **Constructors**: `NewXxx` pattern (e.g., `NewAuthService()`)
- **Repository methods**: CRUD verbs (Create, GetByID, GetByUUID, List, Update, Delete)
- **Service methods**: Business operation names (Register, Login, CreateOrder, ProcessPayment)
- **Controller methods**: HTTP handler names matching REST semantics (Create, Get, List, Update, Delete)

## Import Conventions

Always use full module path imports:

```go
import (
    "go-boilerplate/internal/config"
    "go-boilerplate/internal/database"
    authRepo "go-boilerplate/internal/modules/auth/repository"
    authSvc "go-boilerplate/internal/modules/auth/service"
)
```

Use aliases for module-level imports to avoid conflicts (e.g., `authRepo`, `authSvc`, `authCtrl`).

## Module Independence Rules

- **No direct inter-module imports**: Modules must not import entities, repositories, or services from other modules
- **Shared utilities only**: Modules may only import from `internal/config`, `internal/helpers`, `internal/logger`, `internal/errors`, `internal/response`
- **Service injection**: If module A needs module B's data, inject B's service into A's service via constructor
- **Example**: `employeeService` needs company validation, so `companyRepository` is injected

## Base Entity Standard

All entities embed `auth.BaseEntity` which provides:

```go
type BaseEntity struct {
    ID        uint64         // Auto-increment BIGINT primary key (internal use)
    UUID      string         // Public identifier (exposed in APIs)
    CreatedAt time.Time      // Record creation timestamp
    UpdatedAt time.Time      // Record update timestamp  
    DeletedAt gorm.DeletedAt // Soft delete timestamp (GORM managed)
    CreatedBy *uint64        // User ID who created record
    UpdatedBy *uint64        // User ID who last updated record
    DeletedBy *uint64        // User ID who soft-deleted record
}
```

### Key Rules

- **Internal IDs**: BIGINT `id` field never exposed in API responses or URLs
- **Public IDs**: UUID string used in all API endpoints and responses
- **Soft Deletes**: All entities use soft delete via `DeletedAt` field
- **Audit Trail**: All create/update/delete operations track user via `CreatedBy`/`UpdatedBy`/`DeletedBy`

## Route Organization

Routes are version-scoped and registered in `internal/routes/routes.go`:

```go
v1 := router.Group("/api/v1")
{
    // Public routes
    v1.POST("/auth/login", authController.Login)
    
    // Protected routes (require JWT)
    v1.GET("/examples", middleware.AuthRequired(cfg.JWT.Secret), exampleController.List)
    
    // Role-protected routes
    v1.DELETE("/examples/:uuid", 
        middleware.AuthRequired(cfg.JWT.Secret),
        middleware.RequireRole("admin", "superadmin"),
        exampleController.Delete)
    
    // Permission-protected routes
    v1.POST("/examples",
        middleware.AuthRequired(cfg.JWT.Secret),
        middleware.RequirePermission(authService, "create_example"),
        exampleController.Create)
}
```

## Database Conventions

- **Table names**: Plural lowercase with underscores (e.g., `users`, `purchase_orders`)
- **Column names**: Snake case (e.g., `created_at`, `user_id`)
- **Foreign keys**: `<entity>_id` pattern (e.g., `user_id`, `company_id`)
- **Indexes**: Added on foreign keys and frequently queried fields
- **Unique constraints**: UUID fields always have unique index
