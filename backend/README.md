# Go Enterprise Monolith Boilerplate

A production-ready, modular, and extensible **Modular Monolith template (foundation)** built with Go 1.24+ for building enterprise applications (ERP, HRIS, CRM, Ticketing, Inventory, etc.).

This boilerplate follows industry best practices including Clean Architecture, Domain-Driven Modules, GORM for database relations, Zap for logger tracking, Viper for configuration management, and JWT-based authorization checking (RBAC).

---

## Architecture Overview

This boilerplate uses a **Modular Monolith Architecture**. Every module is encapsulated within its own package inside `internal/modules/*`, containing its controllers, services, repositories, entities, and DTOS. Inter-module coupling is prohibited, allowing easy extraction into microservices in the future.

### Data Request Lifecycle Flow
```text
Client Request
     ↓
Request Validation
     ↓
Controller ── [binds to DTO]
     ↓
Service (contains all business logic & transactional scopes)
     ↓
Repository (database reads/writes)
     ↓
Entity/Model (mapping to Database schema)
```

---

## Directory Structure

```text
go-enterprise-monolith/
├── cmd/
│   └── api/                # Application entry point (main.go)
├── configs/
├── database/
│   ├── migrations/         # AutoMigrate and rollback logic
│   └── seeders/            # Idempotent seeders for standard roles/permissions/users
├── docs/                   # Swagger / OpenAPI documentation
├── internal/
│   ├── config/             # Viper configurations loader
│   ├── constants/          # Application context keys
│   ├── database/           # GORM Postgres connector & connection pooling configuration
│   ├── errors/             # Global structured AppErrors & Error Codes
│   ├── helpers/            # Common helpers (JWT, hashes, UUID, pagination extractors)
│   ├── logger/             # Zap logger initialization wrapper
│   ├── middleware/         # Middlewares (JWT, CORS, Recovery, RateLimiter, Loggers)
│   ├── response/           # Standardized API response envelopes
│   ├── routes/             # Global routing engine stitching versioned routes
│   └── modules/
│       ├── auth/           # Dedicated Auth & RBAC Module (User, Role, Permission)
│       └── example/        # Blueprint CRUD Module (reference template for developers)
├── pkg/
├── scripts/
├── tests/
├── .env.example            # Environment variables configuration guide
├── config.yaml             # Local development configuration defaults
├── Makefile                # Building and tooling commands shortcut helper
├── Dockerfile              # Multi-stage production build container definition
├── docker-compose.yml      # Local database and infrastructure orchestrations
└── go.mod
```

---

## Tech Stack & Libraries

* **Core Language:** Go 1.24+
* **HTTP Framework:** Gin v1.10.0
* **Database & ORM:** PostgreSQL + GORM v1.25.12
* **Configuration:** Viper v1.19.0
* **Structured Logs:** Zap v1.27.0
* **Request Validator:** go-playground/validator/v10
* **Authentication:** JWT (github.com/golang-jwt/jwt/v5)
* **UUID generation:** google/uuid v1.6.0
* **Containerization:** Docker & Docker Compose
* **Testing:** Testify v1.10.0

---

## Getting Started (Local Development)

### Prerequisites
* Go 1.24 or higher installed locally
* PostgreSQL running locally or via Docker
* `make` tool installed (optional but highly recommended)

### Quick Setup

1. **Clone & Initialize Dependencies:**
   ```bash
   cd go-boilerplate
   go mod download
   ```

2. **Setup environment variables:**
   ```bash
   cp .env.example .env
   ```
   Modify `.env` to configure your PostgreSQL connection settings if needed.

3. **Run the Database (via Docker Compose):**
   ```bash
   make docker-up
   ```
   This will spin up a PostgreSQL instance mapped to port `5432` with database `go_enterprise_boilerplate`.

4. **Run Application (with auto migration and seeding):**
   ```bash
   make run
   ```
   *Note: In the `local` environment, migrations (`MigrateUp`) and seeders (`SeedDatabase`) are triggered automatically on startup to provide an immediate out-of-the-box working application.*

---

## DB Migrations & Seeding CLI Flags

You can run migrations and seeding manually using flags:

