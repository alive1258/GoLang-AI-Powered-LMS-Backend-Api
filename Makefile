.PHONY: run build test migrate docker-up docker-down

run:
	go run ./cmd/api

build:
	CGO_ENABLED=0 go build -o bin/api ./cmd/api

test:
	go test ./... -count=1

migrate:
	psql $$DATABASE_URL -f internal/database/migrations/000001_init.up.sql

docker-up:
	docker compose -f deployments/docker/docker-compose.yml up -d --build

docker-down:
	docker compose -f deployments/docker/docker-compose.yml down

lint:
	golangci-lint run