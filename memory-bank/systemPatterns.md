# System Patterns

## Architecture
Domain / feature-based. Each feature is a self-contained package under
`internal/features/<name>/`:

```
user/
  user.go        # model
  dto.go         # request/response DTOs
  handler.go     # HTTP handlers (Gin) + Swagger annotations
  service.go     # business logic (interface + impl)
  repository.go  # data access (interface + impl, raw SQL)
  routes.go      # RegisterRoutes wires repo → service → handler
  errors.go      # typed domain errors
```

Shared code lives in `internal/common/` (`middleware/`, `errors/`, `utils/`),
config in `internal/config/`, DB in `internal/database/`, route registry in
`internal/routes/`. Entry point: `cmd/main/main.go`.

## Key patterns
- **Strict layering:** handler → service → repository. No layer skipping.
- **Interfaces at boundaries:** `Service` and `Repository` are interfaces; concrete
  types are wired in each feature's `RegisterRoutes(db)`.
- **Response envelope:** all API responses go through `internal/common/utils`
  (`RespondOK`, `RespondCreated`, `RespondBadRequest`, …) → uniform `Response` struct.
- **Typed domain errors:** e.g. `ConflictError`; handlers type-assert and map to HTTP.
- **Global error middleware:** `ErrorHandlerMiddleware` maps `*errors.APIError` from
  `c.Errors` to responses.

## Component boundaries / notable decisions
- Migrations are SQL string constants in `internal/database/migrations.go`, executed
  at startup by `RunMigrations` (no external migration tool, no `migrations/` dir).
- Global middleware order: CORS → Logger → ErrorHandler.
- API versioned under `/api/v1`.
- Swagger docs generated into `docs/` by `swag` (regenerate via `make swagger`).