* **Migrate Up (Create Tables):**
  ```bash
  make migrate
  # Or: go run cmd/api/main.go -migrate=up
  ```
* **Migrate Down (Rollback/Drop Tables):**
  ```bash
  make rollback
  # Or: go run cmd/api/main.go -migrate=down
  ```
* **Seed Database (Idempotent):**
  ```bash
  make seed
  # Or: go run cmd/api/main.go -seed=true
  ```

---

## Global Standards & Conventions

### 1. Database Standards (Rule 43-47)
* Relational primary keys MUST use auto-incremented `BIGINT` (`uint64` in Go):
  ```sql
  id BIGINT AUTO_INCREMENT PRIMARY KEY
  ```
* Public identifiers MUST use `uuid UUID UNIQUE` and be exposed in public API URLs/responses. BIGINT IDs must not be leaked.
* Every business table must embed:
  `id`, `uuid`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`.
* Soft delete is enabled for all entities via GORM's `deleted_at` field (Rule 64).

### 2. Standardized API Response (Rule 69/116)
Every single endpoint response follows a strict envelope structure:

**Success Response (Non-Paginated):**
```json
{
  "success": true,
  "message": "User profile retrieved",
  "data": {
    "uuid": "4c9ad960-9dc9-4670-bc66-3d71ff03ff8e",
    "name": "Admin User",
    "email": "admin@example.com"
  },
  "meta": {
    "request_id": "84860d5b-4393-49fc-9e32-d17e5a03c393",
    "timestamp": "2026-07-17T10:00:00Z"
  },
  "errors": null
}
```

**Success Response (Paginated - Rule 116):**
```json
{
  "success": true,
  "message": "Records retrieved successfully",
  "data": [ ... ],
  "meta": {
    "pagination": {
      "current_page": 1,
      "last_page": 5,
      "per_page": 10,
      "total": 50,
      "from": 1,
      "to": 10,
      "has_next": true,
      "has_previous": false
    },
    "request_id": "4c9ad960-9dc9-4670-bc66-3d71ff03ff8e",
    "timestamp": "2026-07-17T10:00:00Z"
  },
  "errors": null
}
```

**Error Response (Rule 70/76):**
```json
{
  "success": false,
  "message": "Validation Error",
  "data": null,
  "meta": {
    "request_id": "84860d5b-4393-49fc-9e32-d17e5a03c393",
    "timestamp": "2026-07-17T10:00:00Z"
  },
  "errors": {
    "code": "VALIDATION_001",
    "details": {
      "title": "The Title field is required."
    }
  }
}
```

---

## Authorization & RBAC Middlewares

The dedicated `auth` module provides robust middlewares for endpoint protection:

1. **Authentication Middleware:**
   Attach `middleware.AuthRequired(secret)` to endpoints. This validates Bearer JWT tokens and sets `UserID`, `UserUUID`, and `UserRoles` in the context.
2. **RequireRole Middleware:**
   Attach `middleware.RequireRole("admin", "superadmin")` to enforce role levels.
3. **RequirePermission Middleware:**
   Attach `middleware.RequirePermission(authService, "create_example")` to dynamically fetch user permissions (including role mappings and direct user overrides) directly from the database, allowing instantaneous permission updates.

### Code Example (Routes Protection)
```go
// Protected routes setup
v1Group.GET("/examples", middleware.AuthRequired(cfg.JWT.Secret), ctrl.List)
v1Group.POST("/examples", middleware.AuthRequired(cfg.JWT.Secret), middleware.RequirePermission(authSvc, "create_example"), ctrl.Create)
v1Group.DELETE("/examples/:uuid", middleware.AuthRequired(cfg.JWT.Secret), middleware.RequireRole("superadmin"), ctrl.Delete)
```

---

## Makefile Target Summary

* `make run`: Starts local server (auto migrations & seedings are run in local environment).
* `make build`: Compiles application into `./bin/go-enterprise-monolith` binary.
* `make test`: Executes all unit and feature tests.
* `make migrate`: Runs database migrations (`up`).
* `make rollback`: Rolls back database migrations (`down`).
* `make seed`: Seeds default database tables idempotently.
* `make fmt`: Runs `go fmt ./...`.
* `make clean`: Removes binary directories and generated files.
