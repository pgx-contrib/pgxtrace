// Package pgxtrace provides [CompositeTracer], a zero-allocation-per-call
// decorator for pgx v5 that fans out tracing hooks across multiple tracers.
//
// Construct one with [New] and assign it to [pgx.ConnConfig.Tracer]. Each
// registered tracer only needs to implement the specific pgx or pgxpool tracer
// interfaces it cares about ([pgx.QueryTracer], [pgx.BatchTracer],
// [pgx.ConnectTracer], [pgx.PrepareTracer], [pgx.CopyFromTracer],
// [pgxpool.AcquireTracer], [pgxpool.ReleaseTracer]). Start hooks run in
// registration order while End hooks run in reverse (LIFO) order.
//
// Tracers that execute synthetic queries on the connection (such as pgxprof's
// EXPLAIN queries) can wrap their context with [WithInternalQuery] so
// [CompositeTracer] suppresses re-entrant dispatch to sibling tracers.
package pgxtrace

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	_ pgx.QueryTracer       = (*CompositeTracer)(nil)
	_ pgx.BatchTracer       = (*CompositeTracer)(nil)
	_ pgx.ConnectTracer     = (*CompositeTracer)(nil)
	_ pgx.PrepareTracer     = (*CompositeTracer)(nil)
	_ pgx.CopyFromTracer    = (*CompositeTracer)(nil)
	_ pgxpool.AcquireTracer = (*CompositeTracer)(nil)
	_ pgxpool.ReleaseTracer = (*CompositeTracer)(nil)
)

type internalQueryKey struct{}

// WithInternalQuery returns a derived context marked as an internal query.
// When [IsInternalQuery] is true, [CompositeTracer] skips dispatching hooks to
// child tracers so synthetic statements (e.g. EXPLAIN) do not pollute sibling
// logs, spans, or metrics.
func WithInternalQuery(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, internalQueryKey{}, true)
}

// IsInternalQuery reports whether ctx was marked via [WithInternalQuery].
func IsInternalQuery(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	v, _ := ctx.Value(internalQueryKey{}).(bool)
	return v
}

// CompositeTracer chains multiple pgx and pgxpool tracers into one immutable
// dispatcher. Create instances with [New].
//
// Start methods are called in registration order with chained contexts; End
// methods are called in reverse (LIFO) order, mirroring defer unwinding.
type CompositeTracer struct {
	query    []pgx.QueryTracer
	batch    []pgx.BatchTracer
	connect  []pgx.ConnectTracer
	prepare  []pgx.PrepareTracer
	copyFrom []pgx.CopyFromTracer
	acquire  []pgxpool.AcquireTracer
	release  []pgxpool.ReleaseTracer
}

// New constructs an immutable [*CompositeTracer] from the supplied tracers.
// Nil elements are ignored. Each element is inspected once at construction time
// for [pgx.QueryTracer], [pgx.BatchTracer], [pgx.ConnectTracer],
// [pgx.PrepareTracer], [pgx.CopyFromTracer], [pgxpool.AcquireTracer], and
// [pgxpool.ReleaseTracer], avoiding per-call interface type assertions on the
// hot path.
func New(tracers ...any) *CompositeTracer {
	ct := &CompositeTracer{}
	for _, item := range tracers {
		if item == nil {
			continue
		}
		if t, ok := item.(pgx.QueryTracer); ok {
			ct.query = append(ct.query, t)
		}
		if t, ok := item.(pgx.BatchTracer); ok {
			ct.batch = append(ct.batch, t)
		}
		if t, ok := item.(pgx.ConnectTracer); ok {
			ct.connect = append(ct.connect, t)
		}
		if t, ok := item.(pgx.PrepareTracer); ok {
			ct.prepare = append(ct.prepare, t)
		}
		if t, ok := item.(pgx.CopyFromTracer); ok {
			ct.copyFrom = append(ct.copyFrom, t)
		}
		if t, ok := item.(pgxpool.AcquireTracer); ok {
			ct.acquire = append(ct.acquire, t)
		}
		if t, ok := item.(pgxpool.ReleaseTracer); ok {
			ct.release = append(ct.release, t)
		}
	}
	return ct
}

// TraceConnectStart implements [pgx.ConnectTracer].
func (t *CompositeTracer) TraceConnectStart(ctx context.Context, data pgx.TraceConnectStartData) context.Context {
	if t == nil || IsInternalQuery(ctx) {
		return ctx
	}
	for _, child := range t.connect {
		ctx = child.TraceConnectStart(ctx, data)
	}
	return ctx
}

// TraceConnectEnd implements [pgx.ConnectTracer].
func (t *CompositeTracer) TraceConnectEnd(ctx context.Context, data pgx.TraceConnectEndData) {
	if t == nil || IsInternalQuery(ctx) {
		return
	}
	for i := len(t.connect) - 1; i >= 0; i-- {
		t.connect[i].TraceConnectEnd(ctx, data)
	}
}

