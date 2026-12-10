COMPOSE = docker compose --env-file .env -f docker/docker-compose.yml

.PHONY: help run build vet tidy test frontend-test smoke migrate migrate-down deps-up deps-down frontend-install frontend-dev frontend-build compose-build compose-up compose-down compose-ps compose-logs

help:
	@echo "run              - run API"
	@echo "build            - build api/migrate binaries"
	@echo "vet              - go vet"
	@echo "tidy             - go mod tidy"
	@echo "test             - go vet + unit tests with coverage"
	@echo "frontend-test    - vitest"
	@echo "smoke            - end-to-end check against running stack"
	@echo "migrate          - apply migrations"
	@echo "migrate-down     - rollback migrations"
	@echo "deps-up          - start Postgres and Redis for local dev"
	@echo "deps-down        - stop Postgres and Redis"
	@echo "frontend-install - npm install"
	@echo "frontend-dev     - vite dev server"
	@echo "frontend-build   - vite production build"
	@echo "compose-build    - build backend image"
	@echo "compose-up       - start whole stack"
	@echo "compose-down     - stop whole stack"
	@echo "compose-ps       - show compose status"
	@echo "compose-logs     - follow compose logs"

run:
	go -C backend run ./cmd/api

build:
	go -C backend build -o bin/api ./cmd/api
	go -C backend build -o bin/migrate ./cmd/migrate

vet:
	go -C backend vet ./...

test:
	go -C backend vet ./...
	go -C backend test ./... -cover

frontend-test:
	npm --prefix frontend run test

smoke:
	bash scripts/smoke.sh

tidy:
	go -C backend mod tidy

migrate:
	go -C backend run ./cmd/migrate

migrate-down:
	go -C backend run ./cmd/migrate -down

deps-up:
	$(COMPOSE) up -d --wait postgres redis

deps-down:
	$(COMPOSE) stop postgres redis

frontend-install:
	npm --prefix frontend install

frontend-dev:
	npm --prefix frontend run dev

frontend-build:
	npm --prefix frontend run build

compose-build:
	$(COMPOSE) build

compose-up:
	$(COMPOSE) up -d

compose-down:
	$(COMPOSE) down

compose-ps:
	$(COMPOSE) ps

compose-logs:
	$(COMPOSE) logs -f
