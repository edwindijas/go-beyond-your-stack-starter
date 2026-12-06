BIN_DIR := bin
BINARY  := $(BIN_DIR)/server
MIGRATIONS_PATH := migrations

# Load DATABASE_URL from .env, but keep a value already set in the environment.
ifeq ($(origin DATABASE_URL),environment)
ENV_DATABASE_URL := $(DATABASE_URL)
endif
-include .env
ifdef ENV_DATABASE_URL
DATABASE_URL := $(ENV_DATABASE_URL)
endif
export

.PHONY: run build test lint db-up db-down migrate-up migrate-down migrate-create sqlc seed validate-catalogue normalise-comparisons

db-up:
	docker compose up -d postgres

db-down:
	docker compose down

run:
	go run ./cmd/server

seed:
	go run ./cmd/seed

validate-catalogue:
	go run ./cmd/validate-catalogue $(path)

normalise-comparisons:
	go run ./cmd/normalise-comparisons $(path)

build:
	mkdir -p $(BIN_DIR)
	go build -o $(BINARY) ./cmd/server

test:
	go test -p 1 ./...

lint:
	@unformatted="$$(gofmt -l .)"; \
	if [ -n "$$unformatted" ]; then \
		echo "gofmt needed for:"; echo "$$unformatted"; exit 1; \
	fi
	go vet ./...

migrate-up:
	migrate -path $(MIGRATIONS_PATH) -database "$$DATABASE_URL" up

migrate-down:
	migrate -path $(MIGRATIONS_PATH) -database "$$DATABASE_URL" down 1

migrate-create:
	@if [ -z "$(name)" ]; then echo "usage: make migrate-create name=<migration_name>"; exit 1; fi
	migrate create -ext sql -dir $(MIGRATIONS_PATH) -seq $(name)
sqlc:
	sqlc generate
