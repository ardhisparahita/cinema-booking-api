-include .env
export

DB_URL = mysql://$(DB_USER):$(DB_PASSWORD)@tcp($(DB_HOST):$(DB_PORT))/$(DB_NAME)

.PHONY: up down run build test vet fmt tidy openapi-check migrate-up migrate-down migrate-new

up:
	docker compose up -d

down:
	docker compose down

run:
	go run ./cmd

build:
	go build -o bin/api ./cmd

test:
	go test ./... -race -count=1

vet:
	go vet ./...

fmt:
	gofmt -w .

tidy:
	go mod tidy

# Requires: pip install pyyaml openapi-spec-validator
openapi-check:
	python scripts/check_openapi.py

# Requires: go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
migrate-up:
	migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path migrations -database "$(DB_URL)" down 1

migrate-new:
	migrate create -ext sql -dir migrations -seq $(name)
