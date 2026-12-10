# Golang Clean Architecture Template

## Description

A clean architecture template for Golang backend services, for small or large projects.
It includes an example feature (`article`, `author`). Replace it with your own.

**Core rule: `usecase` and `entity` never import Gin, GORM, Kafka or Redis.**

## Quick Start

Requires Go, Docker and the `migrate` CLI with the PostgreSQL driver:

```shell
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

Then, in bash:

```shell
cp .env.example .env
set -a; source .env; set +a
docker compose up -d --wait      # PostgreSQL
migrate -database "$DATABASE_URL" -path db/migrations up
go run ./cmd/api
```

## Architecture

```mermaid
flowchart LR
    Client([Client]) --> Delivery
    Broker([Kafka]) -.-> Delivery
    Delivery --> UseCase[Use Case]
    UseCase --> Repository
    UseCase -.-> Gateway
    Repository --> DB[(PostgreSQL)]
    Gateway -.-> External([Kafka / Redis])
```

Dotted lines are optional.

1. An external system sends a request (HTTP or messaging)
2. The Delivery creates a Model from the request data
3. The Delivery calls the Use Case with the Model
4. The Use Case validates the Model and creates an Entity
5. The Use Case calls the Repository with the Entity
6. The Repository performs the database operation
7. The Use Case calls a Gateway if needed (cache, event)
8. The Use Case returns a Model, and the Delivery sends the response

The Use Case reaches the Repository and Gateway through interfaces.

## Tech Stack

- Golang : https://github.com/golang/go
- PostgreSQL (Database) : https://github.com/postgres/postgres
- Apache Kafka (optional) : https://github.com/apache/kafka
- Redis (optional) : https://github.com/redis/redis

## Framework & Library

- Gin (HTTP Framework) : https://github.com/gin-gonic/gin
- GORM (ORM) : https://github.com/go-gorm/gorm
- Golang Migrate (Database Migration) : https://github.com/golang-migrate/migrate
- Go Playground Validator (Validation) : https://github.com/go-playground/validator
- log/slog (Logger) : https://pkg.go.dev/log/slog
- kafka-go (Kafka Client) : https://github.com/segmentio/kafka-go
- go-redis (Redis Client) : https://github.com/redis/go-redis

## Project Structure

```
.
├── api/openapi.yaml
├── cmd/
│   ├── api/main.go                    # HTTP server
│   └── worker/main.go                 # optional: consumers
├── db/migrations/
│   ├── 000001_create_table_authors.up.sql
│   ├── 000001_create_table_authors.down.sql
│   ├── 000002_create_table_articles.up.sql
│   └── 000002_create_table_articles.down.sql
├── docs/architecture.md
├── internal/
│   ├── apperror/
│   │   └── errors.go                  # shared error kinds
│   ├── config/
│   │   ├── app.go                     # wiring
│   │   ├── config.go                  # reads and validates env
│   │   ├── database.go
│   │   ├── gin.go                     # HTTP framework setup
│   │   ├── kafka.go                   # optional
│   │   ├── logger.go
│   │   ├── redis.go                   # optional
│   │   └── validator.go
│   ├── delivery/
│   │   ├── http/
│   │   │   ├── article_controller.go
│   │   │   ├── error.go               # apperror -> status and body
│   │   │   ├── middleware/
│   │   │   │   └── request_id_middleware.go
│   │   │   └── route/
│   │   │       └── route.go
│   │   └── messaging/                 # optional
│   │       ├── article_consumer.go
│   │       └── consumer.go
│   ├── entity/
│   │   ├── article_entity.go
│   │   └── author_entity.go
│   ├── gateway/                       # optional
│   │   ├── cache/
│   │   │   ├── noop_cache.go
│   │   │   └── redis_cache.go
│   │   └── messaging/
│   │       ├── kafka_publisher.go
│   │       └── noop_publisher.go
│   ├── model/
│   │   ├── article_event.go
│   │   ├── article_model.go
│   │   ├── author_model.go
│   │   ├── event.go
│   │   └── converter/
│   │       ├── article_converter.go
│   │       └── author_converter.go
│   ├── repository/
│   │   ├── article_record.go
│   │   ├── article_repository.go
│   │   ├── author_record.go
│   │   ├── author_repository.go
│   │   └── transactor.go
│   └── usecase/
│       ├── article_usecase.go
│       ├── article_usecase_test.go
│       ├── author_usecase.go
│       └── port.go                    # shared interfaces
├── test/
│   ├── article_test.go                # integration test
│   └── helper_test.go
├── .env.example
├── .gitignore
├── .github/workflows/ci.yml           # tests and lint
├── docker-compose.yml
├── Dockerfile                         # container image
├── Makefile                           # command shortcuts
├── LICENSE
└── README.md
```

## Rules

- `usecase` owns the interfaces. `repository` and `gateway` implement them.
- GORM tags live in `repository/*_record.go`, never in `entity`.
- Every query, including `Raw` and `Exec`, goes through `Conn(ctx, db)`. Using `db` directly escapes the transaction.
- Publish events and invalidate cache after the transaction commits.
- Do not use GORM `AutoMigrate` in production.

Full rules (dependencies, transactions, events, cache, production checklist): [docs/architecture.md](docs/architecture.md).

## Adding a Feature

Create a migration, then follow the `article_*` files:
entity → model → converter → record → repository → use case → controller → route.
Wire it in `config/app.go`.

`author` has no controller: it is only used by `article`. Add one when you need its endpoints.

## Configuration

All configuration comes from environment variables. See `.env.example`.

```shell
cp .env.example .env
set -a; source .env; set +a     # load into the current shell
```

Quote values that contain spaces or `&`.

## API Spec

All API specs are in the `api` folder.

## Database Migration

All migrations are in the `db/migrations` folder.

### Create Migration

```shell
migrate create -ext sql -dir db/migrations -seq create_table_xxx
```

### Run Migration

```shell
migrate -database "$DATABASE_URL" -path db/migrations up
```

## Run Application

### Start dependencies

```shell
docker compose up -d                                    # PostgreSQL
docker compose --profile kafka --profile redis up -d    # with Kafka and Redis
```

### Run unit test

```shell
go test -v ./internal/...
```

### Run integration test

Start PostgreSQL and run the migrations first. Integration test files must start with `//go:build integration`.

```shell
go test -v -tags=integration ./test/...
```

### Run web server

```shell
go run ./cmd/api
```

### Run worker

Requires `KAFKA_ENABLED=true`.

```shell
go run ./cmd/worker
```

## License

[MIT](LICENSE)