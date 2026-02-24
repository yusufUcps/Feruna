# Copilot Instructions for Feruna

## Project Overview
Feruna is a Go project organized with clear domain-driven structure. The main entry point is in `cmd/api/main.go`. Business logic and models are under `internal/model/domain/`, while infrastructure and middleware are in their respective subfolders. Configuration is handled in `configs/`.

## Architecture & Patterns
- **Domain Models:** All core entities (e.g., `User`, `Account`, `Beast`) are defined in `internal/model/domain/`. Models use GORM tags for database mapping and JSON serialization.
- **Service Boundaries:** Application logic is separated from infrastructure. Use `internal/app/` for business logic, `internal/infrastructure/` for external integrations, and `internal/middleware/` for request handling.
- **Data Flow:** API requests enter via `cmd/api/main.go`, pass through middleware, and interact with domain models and services.
- **Configuration:** Centralized in `configs/config.go`.

## Developer Workflows
- **Build:** Run `go build ./cmd/api` to build the main API server.
- **Run:** Start the server with `go run ./cmd/api/main.go`.
- **Test:** Use `go test ./...` for running all tests. Place tests alongside implementation files.
- **Debug:** Standard Go debugging applies. Focus on `cmd/api/main.go` for entrypoint issues.

## Project Conventions
- **Naming:** Use singular names for models (e.g., `User`, `Account`).
- **GORM Usage:** Models use GORM struct tags for DB fields. Foreign keys are explicit (see `User` struct example).
- **Unique Indexes:** Enforce uniqueness at DB level (e.g., `AccountID` in `User`).
- **JSON Serialization:** All API-facing structs have `json` tags matching snake_case.
- **File Structure:**
  - `cmd/api/`: Entrypoint
  - `configs/`: Configuration
  - `internal/model/domain/`: Core models
  - `internal/app/`: Business logic
  - `internal/infrastructure/`: External services
  - `internal/middleware/`: Middleware

## Integration Points
- **Database:** GORM is used for ORM. Models are annotated for migrations.
- **API:** Main API logic is in `cmd/api/main.go`.

## Examples
- **User Model:** See `internal/model/domain/user.go` for GORM/JSON conventions:
  ```go
  type User struct {
      ID        uint   `gorm:"primaryKey;autoIncrement" json:"id"`
      AccountID uint   `gorm:"not null;uniqueIndex" json:"account_id"`
      ...
      Account   Account `gorm:"foreignKey:AccountID;constraint:OnDelete:CASCADE;" json:"account"`
  }
  ```

## AI Agent Guidance
- Follow existing struct tag conventions for GORM and JSON.
- Place new domain models in `internal/model/domain/`.
- Add new business logic to `internal/app/`.
- Reference `cmd/api/main.go` for API entrypoint patterns.
- Use snake_case for JSON tags.

---
If any section is unclear or missing, please provide feedback for improvement.
