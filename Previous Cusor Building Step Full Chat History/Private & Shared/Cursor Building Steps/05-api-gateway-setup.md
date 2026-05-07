# DevOpsee - API Gateway Setup Guide
## Professional Go Backend Setup

> This guide provides step-by-step commands to set up the API Gateway (Control Plane) following industry best practices.

---

## Prerequisites

Before starting, ensure you have:
- Go 1.21+ installed
- Docker Desktop installed and running
- Git installed
- VS Code or any IDE

---

## Step 1: Verify Go Installation

```bash
# Check Go version (should be 1.21+)
go version

# Check Go environment
go env GOPATH
go env GOROOT
```

If Go is not installed, download from: https://go.dev/dl/

---

## Step 2: Create Project Structure

Run these commands from your project root (`Cloud IDE` folder):

```bash
# Create the apps directory structure
mkdir -p apps/api

# Navigate to api directory
cd apps/api

# Initialize Go module
go mod init github.com/devopsee/api

# Create directory structure following Clean Architecture
mkdir -p cmd/server
mkdir -p internal/config
mkdir -p internal/handlers
mkdir -p internal/middleware
mkdir -p internal/models
mkdir -p internal/repository/postgres
mkdir -p internal/repository/redis
mkdir -p internal/services
mkdir -p internal/websocket
mkdir -p pkg/logger
mkdir -p pkg/errors
mkdir -p pkg/validator
mkdir -p pkg/response
mkdir -p migrations
mkdir -p scripts
```

---

## Step 3: Install Dependencies

```bash
# Navigate to api directory (if not already there)
cd apps/api

# Web Framework - Fiber (Fast, Express-like)
go get github.com/gofiber/fiber/v2

# Fiber middleware
go get github.com/gofiber/fiber/v2/middleware/cors
go get github.com/gofiber/fiber/v2/middleware/logger
go get github.com/gofiber/fiber/v2/middleware/recover
go get github.com/gofiber/fiber/v2/middleware/limiter
go get github.com/gofiber/fiber/v2/middleware/requestid

# WebSocket support
go get github.com/gofiber/contrib/websocket

# Database - PostgreSQL
go get github.com/jackc/pgx/v5
go get github.com/jackc/pgx/v5/pgxpool

# ORM (Optional but recommended)
go get gorm.io/gorm
go get gorm.io/driver/postgres

# Redis
go get github.com/redis/go-redis/v9

# JWT Authentication
go get github.com/golang-jwt/jwt/v5

# Password Hashing
go get golang.org/x/crypto/bcrypt

# Environment Variables
go get github.com/joho/godotenv

# Configuration Management
go get github.com/spf13/viper

# Validation
go get github.com/go-playground/validator/v10

# UUID Generation
go get github.com/google/uuid

# Structured Logging
go get go.uber.org/zap

# OpenTelemetry (Observability)
go get go.opentelemetry.io/otel
go get go.opentelemetry.io/otel/trace

# Database Migrations
go get -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Hot Reload for Development
go install github.com/air-verse/air@latest

# Swagger/OpenAPI Documentation
go install github.com/swaggo/swag/cmd/swag@latest
go get github.com/swaggo/fiber-swagger
go get github.com/swaggo/swag

# Tidy up dependencies
go mod tidy
```

---

## Step 4: Create Configuration Files

### 4.1: Create Air config for hot reload

Create file: `apps/api/.air.toml`

```bash
# Navigate to api directory
cd apps/api

# Create air config (copy content below to .air.toml)
touch .air.toml
```

### 4.2: Create environment file

```bash
# Create .env file
touch .env

# Create .env.example (for version control)
touch .env.example
```

### 4.3: Create Makefile

```bash
# Create Makefile for common commands
touch Makefile
```

### 4.4: Create Dockerfile

```bash
# Create Dockerfile
touch Dockerfile
```

---

## Step 5: Create Empty Go Files (Structure)

```bash
# Main entry point
touch cmd/server/main.go

# Configuration
touch internal/config/config.go

# Handlers (HTTP endpoints)
touch internal/handlers/health.go
touch internal/handlers/auth.go
touch internal/handlers/user.go
touch internal/handlers/workspace.go

# Middleware
touch internal/middleware/auth.go
touch internal/middleware/cors.go
touch internal/middleware/logger.go
touch internal/middleware/ratelimit.go
touch internal/middleware/error_handler.go

# Models (Data structures)
touch internal/models/user.go
touch internal/models/workspace.go
touch internal/models/session.go

# Repository (Database layer)
touch internal/repository/postgres/user.go
touch internal/repository/postgres/workspace.go
touch internal/repository/postgres/connection.go
touch internal/repository/redis/session.go
touch internal/repository/redis/cache.go
touch internal/repository/redis/connection.go

# Services (Business logic)
touch internal/services/auth.go
touch internal/services/user.go
touch internal/services/workspace.go

# WebSocket handlers
touch internal/websocket/hub.go
touch internal/websocket/terminal.go
touch internal/websocket/file_sync.go

# Packages
touch pkg/logger/logger.go
touch pkg/errors/errors.go
touch pkg/validator/validator.go
touch pkg/response/response.go
```

---

## Final Project Structure

After running all commands, your structure should look like:

