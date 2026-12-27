# `make <target>` from the repo root. Run `make help` to list targets.
.PHONY: help db-up db-down db-reset db-shell run build test fmt vet tidy

help: ## show this help
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-10s\033[0m %s\n",$$1,$$2}'

db-up: ## start Postgres in Docker and wait until it is healthy
	docker compose up -d --wait postgres

db-down: ## stop Postgres (data is kept)
	docker compose down

db-reset: ## stop Postgres AND delete all its data
	docker compose down -v

db-shell: ## open psql inside the Postgres container
	docker compose exec postgres psql -U nexus -d nexus

run: ## run the API (reads backend/.env)
	cd backend && go run ./cmd/api

build: ## compile the API binary to backend/bin/api
	cd backend && go build -o bin/api ./cmd/api

test: ## run all Go tests
	cd backend && go test ./...

fmt: ## format Go code
	cd backend && gofmt -w .

vet: ## static checks
	cd backend && go vet ./...

tidy: ## sync go.mod / go.sum with imports
	cd backend && go mod tidy
