# Product Context

## Problem
A company needs a single, well-documented backend to manage its users/employees
as data (create, look up, update, remove) instead of ad-hoc scripts or spreadsheets.

## How it's used
Consumed as a JSON REST API under `/api/v1`. Clients (internal tools/services) call
the `users` endpoints. Interactive Swagger UI is available at
`/api/docs/index.html` for discovery and manual testing.

## UX / API goals
- Predictable, consistent responses — every response uses the same envelope
  (`success`, `message`, `data`, `error`).
- Clear validation errors (DTO binding with `binding:"required,email"`).
- Self-documenting via OpenAPI so consumers don't guess payloads.

## Differentiators / decisions
- Raw SQL over an ORM — explicit queries, no hidden magic.
- Domain-based layout so the product can scale by adding self-contained features.
