# `make <target>` from the repo root. Run `make help` to list targets.
.PHONY: help db-up db-down db-reset db-shell migrate-up migrate-down migrate-status migrate-create sqlc run build test test-db fmt vet tidy

help: ## show this help
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-16s\033[0m %s\n",$$1,$$2}'

db-up: ## start Postgres in Docker and wait until it is healthy
	docker compose up -d --wait postgres

db-down: ## stop Postgres (data is kept)
	docker compose down

db-reset: ## stop Postgres AND delete all its data
	docker compose down -v

db-shell: ## open psql inside the Postgres container
	docker compose exec postgres psql -U nexus -d nexus

migrate-up: ## apply pending migrations
	cd backend && go run ./cmd/migrate up

migrate-down: ## roll back last migration
	cd backend && go run ./cmd/migrate down

migrate-status: ## show migration status
	cd backend && go run ./cmd/migrate status

migrate-create: ## new migration, usage: make migrate-create name=add_projects
	cd backend && go run ./cmd/migrate create $(name)

sqlc: ## generate go code from sql queries
	cd backend && sqlc generate

run: ## run the API (reads backend/.env)
	cd backend && go run ./cmd/api

build: ## compile binaries to backend/bin
	cd backend && go build -o bin/api ./cmd/api && go build -o bin/migrate ./cmd/migrate

test: ## run all Go tests
	cd backend && go test ./...

test-db: ## run tests including the ones that need postgres
	cd backend && TEST_DATABASE_URL='postgres://nexus:nexus@localhost:5433/nexus?sslmode=disable' go test ./... -count=1

fmt: ## format Go code
	cd backend && gofmt -w .

vet: ## static checks
	cd backend && go vet ./...

tidy: ## sync go.mod / go.sum with imports
	cd backend && go mod tidy
