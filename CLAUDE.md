# CLAUDE.md

Guidance for Claude Code when working in this repository. Project state and history
live in `memory-bank/` — read it at the start of a task.

## Project Overview

Users Management API — a REST backend for managing a company's users/employees.
Currently a domain-based Gin + PostgreSQL boilerplate with a single `user` CRUD
feature; this is the seed of that product, so new features should follow the
established pattern.

## Stack

- Go 1.23+ (toolchain 1.24.1)
- Gin v1.9.1 (HTTP)
- PostgreSQL 15 via `database/sql` + `lib/pq` — **raw SQL, no ORM**
- google/uuid, joho/godotenv, swaggo/gin-swagger (OpenAPI)

## Execution Environment

Run on host (`make run`) against a local Postgres, or fully via Docker Compose
(`make docker-up` starts postgres + app). Config comes from `.env` (copy `.env.example`).

## Commands

- `make run` — run the app (:8080)
- `make build` — build binary to `bin/app`
- `make test` — run tests (auto-loads `.env.testing`)
- `make swagger` — regenerate `docs/` from handler annotations
- `make docker-up` / `docker-down` / `docker-logs`
- Swagger UI: http://localhost:8080/api/docs/index.html

## Architecture

Feature-based (domain) packages under `internal/features/<name>/`, each self-contained
(model, dto, handler, service, repository, routes, errors). Layering is strict:
**handler → service → repository**; `service` and `repository` are interfaces wired in
the feature's `RegisterRoutes`. Shared code lives in `internal/common/`. Migrations are
SQL string constants in `internal/database/migrations.go`, run at startup.

## Conventions

- All API responses go through `internal/common/utils` (`RespondOK`, `RespondCreated`,
  `RespondBadRequest`, …) — never call `c.JSON` directly for API responses.
- Use DTOs for request/response shapes; don't expose model structs directly.
- Domain errors are typed (e.g. `ConflictError`); handlers map them to responses.
- Add Swagger annotations to new handlers, then run `make swagger`.
- Register a new feature in `internal/routes/routes.go` under the `/api/v1` group.
- Run `gofmt` before committing.

## Workflow

- Branching follows **Gitflow** (`main` + `develop`; `feature/*`, `release/*`, `hotfix/*`).
- Plan first; write tests and run `make test` against the isolated test DB — never
  point tests at the dev database.

## Anti-patterns

- No business logic in handlers or repositories — it belongs in `service`.
- Don't bypass the `utils.Response` envelope.
- Don't commit `.env` or `.env.testing`.
- Known gap: `internal/common/middleware/cors.go` sends `Allow-Origin: *` with
  `Allow-Credentials: true` (invalid/insecure). Move to env-driven origins before production.

## Out of bounds

Standard only: `vendor/`, `bin/`, `dist/`, and any `.env*` secrets. `docs/` is
generated — edit handler annotations and run `make swagger`, don't hand-edit it.
