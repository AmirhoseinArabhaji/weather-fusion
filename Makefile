.PHONY: dev-backend dev-frontend build test lint \
        infra-up infra-down docker-build docker-up docker-down help

dev-backend: ## Run backend with hot reload
	$(MAKE) -C backend dev

dev-frontend: ## Run Next.js dev server
	$(MAKE) -C frontend dev

build: ## Build backend binary
	$(MAKE) -C backend build

test: ## Run backend and frontend tests
	$(MAKE) -C backend test
	$(MAKE) -C frontend test

lint: ## Run backend and frontend linters
	$(MAKE) -C backend lint
	$(MAKE) -C frontend lint

infra-up: ## Start Redis
	docker compose up -d redis

infra-down: ## Stop Redis
	docker compose stop redis

docker-build: ## Build Docker images
	docker compose build

docker-up: ## Start the full stack
	docker compose up --build

docker-down: ## Stop the stack and remove volumes
	docker compose down -v

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) \
	  | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'
