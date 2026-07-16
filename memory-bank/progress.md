# Progress

## Working
- User CRUD: create, get, list, update, delete (`/api/v1/users`). ✓ Verified via
  live run (create returns 201 with envelope).
- Health check `/health`. ✓
- DB connection + startup migration (`users` table). ✓
- Swagger UI at `/api/docs/index.html`. ✓ Verified (200, serves spec).
- `make test` green with isolated `.env.testing`. ✓

## In progress
- Onboarding / baseline hardening (this session).

## Planned
- Richer user-management features (roles, search/filtering, pagination, etc.).
- Authentication & authorization.
- CI pipeline.

## Known issues
- CORS: `internal/common/middleware/cors.go` sets `Allow-Origin: *` together with
  `Allow-Credentials: true` (invalid + insecure). Not fixed yet.
- No secure HTTP headers middleware.
- Test coverage is minimal — only `internal/config` has unit tests; no
  handler/service/repository or integration tests yet.
- Update DTO allows partial update but `binding:"email"` still validates when email
  is empty-string-updated — confirm intended behavior when adding tests.

## Milestones
- 2026-07-10: Onboarded to Claude context; Swagger + test isolation added.
