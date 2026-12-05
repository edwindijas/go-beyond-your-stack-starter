BIN_DIR := bin
BINARY  := $(BIN_DIR)/server

.PHONY: run build test lint

run:
	go run ./cmd/server

build:
	mkdir -p $(BIN_DIR)
	go build -o $(BINARY) ./cmd/server

test:
	go test ./...

lint:
	@unformatted="$$(gofmt -l .)"; \
	if [ -n "$$unformatted" ]; then \
		echo "gofmt needed for:"; echo "$$unformatted"; exit 1; \
	fi
	go vet ./...