```
Cloud IDE/
├── docs/
│   ├── 01-architecture-overview.md
│   ├── 02-technical-deep-dive.md
│   ├── 03-features-and-user-flows.md
│   ├── 04-architecture-clarification.md
│   └── 05-api-gateway-setup.md
│
└── apps/
    └── api/
        ├── cmd/
        │   └── server/
        │       └── main.go              # Entry point
        │
        ├── internal/
        │   ├── config/
        │   │   └── config.go            # App configuration
        │   │
        │   ├── handlers/                # HTTP handlers
        │   │   ├── health.go
        │   │   ├── auth.go
        │   │   ├── user.go
        │   │   └── workspace.go
        │   │
        │   ├── middleware/              # HTTP middleware
        │   │   ├── auth.go
        │   │   ├── cors.go
        │   │   ├── logger.go
        │   │   ├── ratelimit.go
        │   │   └── error_handler.go
        │   │
        │   ├── models/                  # Data models
        │   │   ├── user.go
        │   │   ├── workspace.go
        │   │   └── session.go
        │   │
        │   ├── repository/              # Database layer
        │   │   ├── postgres/
        │   │   │   ├── connection.go
        │   │   │   ├── user.go
        │   │   │   └── workspace.go
        │   │   └── redis/
        │   │       ├── connection.go
        │   │       ├── session.go
        │   │       └── cache.go
        │   │
        │   ├── services/                # Business logic
        │   │   ├── auth.go
        │   │   ├── user.go
        │   │   └── workspace.go
        │   │
        │   └── websocket/               # WebSocket handlers
        │       ├── hub.go
        │       ├── terminal.go
        │       └── file_sync.go
        │
        ├── pkg/                         # Shared packages
        │   ├── logger/
        │   │   └── logger.go
        │   ├── errors/
        │   │   └── errors.go
        │   ├── validator/
        │   │   └── validator.go
        │   └── response/
        │       └── response.go
        │
        ├── migrations/                  # Database migrations
        ├── scripts/                     # Utility scripts
        │
        ├── .air.toml                    # Hot reload config
        ├── .env                         # Environment variables
        ├── .env.example                 # Example env file
        ├── Dockerfile                   # Docker build
        ├── Makefile                     # Common commands
        ├── go.mod                       # Go module
        └── go.sum                       # Dependency lock
```

---

## Quick Start Commands Summary

Copy and paste this entire block to set up everything:

```bash
# From project root (Cloud IDE folder)

# 1. Create directory structure
mkdir -p apps/api
cd apps/api

# 2. Initialize Go module
go mod init github.com/devopsee/api

# 3. Create all directories
mkdir -p cmd/server
mkdir -p internal/{config,handlers,middleware,models,services,websocket}
mkdir -p internal/repository/{postgres,redis}
mkdir -p pkg/{logger,errors,validator,response}
mkdir -p migrations scripts

# 4. Install all dependencies
go get github.com/gofiber/fiber/v2
go get github.com/gofiber/fiber/v2/middleware/cors
go get github.com/gofiber/fiber/v2/middleware/logger
go get github.com/gofiber/fiber/v2/middleware/recover
go get github.com/gofiber/fiber/v2/middleware/limiter
go get github.com/gofiber/fiber/v2/middleware/requestid
go get github.com/gofiber/contrib/websocket
go get github.com/jackc/pgx/v5
go get github.com/jackc/pgx/v5/pgxpool
go get gorm.io/gorm
go get gorm.io/driver/postgres
go get github.com/redis/go-redis/v9
go get github.com/golang-jwt/jwt/v5
go get golang.org/x/crypto/bcrypt
go get github.com/joho/godotenv
go get github.com/spf13/viper
go get github.com/go-playground/validator/v10
go get github.com/google/uuid
go get go.uber.org/zap

# 5. Install dev tools
go install github.com/air-verse/air@latest
go install github.com/swaggo/swag/cmd/swag@latest

# 6. Tidy dependencies
go mod tidy

# 7. Create config files
touch .air.toml .env .env.example Makefile Dockerfile

# 8. Create all Go files
touch cmd/server/main.go
touch internal/config/config.go
touch internal/handlers/{health,auth,user,workspace}.go
touch internal/middleware/{auth,cors,logger,ratelimit,error_handler}.go
touch internal/models/{user,workspace,session}.go
touch internal/repository/postgres/{connection,user,workspace}.go
touch internal/repository/redis/{connection,session,cache}.go
touch internal/services/{auth,user,workspace}.go
touch internal/websocket/{hub,terminal,file_sync}.go
touch pkg/logger/logger.go
touch pkg/errors/errors.go
touch pkg/validator/validator.go
touch pkg/response/response.go

echo "✅ Project structure created successfully!"
echo "📁 Navigate to: apps/api"
echo "🚀 Next: We'll add the code to each file"
```

---

## Next Steps

After running these commands, let me know and I'll provide:
1. The actual Go code for each file
2. Configuration files content (.air.toml, Makefile, Dockerfile)
3. Environment variables setup
4. Database migrations

---

## Architecture Patterns We're Following

| Pattern | Description |
|---------|-------------|
| **Clean Architecture** | Separation of concerns (handlers → services → repository) |
| **Dependency Injection** | Services receive their dependencies |
| **Repository Pattern** | Database abstraction layer |
| **Middleware Pipeline** | Request processing chain |
| **Structured Logging** | Zap for production-ready logs |
| **Graceful Shutdown** | Proper cleanup on termination |
| **Health Checks** | Liveness and readiness probes |
| **API Versioning** | /api/v1/... endpoints |
| **Error Handling** | Centralized error responses |
| **Input Validation** | Validate all incoming data |