// TracePrepareStart implements [pgx.PrepareTracer].
func (t *CompositeTracer) TracePrepareStart(ctx context.Context, conn *pgx.Conn, data pgx.TracePrepareStartData) context.Context {
	if t == nil || IsInternalQuery(ctx) {
		return ctx
	}
	for _, child := range t.prepare {
		ctx = child.TracePrepareStart(ctx, conn, data)
	}
	return ctx
}

// TracePrepareEnd implements [pgx.PrepareTracer].
func (t *CompositeTracer) TracePrepareEnd(ctx context.Context, conn *pgx.Conn, data pgx.TracePrepareEndData) {
	if t == nil || IsInternalQuery(ctx) {
		return
	}
	for i := len(t.prepare) - 1; i >= 0; i-- {
		t.prepare[i].TracePrepareEnd(ctx, conn, data)
	}
}

// TraceQueryStart implements [pgx.QueryTracer].
func (t *CompositeTracer) TraceQueryStart(ctx context.Context, conn *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if t == nil || IsInternalQuery(ctx) {
		return ctx
	}
	for _, child := range t.query {
		ctx = child.TraceQueryStart(ctx, conn, data)
	}
	return ctx
}

// TraceQueryEnd implements [pgx.QueryTracer].
func (t *CompositeTracer) TraceQueryEnd(ctx context.Context, conn *pgx.Conn, data pgx.TraceQueryEndData) {
	if t == nil || IsInternalQuery(ctx) {
		return
	}
	for i := len(t.query) - 1; i >= 0; i-- {
		t.query[i].TraceQueryEnd(ctx, conn, data)
	}
}

// TraceBatchStart implements [pgx.BatchTracer].
func (t *CompositeTracer) TraceBatchStart(ctx context.Context, conn *pgx.Conn, data pgx.TraceBatchStartData) context.Context {
	if t == nil || IsInternalQuery(ctx) {
		return ctx
	}
	for _, child := range t.batch {
		ctx = child.TraceBatchStart(ctx, conn, data)
	}
	return ctx
}

// TraceBatchQuery implements [pgx.BatchTracer].
func (t *CompositeTracer) TraceBatchQuery(ctx context.Context, conn *pgx.Conn, data pgx.TraceBatchQueryData) {
	if t == nil || IsInternalQuery(ctx) {
		return
	}
	for _, child := range t.batch {
		child.TraceBatchQuery(ctx, conn, data)
	}
}

// TraceBatchEnd implements [pgx.BatchTracer].
func (t *CompositeTracer) TraceBatchEnd(ctx context.Context, conn *pgx.Conn, data pgx.TraceBatchEndData) {
	if t == nil || IsInternalQuery(ctx) {
		return
	}
	for i := len(t.batch) - 1; i >= 0; i-- {
		t.batch[i].TraceBatchEnd(ctx, conn, data)
	}
}

// TraceCopyFromStart implements [pgx.CopyFromTracer].
func (t *CompositeTracer) TraceCopyFromStart(ctx context.Context, conn *pgx.Conn, data pgx.TraceCopyFromStartData) context.Context {
	if t == nil || IsInternalQuery(ctx) {
		return ctx
	}
	for _, child := range t.copyFrom {
		ctx = child.TraceCopyFromStart(ctx, conn, data)
	}
	return ctx
}

// TraceCopyFromEnd implements [pgx.CopyFromTracer].
func (t *CompositeTracer) TraceCopyFromEnd(ctx context.Context, conn *pgx.Conn, data pgx.TraceCopyFromEndData) {
	if t == nil || IsInternalQuery(ctx) {
		return
	}
	for i := len(t.copyFrom) - 1; i >= 0; i-- {
		t.copyFrom[i].TraceCopyFromEnd(ctx, conn, data)
	}
}

// TraceAcquireStart implements [pgxpool.AcquireTracer].
func (t *CompositeTracer) TraceAcquireStart(ctx context.Context, pool *pgxpool.Pool, data pgxpool.TraceAcquireStartData) context.Context {
	if t == nil || IsInternalQuery(ctx) {
		return ctx
	}
	for _, child := range t.acquire {
		ctx = child.TraceAcquireStart(ctx, pool, data)
	}
	return ctx
}

// TraceAcquireEnd implements [pgxpool.AcquireTracer].
func (t *CompositeTracer) TraceAcquireEnd(ctx context.Context, pool *pgxpool.Pool, data pgxpool.TraceAcquireEndData) {
	if t == nil || IsInternalQuery(ctx) {
		return
	}
	for i := len(t.acquire) - 1; i >= 0; i-- {
		t.acquire[i].TraceAcquireEnd(ctx, pool, data)
	}
}

// TraceRelease implements [pgxpool.ReleaseTracer].
func (t *CompositeTracer) TraceRelease(pool *pgxpool.Pool, data pgxpool.TraceReleaseData) {
	if t == nil {
		return
	}
	for _, child := range t.release {
		child.TraceRelease(pool, data)
	}
}
