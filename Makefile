
-include .env
export

MIGRATE ?= migrate
GOBIN ?= $(shell go env GOPATH)/bin
GOLANGCI_LINT ?= $(GOBIN)/golangci-lint
GO_ARCH_LINT ?= $(GOBIN)/go-arch-lint

.PHONY: up up-all down migrate-up migrate-down run worker test test-integration install-tools lint

# Infrastructure
up:
	docker compose up -d --wait postgres

up-all:
	docker compose --profile kafka --profile redis up -d --wait

down:
	docker compose down

# Database migrations
migrate-up:
	$(MIGRATE) -database "$(DATABASE_URL)" -path db/migrations up

migrate-down:
	$(MIGRATE) -database "$(DATABASE_URL)" -path db/migrations down 1

# Application
run:
	go run ./cmd/api

worker:
	go run ./cmd/worker

# Testing
test:
	go test ./...

test-integration:
	go test -tags=integration ./test/...

# Development tools
install-tools:
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.19.0
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
	go install github.com/fe3dback/go-arch-lint@v1.19.3

lint:
	@[ -z "$(shell gofmt -l .)" ] || (echo "run gofmt -w ." && gofmt -l . && exit 1)
	go vet ./...
	$(GOLANGCI_LINT) run ./...
	$(GO_ARCH_LINT) check --arch-file .go-arch-lint.yml
