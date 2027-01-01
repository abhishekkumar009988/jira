.PHONY: dev build test test-web test-api test-ai migrate seed up down contrast

dev:
	pnpm dev

build:
	pnpm build && cd apps/api && go build ./...

contrast:
	pnpm contrast:check

test: contrast test-web test-api test-ai

test-web:
	pnpm test

test-api:
	cd apps/api && go test -v ./...

test-ai:
	cd services/ai && pytest

migrate:
	cd apps/api && go run ./cmd/migrate up

seed:
	cd apps/api && go run ./cmd/migrate seed

up:
	docker compose up --build -d

down:
	docker compose down
