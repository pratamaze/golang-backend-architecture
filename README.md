# Golang Backend Architecture Template

## Description

A clean architecture template for Golang backend services, for small or large projects.
It includes an example feature (`article`, `author`). Replace it with your own.

**Core rule: business logic (`usecase` and `entity`) is independent of frameworks and infrastructure. Gin, GORM, Kafka, and Redis are used only in the outer layers.**

## Quick Start

Requires Go, Docker, and Make. Add `$(go env GOPATH)/bin` to your `PATH`.

```shell
make install-tools       # once: migrate and linters
cp .env.example .env
make up                  # PostgreSQL
make migrate-up
make run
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
4. The Use Case validates the Model and applies business rules
5. The Use Case calls the Repository with an Entity
6. The Repository performs the database operation
7. The Use Case calls a Gateway if needed (cache, event)
8. The Use Case returns a Model, and the Delivery sends the response

The Use Case reaches the Repository and Gateway through interfaces.

## Tech Stack

- [Go](https://github.com/golang/go)
- [PostgreSQL](https://github.com/postgres/postgres)
- [Gin](https://github.com/gin-gonic/gin) (HTTP framework)
- [GORM](https://github.com/go-gorm/gorm) (ORM)
- [golang-migrate](https://github.com/golang-migrate/migrate) (database migration)
- [validator](https://github.com/go-playground/validator) (validation)
- [log/slog](https://pkg.go.dev/log/slog) (logger)
- [Apache Kafka](https://github.com/apache/kafka) with [kafka-go](https://github.com/segmentio/kafka-go) (optional)
- [Redis](https://github.com/redis/redis) with [go-redis](https://github.com/redis/go-redis) (optional)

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
│   ├── gateway/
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
├── .go-arch-lint.yml                  # architecture rules
├── .github/workflows/ci.yml           # tests and lint
├── docker-compose.yml
├── Dockerfile
├── Makefile
├── go.mod
├── LICENSE
└── README.md
```

## Configuration

All settings are in `.env`, used by both Docker Compose and the Makefile. See `.env.example`.

- Write values without quotes, because Make keeps quotes as part of the value.
- `DATABASE_URL` must match `DB_USER`, `DB_PASSWORD`, `DB_NAME`, and `DB_PORT`.

## Commands

| Command | Description |
|---|---|
| `make up` | Start PostgreSQL |
| `make up-all` | Start PostgreSQL, Kafka, and Redis |
| `make down` | Stop containers |
| `make migrate-up` | Apply all migrations |
| `make migrate-down` | Roll back one migration |
| `make run` | Run the API |
| `make worker` | Run the Kafka worker |
| `make test` | Run unit tests |
| `make test-integration` | Run integration tests (needs a migrated database) |
| `make lint` | Check formatting, code, and architecture |

Create a new migration:

```shell
migrate create -ext sql -dir db/migrations -seq create_table_xxx
```

## Kafka and Redis (optional)

> Experimental: not yet fully tested.

Both are disabled by default. Set `KAFKA_ENABLED=true` or `REDIS_ENABLED=true` in `.env`, then run `make up-all`.
The worker requires Kafka.

## Adding a Feature

1. Create a migration.
2. Follow the `article_*` files: entity → model → converter → record → repository → use case → controller → route.
3. Wire it in `config/app.go`.

`author` has no controller because only `article` uses it.

## Rules

- `usecase` owns the interfaces. `repository` and `gateway` implement them.
- GORM tags belong in `repository/*_record.go`.
- All queries go through `Conn(ctx, db)` so they join the active transaction.
- Publish events and invalidate cache after the transaction commits.
- Change the database schema through migration files.

Full rules: [docs/architecture.md](docs/architecture.md).

## API Spec

See [api/openapi.yaml](api/openapi.yaml).

## License

[MIT](LICENSE)