# Go ERP System

A robust, enterprise-grade ERP (Enterprise Resource Planning) platform built using a **Go (Gin) Modular Monolith** backend and a **React + TypeScript + TailwindCSS** frontend client, fully containerized with **Docker Compose**.

---

## Architecture Overview

```text
               +-----------------------------+
               |      React Frontend         | (Vite / port 5173)
               +--------------+--------------+
                              |
                       REST API Requests
                              v
               +--------------+--------------+
               |        Go Backend           | (Gin Monolith / port 8080)
               +--------------+--------------+
                              |
                      GORM / PostgreSQL
                              v
               +--------------+--------------+
               |     PostgreSQL Database     | (Port 5435 -> 5432)
               +-----------------------------+
```

---

## Directory Structure

```text
go-erp/
├── docker/                 # Centralized Docker configurations
│   ├── backend/            # Multi-stage Go production/development Dockerfile
│   └── frontend/           # React + Nginx multi-stage Dockerfile & configs
├── backend/                # Go Gin Backend Monolith
├── frontend/               # React TypeScript Dashboard client
├── docker-compose.yml      # Local development orchestrator
└── README.md               # Main project workspace documentation
```

---

## Getting Started

### Prerequisites
Make sure you have [Docker](https://www.docker.com/) and [Docker Compose](https://docs.docker.com/compose/) installed on your machine.

### Run Local Development
Launch the complete stack (Database, Go API, React App) with:

```bash
docker compose up --build
```

The orchestrator will automatically:
1. Initialize the PostgreSQL container.
2. Run database migrations & seeders (default credentials: `admin@example.com` / `password`).
3. Build and launch the Backend API on `http://localhost:8080` (with hot-reload bind mounts).
4. Build and launch the Frontend client on `http://localhost:5173` (with Vite HMR).

---

## Debugging Responses Feature (In-Response debugging)

To speed up API integration debugging without constantly tailing console logs, the API envelope includes a dedicated, conditional **`debug`** context field.

### 1. Enable Debug Mode
Ensure `APP_DEBUG=true` is set in your `.env` config file (`backend/.env`):

```ini
APP_DEBUG=true
```
*Note: If `APP_DEBUG=false` or not specified, the `debug` field is completely stripped out of all JSON responses (using `omitempty`) for production safety.*

### 2. Usage in Controllers
Use the `response.DebugSuccess` or `response.DebugError` helper functions. 

#### Sending Debug Data from Requests (`req`):
Always mask sensitive inputs like passwords. Use `gin.H` to select exactly what fields of the request model you want to inspect.

```go
func (ctrl *authController) Login(c *gin.Context) {
    var req dto.LoginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        formattedErr := appval.FormatValidationError(err)
        
        // Pass request details safely (exclude password!)
        response.DebugError(c, http.StatusUnprocessableEntity, "Validation Error", string(apperr.ErrCodeValidation), formattedErr, gin.H{
            "step":          "json_binding",
            "request_email": req.Email,
            "raw_error":     err.Error(),
        })
        return
    }

    res, err := ctrl.svc.Login(req)
    if err != nil {
        response.DebugError(c, http.StatusUnauthorized, err.Error(), string(apperr.ErrCodeAuth), nil, gin.H{
            "step":          "authenticate",
            "request_email": req.Email,
        })
        return
    }

    response.DebugSuccess(c, http.StatusOK, "Login successful", res, gin.H{
        "step":          "token_generated",
        "request_email": req.Email,
    })
}
```

### 3. API Response Output

#### When `APP_DEBUG=true`:
The response envelope will populate a nested `debug` field inside `meta`:

```json
{
  "success": false,
  "message": "Validation Error",
  "data": null,
  "meta": {
    "request_id": "9be62cb4-e5e3-4b6b-bf11-477cfd02cb11",
    "timestamp": "2026-07-18T10:06:00Z",
    "debug": {
      "raw_error": "invalid character '-' in numeric literal",
      "request_email": "admin@example.com",
      "step": "json_binding"
    }
  },
  "errors": {
    "code": "VAL_001",
    "details": "validation details"
  }
}
```

#### When `APP_DEBUG=false` (Production Mode):
The `debug` field is automatically omitted from the response:

```json
{
  "success": false,
  "message": "Validation Error",
  "data": null,
  "meta": {
    "request_id": "9be62cb4-e5e3-4b6b-bf11-477cfd02cb11",
    "timestamp": "2026-07-18T10:06:00Z"
  },
  "errors": {
    "code": "VAL_001",
    "details": "validation details"
  }
}
```
