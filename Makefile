.PHONY: help up down dev dev-api dev-web dev-workers build build-api build-web test test-integration test-api lint

help:
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}'

# --- Infrastructure ---------------------------------------------------------
up: ## Start local infra (mongo + dragonfly)
	docker compose up -d

down: ## Stop local infra
	docker compose down

# --- Development ------------------------------------------------------------
dev: ## Run API + web + workers together
	@echo "Starting API (:3000), web (:5173), workers..." && \
	( cd apps/api && go run ./cmd/devserver ) & \
	( cd apps/web && npm run dev ) & \
	( cd workers && ./dev-all.sh ) & \
	wait

dev-api: ## Run the Go devserver alone (:3000)
	cd apps/api && go run ./cmd/devserver

dev-web: ## Run the SvelteKit dev server alone (:5173)
	cd apps/web && npm run dev

dev-workers: ## Run all Python workers
	cd workers && ./dev-all.sh

# --- Build ------------------------------------------------------------------
build: build-api build-web ## Build API + web

build-api:
	cd apps/api && go build ./...

build-web:
	cd apps/web && npm run build

# --- Test / Lint ------------------------------------------------------------
test: ## Run Go tests (fast, no Docker)
	cd apps/api && go test ./...

test-integration: ## Run Go integration tests (testcontainers Mongo, needs Docker)
	cd apps/api && go test -tags integration ./...

lint: ## Lint Go
	cd apps/api && go vet ./...
