# Technology Stack

## Core Technologies

- **Language**: Go 1.24+
- **HTTP Framework**: Gin v1.10.0
- **Database**: PostgreSQL
- **ORM**: GORM v1.25.12 with PostgreSQL driver
- **Configuration**: Viper v1.19.0 (YAML + environment variables)
- **Logging**: Zap v1.27.0 (structured logging)
- **Authentication**: JWT (golang-jwt/jwt v5.2.1)
- **Validation**: go-playground/validator v10.25.0
- **Password Hashing**: bcrypt (golang.org/x/crypto)
- **UUID Generation**: google/uuid v1.6.0
- **Testing**: testify v1.10.0

## Development Tools

- **Containerization**: Docker & Docker Compose
- **Build Tool**: Make (Makefile for common commands)
- **Module Name**: `go-boilerplate` (import paths start with this)

## Common Commands

### Running the Application

```bash
# Start with auto-migrations and seeding (local env only)
make run

# Build production binary
make build

# Run tests
make test
```

### Database Operations

```bash
# Run migrations (create tables)
make migrate
# Or: go run cmd/api/main.go -migrate=up

# Rollback migrations (drop tables)
make rollback
# Or: go run cmd/api/main.go -migrate=down

# Seed database with default data
make seed
# Or: go run cmd/api/main.go -seed=true
```

### Database Infrastructure

```bash
# Start PostgreSQL via Docker
make docker-up

# Stop Docker containers
make docker-down
```

### Code Quality

```bash
# Format code
make fmt

# Run linter (requires golangci-lint)
make lint

# Clean build artifacts
make clean
```

## Configuration Management

Configuration is loaded from two sources with environment variables taking precedence:

1. **config.yaml** - Default configuration file in project root
2. **Environment variables** - Override config.yaml values
3. **.env file** - Can be used for local development (copy from .env.example)

### Configuration Structure

```yaml
app:
  name: string
  env: local|development|staging|production
  port: int
  debug: bool

jwt:
  secret: string
  access_expiration_hours: int
  refresh_expiration_days: int

database:
  host: string
  port: int
  user: string
  password: string
  name: string
  sslmode: disable|require
  timezone: string

logger:
  level: debug|info|warn|error
  format: console|json
```

### Environment Variable Mapping

Viper automatically maps environment variables using underscore notation:
- `app.name` → `APP_NAME`
- `database.host` → `DB_HOST`
- `jwt.secret` → `JWT_SECRET`

## Local Development Behavior

When `APP_ENV=local`, the application automatically:
- Runs migrations (`MigrateUp`) on startup
- Seeds the database with default roles, permissions, and admin user
- This provides immediate out-of-the-box functionality without manual setup

## Build Output

Compiled binaries are created in `./bin/` directory with the name `go-enterprise-monolith`.
