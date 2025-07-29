# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Common Development Commands

- **Run the application**: `go run cmd/main.go`
- **Install dependencies**: `go mod download`
- **Build the application**: `go build -o bin/mindmosaic cmd/main.go`
- **Run with auto-reload during development**: Use `air` or similar tool, or manually restart after changes
- **Run tests**: `go test ./...` (no tests currently exist)
- **Format code**: `go fmt ./...`
- **Lint code**: `go vet ./...` or use golangci-lint if configured

## Architecture Overview

This is a Go-based blog backend API using clean architecture principles:

### Core Structure
- **cmd/**: Application entry point with main.go
- **internal/**: Private application code following clean architecture layers
  - **api/**: HTTP controllers/handlers (presentation layer)
  - **service/**: Business logic layer with interfaces for dependency injection
  - **model/**: Domain entities (Article, Category, Tag, Comment)
  - **dto/**: Data transfer objects for API requests/responses
  - **db/**: Database connection and configuration
  - **config/**: Environment configuration management
  - **middleware/**: HTTP middleware (auth, logging)
  - **search/**: Meilisearch integration for full-text search
  - **enum/**: Shared enums (e.g., ArticleStatus)
- **pkg/**: Reusable packages
  - **jwt/**: JWT token management with blacklist functionality
  - **logger/**: Zap-based structured logging
  - **response/**: Standardized HTTP response utilities
  - **structutil/**: Utility functions for struct operations

### Technology Stack
- **Framework**: Gin HTTP framework
- **ORM**: GORM with MySQL driver
- **Search**: Meilisearch for full-text article search
- **Auth**: JWT with blacklist support
- **Logging**: Uber Zap with structured logging
- **Config**: Environment variables with .env file support

### Key Patterns
- **Service interfaces**: Services implement interfaces for testability and dependency injection
- **UUID-based IDs**: All entities use UUID strings as primary keys
- **Clean separation**: Controllers → Services → Models with DTOs for data transfer
- **Middleware-based auth**: JWT authentication implemented as Gin middleware
- **Structured logging**: All logging uses Zap with consistent field naming

### Database Models
- **Article**: Core blog posts with title, content, status, view count
- **Category**: Article categorization
- **Tag**: Article tagging system
- **Comment**: Article comments (structure defined but not fully implemented)

### Environment Configuration
The application uses .env files for configuration. Key environment variables:
- Database: DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME
- Search: SEARCH_HOST, SEARCH_PORT, SEARCH_API_KEY, SEARCH_INDEX
- Auth: JWT_SECRET, ADMIN_USER_NAME, ADMIN_PASSWORD
- Logging: LOG_LEVEL, LOG_FILE, LOG_DEVELOPMENT

### Development Notes
- Auto-migration runs on startup for all models
- Meilisearch connection is optional - application continues if it fails
- JWT blacklist functionality is implemented but may need Redis for production scaling
- The codebase is in Chinese with some English comments - maintain this pattern when adding new code