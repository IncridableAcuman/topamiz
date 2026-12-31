# TOPAMIZ — project instructions

Lost & Found marketplace for Uzbekistan. Connects people who lost items with people who found them:
listings → matching → ownership verification → private chat → safe handover; optional reward + commission.

Read first: `docs/ARCHITECTURE.md`, `docs/DECISIONS.md` (Product Owner decisions), `docs/ROADMAP.md` (phase status).

## Stack
Backend: Go 1.26, Chi, pgx/v5, sqlc (via `make sqlc`, Docker image), Goose (migrations embedded, applied on startup),
Redis, slog, Argon2id + JWT/refresh rotation (Phase 1), WebSocket (Phase 6), OpenAPI 3.1 in `backend/api/openapi.yaml`.
Frontend: React 19, Vite, TypeScript, Tailwind v4, shadcn/ui (Base UI flavour — use `render`/`buttonVariants`, not `asChild`),
React Router, TanStack Query, React Hook Form + Zod, Zustand where needed. UI copy is Uzbek (Latin).

## Architecture rules
- Modular monolith: `backend/internal/<module>/` with handler → service → repository. No business logic in handlers.
  Modules talk through service interfaces, never through each other's tables. No circular deps.
- Shared infra only in `internal/platform/`. Errors via `httpx.Error`; never leak internal details.
- DB transactions for multi-record operations. Every schema change is a new Goose migration.
- Frontend: API hooks per module in `src/features/<module>/`, all HTTP through `src/lib/api.ts`.
- Design tokens in `src/index.css` (`primary` teal, `lost`, `found`). Don't redesign accepted UI.

## Business rules (non-negotiable)
1. Phone numbers / private contacts are never exposed; communication via platform chat.
2. Private verification info (IMEI, hidden marks, answers) never appears in public API responses.
3. Ownership verified before return; matching score alone never reveals ownership.
4. Users cannot claim their own found listings. Multiple claims supported.
5. Rewards optional (D3); amount negotiated by both sides (D2). Commission admin-configurable.
6. Money = integer tiyin (BIGINT), never floats. Currency UZS only (D1).
7. Payment success only from verified provider webhooks, never from the frontend. Idempotent processing.
8. No fake escrow. Holding/payout only through a legally supported provider model — needs PO approval.
9. Every financial state transition and admin action gets an audit record.
10. Handover needs explicit confirmation by both parties. Disputes and refunds supported.

## Security
Argon2id, refresh-token hashing + rotation, RBAC (public registration never grants admin), rate limiting,
input validation, secure headers, private file access, webhook signature verification, sensitive-data redaction
(logger already redacts password/token/phone/secret keys). Never hardcode or commit secrets (`.env` is ignored).

## Workflow per phase
Inspect repo + git log → plan → implement backend and frontend together → migrations → tests → OpenAPI → docs
→ run tests → fix → commit in meaningful steps (user wants incremental commits) → completion report.
Never report tests as passing unless they ran. No `git reset --hard`, `git clean -fd`, destructive DB commands.
Decisions on payment provider, escrow, commission, legal/privacy, settlement → document options in
`docs/DECISIONS.md` and ask the Product Owner; continue independent work meanwhile.

## Commands
`make up` (Postgres :5433, Redis :6380, S3 :9000, Mailpit UI :8025) · `make api` · `make web` · `make test` · `make sqlc`
`cd frontend && npm run test:e2e`. Local Postgres/Redis already occupy 5432/6379 on this machine.
