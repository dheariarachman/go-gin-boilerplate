# Active Context

## Current focus
Onboarding the existing boilerplate to Claude's context system (CLAUDE.md +
memory bank) and hardening the baseline before feature work begins.

## Recent changes (this session — 2026-07-10)
- Added `CLAUDE.md` (project context for Claude).
- Set up Swagger/OpenAPI: swaggo deps, handler annotations, `/api/docs` route gated
  by `SWAGGER_ENABLED`, `make swagger` target, generated `docs/`.
- Added test isolation: `.env.testing(.example)`, `.gitignore` entry, `make test`
  loads test env, added `internal/config/config_test.go`.
- Quick fixes: un-ignored `go.sum`; aligned Go version (Dockerfile → golang:1.24-alpine,
  go.mod at 1.23.0/toolchain 1.24.1, README → Go 1.23+); fixed README migrations section.
- Initialized `memory-bank/`.

## Active decisions
- CORS is intentionally NOT fixed yet (known gap — wildcard origin + credentials).
  Deferred; must be addressed before production.

## Next steps
1. Design the real user-management domain features (beyond basic CRUD).
2. Add auth/authorization (currently none).
3. Fix CORS to env-driven allowed origins + add secure headers.
4. Set up CI.
