# Tech Context

## Stack
- Go 1.23+ (go.mod `go 1.23.0`, toolchain `go1.24.1`)
- Gin v1.9.1 — HTTP framework
- PostgreSQL 15 — via `database/sql` + `lib/pq` (raw SQL, no ORM)
- google/uuid — IDs
- joho/godotenv — env loading
- swaggo/swag + gin-swagger + files — OpenAPI/Swagger docs

## Dev environment
- Host: `make run` (needs local Postgres on :5432) or `make build`.
- Docker: `make docker-up` runs Postgres + app via `docker-compose.yml`.
- Config from `.env` (copy `.env.example`). Tests use `.env.testing`
  (copy `.env.testing.example`) with a dedicated `go_gin_postgres_test` DB.
- Swagger UI: `http://localhost:8080/api/docs/index.html` (gated by `SWAGGER_ENABLED`).

## Commands (Makefile)
`install-deps`, `build`, `run`, `test` (loads `.env.testing`), `swagger`, `clean`,
`docker-up`, `docker-down`, `docker-logs`.

## Config / env vars
`PORT`, `ENVIRONMENT`, `SWAGGER_ENABLED`, `DB_HOST`, `DB_PORT`, `DB_USER`,
`DB_PASSWORD`, `DB_NAME`, `DB_SSL_MODE`, `DB_MAX_OPEN_CONNS`, `DB_MAX_IDLE_CONNS`.

## External integrations
None yet (no auth provider, no third-party services).

## Constraints / notes
- `swag` CLI required to regenerate docs: `go install github.com/swaggo/swag/cmd/swag@latest`.
- `go.sum` is committed (tracked for reproducible builds).
- No CI pipeline configured yet.
