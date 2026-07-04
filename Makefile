.PHONY: run build test test-integration lint tidy

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./... -cover

# Needs Docker (spins up real Postgres via testcontainers-go). Excluded from
# `make test` / plain `go test ./...` so CI without Docker still passes.
test-integration:
	go test -tags=integration ./... -cover

lint:
	go vet ./...

tidy:
	go mod tidy
