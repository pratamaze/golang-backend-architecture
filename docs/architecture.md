# Architecture Guide

## Dependency Rules

| Package | May import (from this project, plus key libraries) |
|---|---|
| `entity` | `apperror` |
| `model` | nothing |
| `model/converter` | `entity`, `model` |
| `usecase` | `entity`, `model`, `model/converter`, `apperror`, validator, google/uuid |
| `repository` | `entity`, `apperror`, GORM |
| `gateway/*` | `model`, `apperror`, client libraries |
| `delivery/http` | `usecase`, `model`, `apperror`, Gin |
| `delivery/http/middleware` | `delivery/http`, `apperror`, Gin |
| `delivery/http/route` | `delivery/http`, `delivery/http/middleware`, Gin |
| `delivery/messaging` | `usecase`, `model`, `apperror`, Kafka client |
| `config` | everything (it wires) |
| `cmd/*` | `config` |

Only `cmd` imports `config`. Enforce these rules in CI with an architecture linter (for example go-arch-lint) that lists every sub-package.

## Entities, Models and Ports

- `entity` holds data and business rules. Records in `repository` map to and from entities.
- Validate in the use case with `validate` tags (not Gin's `binding`), so HTTP and consumers share the checks.
- Interfaces used by more than one use case go in `usecase/port.go`. Others stay in their use case file.
- Repository ports use entity types. Gateway ports use model types or primitives.
- Across features, declare a small interface (for example `AuthorReader`) and connect it to the other feature's use case in `config/app.go`.
- `author` has no controller because only `article` uses it.

## Transactions

```go
type txKey struct{}

func (t *Transactor) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return fn(ctx) // join the outer transaction
	}
	return t.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

// Conn returns the active transaction, or db when there is none.
func Conn(ctx context.Context, db *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return tx.WithContext(ctx)
	}
	return db.WithContext(ctx)
}
```

- Every query, including `Raw` and `Exec`, goes through `Conn`.
- Always return the error of a nested call. Swallowing it can commit partial work.
- Do not call Kafka or Redis inside a transaction. Writing to an outbox table is allowed.
- Do not pass the transaction `ctx` to goroutines that may outlive it.
- Cover rollback and nested calls with integration tests.

## Events

- Publish after commit. The event is lost if the process crashes or Kafka is down at that moment.
- If events must not be lost, use a transactional outbox. The publish call moves inside the transaction, so the use case changes.
- With several outbox relays, claim rows with `FOR UPDATE SKIP LOCKED`.
- With `KAFKA_ENABLED=false`, a no-op publisher discards events.

## Consumers

Process first, then commit the offset (kafka-go: `FetchMessage`, then `CommitMessages`). Handlers are idempotent, and events carry an `event_id`.

| Error (check with `errors.Is`) | Action |
|---|---|
| Invalid input | Dead-letter topic, no retries |
| Event already applied | Treat as success |
| Anything else | Limited retries with backoff, then dead-letter topic |

Commit a dead-lettered message only after the dead-letter write succeeds.

## Cache

- Use a short timeout (for example 100 to 200 ms).
- A read error is a cache miss. A write or invalidation error is logged and does not fail the request.
- Every entry has a TTL. Invalidate after commit.
- With `REDIS_ENABLED=false`, every read is a miss.

## Switching the HTTP Framework

Rewrite `delivery/http/` (controllers, middleware, routes), replace `config/gin.go`, and adjust server creation and shutdown.
Business logic, models, repositories and gateways stay. Packages that import both `net/http` and `delivery/http` need an alias.

## Growing

| Project size | Use |
|---|---|
| Small | API, use cases, PostgreSQL, migrations, unit tests |
| Medium | + worker, Kafka, Redis, integration tests, metrics |
| Large | + outbox, tracing, enforced boundaries between features |

When layer folders get crowded, consider `internal/<feature>/` and keep the same dependency rules.

## Production Checklist

- [ ] Graceful shutdown for API and worker
- [ ] `http.Server` timeouts
- [ ] Database connection pool limits
- [ ] `/healthz` (process alive) and `/readyz` (database reachable)
- [ ] A Kafka or Redis outage does not mark the API as not ready
- [ ] Request ID in `slog` logs
- [ ] CI runs tests, `golangci-lint` and the architecture lint
