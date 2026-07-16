# Project Brief

## Name
Users Management API (`go-gin-postgres`)

## One-liner
REST API for managing the users/employees of a company, built on a domain-based
Gin + PostgreSQL architecture.

## Core goals
- Provide CRUD (and later richer management) for company users.
- Serve as the seed of a specific product — grown feature-by-feature, not kept as a
  generic template.
- Keep a clean, scalable feature-based structure so new domains drop in consistently.

## Target users
Internal — the company's systems/teams that need to create, read, update, and
delete user records via a documented HTTP API.

## Out of scope (for now)
- Authentication / authorization (no auth layer yet).
- Roles/permissions, org hierarchy, and other user-management domain features
  (planned, not built).
- Non-user domains.
