# pgxtrace

[![CI](https://github.com/pgx-contrib/pgxtrace/actions/workflows/ci.yml/badge.svg)](https://github.com/pgx-contrib/pgxtrace/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/pgx-contrib/pgxtrace?include_prereleases)](https://github.com/pgx-contrib/pgxtrace/releases)
[![Go Reference](https://pkg.go.dev/badge/github.com/pgx-contrib/pgxtrace.svg)](https://pkg.go.dev/github.com/pgx-contrib/pgxtrace)
[![License](https://img.shields.io/github/license/pgx-contrib/pgxtrace)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![pgx](https://img.shields.io/badge/pgx-v5-blue)](https://github.com/jackc/pgx)

`CompositeTracer` is an immutable, zero-allocation-per-call decorator for
[pgx v5](https://github.com/jackc/pgx) that chains multiple tracers together.
Assign `pgxtrace.New(...)` to `ConnConfig.Tracer` and every database and pool
operation is dispatched to all registered tracers implementing that hook —
query, batch, connect, prepare, copy-from, acquire, and release.

## Installation

```bash
go get github.com/pgx-contrib/pgxtrace
```

## Usage

### Connection pool

```go
config, err := pgxpool.ParseConfig(os.Getenv("PGX_DATABASE_URL"))
if err != nil {
    panic(err)
}

config.ConnConfig.Tracer = pgxtrace.New(
    pgxotel.New(pgxotel.WithScopeName("my-service")),
    pgxprom.NewQueryCollector(),
    &tracelog.TraceLog{Logger: pgxslog.New()},
)

pool, err := pgxpool.NewWithConfig(context.Background(), config)
if err != nil {
    panic(err)
}
defer pool.Close()
```

### Mixing tracer types

Elements can implement any subset of `pgx.QueryTracer`, `pgx.ConnectTracer`,
`pgx.BatchTracer`, `pgx.PrepareTracer`, `pgx.CopyFromTracer`,
`pgxpool.AcquireTracer`, or `pgxpool.ReleaseTracer`. `New` inspects each
element once at construction time, skips `nil` values, and dispatches Start
hooks in registration order and End hooks in reverse (LIFO) order.

### Suppressing internal queries

Tracers that issue synthetic statements on the connection (such as `pgxprof`'s
`EXPLAIN` queries) can mark their context with `pgxtrace.WithInternalQuery(ctx)`
so `CompositeTracer` skips re-entering sibling tracers:

```go
internalCtx := pgxtrace.WithInternalQuery(ctx)
// Queries executed with internalCtx are not dispatched to sibling tracers.
```

## Development

### DevContainer

Open in VS Code with the Dev Containers extension. The environment provides Go,
PostgreSQL 18, and Nix automatically.

```
PGX_DATABASE_URL=postgres://vscode@postgres:5432/pgxtrace?sslmode=disable
```

### Nix

```bash
nix develop          # enter shell with Go
go tool ginkgo run -r --race
```

### Run tests

```bash
# Unit tests only (no database required)
go tool ginkgo run -r --race

# Benchmarks
go test -bench=. -benchmem ./...
```

## License

[MIT](LICENSE)
