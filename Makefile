SHELL := /bin/bash
-include .env
export

.PHONY: up down api web test test-backend test-frontend lint sqlc build

up:            ## Start PostgreSQL, Redis, MinIO
	docker compose up -d postgres redis minio

down:
	docker compose down

api:           ## Run the API locally (needs `make up`)
	cd backend && go run ./cmd/api

web:           ## Run the frontend dev server
	cd frontend && npm run dev

sqlc:          ## Regenerate sqlc code
	cd backend && docker run --rm -v "$$PWD":/src -w /src -u "$$(id -u):$$(id -g)" sqlc/sqlc:latest generate

test: test-backend test-frontend

test-backend:
	cd backend && go vet ./... && go test -race ./...

test-frontend:
	cd frontend && npm run lint && npm run typecheck && npm test -- --run

build:
	cd backend && go build -o bin/api ./cmd/api
	cd frontend && npm run build
