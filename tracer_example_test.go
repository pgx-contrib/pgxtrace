package pgxtrace_test

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgx-contrib/pgxtrace"
)

type auditTracer struct{}

func (auditTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	return ctx
}

func (auditTracer) TraceQueryEnd(_ context.Context, _ *pgx.Conn, _ pgx.TraceQueryEndData) {}

func ExampleNew() {
	dsn := os.Getenv("PGX_DATABASE_URL")
	if dsn == "" {
		return
	}

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		panic(err)
	}

	config.ConnConfig.Tracer = pgxtrace.New(
		auditTracer{},
		// Combine with pgxotel.New(...), pgxprom.NewQueryCollector(...),
		// &tracelog.TraceLog{Logger: pgxslog.New(...)}, pgxprof.New(...), etc.
	)

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		panic(err)
	}
	defer pool.Close()

	var n int
	if err := pool.QueryRow(context.Background(), "SELECT 1").Scan(&n); err != nil {
		panic(err)
	}
	fmt.Println(n)
}
