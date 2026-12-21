include .env

.PHONY: run test audit build migrate sqlc promote up down

run:
	go run ./cmd/api -env=development

build:
	go build -ldflags="-X main.version=$(shell git describe --tags --always --dirty 2>/dev/null || echo dev)" -o bin/api ./cmd/api

test:
	go test -v ./...

audit:
	go vet ./...
	staticcheck ./...
	govulncheck ./...
	go mod verify

migrate:
	migrate -path ./migrations -database "$(DB_DSN)" up

sqlc:
	sqlc generate

promote:
	@if [ -z "$(EMAIL)" ]; then echo "Usage: make promote EMAIL=user@example.com"; exit 1; fi
	psql "$(DB_DSN)" -c "INSERT INTO users_permissions (user_id, permission_id) SELECT u.id, p.id FROM users u, permissions p WHERE u.email = '$(EMAIL)' AND p.code = 'admin:all' ON CONFLICT DO NOTHING;"

up:
	docker compose up -d --build

down:
	docker compose down
