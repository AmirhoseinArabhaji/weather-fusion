.PHONY: dev build start lint format type-check test install clean help

dev: ## Start the Next.js dev server
	npm run dev

build: ## Build the production bundle
	npm run build

start: ## Start the production server
	npm run start

lint: ## Run ESLint
	npm run lint

format: ## Format source files with Prettier
	npm run format

type-check: ## Type-check without emitting
	npm run typecheck

test: ## Run unit tests
	npm test

install: ## Install dependencies
	npm install

clean: ## Remove build artifacts
	rm -rf .next out

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) \
	  | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'
