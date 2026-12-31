SHELL := /bin/bash
# Load .env through the shell so quoting and comments behave like `source`.
ENV := set -a; [ -f .env ] && . ./.env; set +a;

.PHONY: up down api api-e2e web test test-backend test-frontend lint sqlc build admin

up:            ## Start PostgreSQL, Redis, S3 (SeaweedFS), Mailpit
	docker compose up -d postgres redis s3 mailpit

down:
	docker compose down

api:           ## Run the API locally (needs `make up`)
	$(ENV) cd backend && go run ./cmd/api

# Same API, but email always goes to Mailpit, whatever SMTP .env points at:
# E2E signs up throwaway addresses that must never reach a real mail server.
api-e2e:        ## API for Playwright: mail always goes to Mailpit; E2E_API_PORT/E2E_WEB_PORT pick ports
	$(ENV) export SMTP_HOST=localhost SMTP_PORT=1025 SMTP_USERNAME= SMTP_PASSWORD= \
	  RATE_LIMIT_MULTIPLIER=50 PAYMENTS_MODE=sandbox PAYME_MERCHANT_ID=e2e-merchant PAYME_KEY=e2e-sandbox-key \
	  HTTP_ADDR=:$${E2E_API_PORT:-8080} CORS_ALLOWED_ORIGINS=http://localhost:$${E2E_WEB_PORT:-4173}; \
	  cd backend && go run ./cmd/api

web:           ## Run the frontend dev server
	cd frontend && npm run dev

sqlc:          ## Regenerate sqlc code
	cd backend && docker run --rm -v "$$PWD":/src -w /src -u "$$(id -u):$$(id -g)" sqlc/sqlc:latest generate

test: test-backend test-frontend

test-backend:
	$(ENV) cd backend && go vet ./... && go test -race ./...

test-frontend:
	cd frontend && npm run lint && npm run typecheck && npm test -- --run

build:
	cd backend && go build -o bin/api ./cmd/api
	cd frontend && npm run build

admin:         ## Grant a role: make admin EMAIL=you@example.uz [ROLE=admin]
	$(ENV) cd backend && go run ./cmd/topamizctl set-role -email "$(EMAIL)" -role "$(or $(ROLE),admin)"
