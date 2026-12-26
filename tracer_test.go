package pgxtrace_test

import (
	"context"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/pgx-contrib/pgxtrace"
)

type contextKey int

type mockQueryTracer struct {
	id         int
	startCalls int
	endCalls   int
	endLog     *[]int
}

func (m *mockQueryTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	m.startCalls++
	return context.WithValue(ctx, contextKey(m.id), true)
}

func (m *mockQueryTracer) TraceQueryEnd(_ context.Context, _ *pgx.Conn, _ pgx.TraceQueryEndData) {
	m.endCalls++
	if m.endLog != nil {
		*m.endLog = append(*m.endLog, m.id)
	}
}

// mockConnectOnlyTracer implements only pgx.ConnectTracer (not pgx.QueryTracer).
type mockConnectOnlyTracer struct {
	id         int
	startCalls int
	endCalls   int
	endLog     *[]int
}

func (m *mockConnectOnlyTracer) TraceConnectStart(ctx context.Context, _ pgx.TraceConnectStartData) context.Context {
	m.startCalls++
	return context.WithValue(ctx, contextKey(m.id), true)
}

func (m *mockConnectOnlyTracer) TraceConnectEnd(_ context.Context, _ pgx.TraceConnectEndData) {
	m.endCalls++
	if m.endLog != nil {
		*m.endLog = append(*m.endLog, m.id)
	}
}

// mockAllTracer implements all seven pgx and pgxpool tracer interfaces.
type mockAllTracer struct {
	id                 int
	queryStartCalls    int
	queryEndCalls      int
	connectStartCalls  int
	connectEndCalls    int
	batchStartCalls    int
	batchQueryCalls    int
	batchEndCalls      int
	prepareStartCalls  int
	prepareEndCalls    int
	copyFromStartCalls int
	copyFromEndCalls   int
	acquireStartCalls  int
	acquireEndCalls    int
	releaseCalls       int
	endLog             *[]int
}

func (m *mockAllTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	m.queryStartCalls++
	return context.WithValue(ctx, contextKey(m.id), true)
}

func (m *mockAllTracer) TraceQueryEnd(_ context.Context, _ *pgx.Conn, _ pgx.TraceQueryEndData) {
	m.queryEndCalls++
	if m.endLog != nil {
		*m.endLog = append(*m.endLog, m.id)
	}
}

func (m *mockAllTracer) TraceConnectStart(ctx context.Context, _ pgx.TraceConnectStartData) context.Context {
	m.connectStartCalls++
	return context.WithValue(ctx, contextKey(m.id), true)
}

func (m *mockAllTracer) TraceConnectEnd(_ context.Context, _ pgx.TraceConnectEndData) {
	m.connectEndCalls++
	if m.endLog != nil {
		*m.endLog = append(*m.endLog, m.id)
	}
}

func (m *mockAllTracer) TraceBatchStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceBatchStartData) context.Context {
	m.batchStartCalls++
	return context.WithValue(ctx, contextKey(m.id), true)
}

func (m *mockAllTracer) TraceBatchQuery(_ context.Context, _ *pgx.Conn, _ pgx.TraceBatchQueryData) {
	m.batchQueryCalls++
}

func (m *mockAllTracer) TraceBatchEnd(_ context.Context, _ *pgx.Conn, _ pgx.TraceBatchEndData) {
	m.batchEndCalls++
	if m.endLog != nil {
		*m.endLog = append(*m.endLog, m.id)
	}
}

func (m *mockAllTracer) TracePrepareStart(ctx context.Context, _ *pgx.Conn, _ pgx.TracePrepareStartData) context.Context {
	m.prepareStartCalls++
	return context.WithValue(ctx, contextKey(m.id), true)
}

func (m *mockAllTracer) TracePrepareEnd(_ context.Context, _ *pgx.Conn, _ pgx.TracePrepareEndData) {
	m.prepareEndCalls++
	if m.endLog != nil {
		*m.endLog = append(*m.endLog, m.id)
	}
}

func (m *mockAllTracer) TraceCopyFromStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceCopyFromStartData) context.Context {
	m.copyFromStartCalls++
	return context.WithValue(ctx, contextKey(m.id), true)
}

func (m *mockAllTracer) TraceCopyFromEnd(_ context.Context, _ *pgx.Conn, _ pgx.TraceCopyFromEndData) {
	m.copyFromEndCalls++
	if m.endLog != nil {
		*m.endLog = append(*m.endLog, m.id)
	}
}

func (m *mockAllTracer) TraceAcquireStart(ctx context.Context, _ *pgxpool.Pool, _ pgxpool.TraceAcquireStartData) context.Context {
	m.acquireStartCalls++
	return context.WithValue(ctx, contextKey(m.id), true)
}

func (m *mockAllTracer) TraceAcquireEnd(_ context.Context, _ *pgxpool.Pool, _ pgxpool.TraceAcquireEndData) {
	m.acquireEndCalls++
	if m.endLog != nil {
		*m.endLog = append(*m.endLog, m.id)
	}
}

func (m *mockAllTracer) TraceRelease(_ *pgxpool.Pool, _ pgxpool.TraceReleaseData) {
	m.releaseCalls++
}

type noopQueryTracer struct{}

func (noopQueryTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	return ctx
}

func (noopQueryTracer) TraceQueryEnd(_ context.Context, _ *pgx.Conn, _ pgx.TraceQueryEndData) {}

var _ = Describe("CompositeTracer", func() {
	var ctx context.Context

	BeforeEach(func() {
		ctx = context.Background()
	})

	Describe("TraceQueryStart / TraceQueryEnd", func() {
		It("empty composite returns the same context without panic", func() {
			t := pgxtrace.New()
			result := t.TraceQueryStart(ctx, nil, pgx.TraceQueryStartData{})
			Expect(result).To(Equal(ctx))
			Expect(func() { t.TraceQueryEnd(ctx, nil, pgx.TraceQueryEndData{}) }).NotTo(Panic())
		})

		It("nil receiver is safe across all hooks", func() {
			var t *pgxtrace.CompositeTracer
			Expect(t.TraceQueryStart(ctx, nil, pgx.TraceQueryStartData{})).To(Equal(ctx))
			Expect(func() {
				t.TraceQueryEnd(ctx, nil, pgx.TraceQueryEndData{})
				t.TraceConnectStart(ctx, pgx.TraceConnectStartData{})
				t.TraceConnectEnd(ctx, pgx.TraceConnectEndData{})
				t.TracePrepareStart(ctx, nil, pgx.TracePrepareStartData{})
				t.TracePrepareEnd(ctx, nil, pgx.TracePrepareEndData{})
				t.TraceBatchStart(ctx, nil, pgx.TraceBatchStartData{})
				t.TraceBatchQuery(ctx, nil, pgx.TraceBatchQueryData{})
				t.TraceBatchEnd(ctx, nil, pgx.TraceBatchEndData{})
				t.TraceCopyFromStart(ctx, nil, pgx.TraceCopyFromStartData{})
				t.TraceCopyFromEnd(ctx, nil, pgx.TraceCopyFromEndData{})
				t.TraceAcquireStart(ctx, nil, pgxpool.TraceAcquireStartData{})
				t.TraceAcquireEnd(ctx, nil, pgxpool.TraceAcquireEndData{})
				t.TraceRelease(nil, pgxpool.TraceReleaseData{})
			}).NotTo(Panic())
		})

		It("multiple tracers: all called, contexts chained in order, End in LIFO order", func() {
			log := []int{}
			m1 := &mockQueryTracer{id: 1, endLog: &log}
			m2 := &mockQueryTracer{id: 2, endLog: &log}
			t := pgxtrace.New(m1, m2)

			result := t.TraceQueryStart(ctx, nil, pgx.TraceQueryStartData{})
			t.TraceQueryEnd(result, nil, pgx.TraceQueryEndData{})

			Expect(m1.startCalls).To(Equal(1))
			Expect(m2.startCalls).To(Equal(1))
			Expect(result.Value(contextKey(1))).To(BeTrue())
			Expect(result.Value(contextKey(2))).To(BeTrue())
			Expect(log).To(Equal([]int{2, 1}))
		})

		It("skips nil elements without panicking and copies caller slice defensively", func() {
			log := []int{}
			m1 := &mockAllTracer{id: 1, endLog: &log}
			m2 := &mockAllTracer{id: 2, endLog: &log}
			input := []any{nil, m1, nil, m2, nil}
			t := pgxtrace.New(input...)
			input[1] = nil // mutating caller slice must not affect CompositeTracer

			res := t.TraceQueryStart(ctx, nil, pgx.TraceQueryStartData{})
			t.TraceQueryEnd(res, nil, pgx.TraceQueryEndData{})
			Expect(res.Value(contextKey(1))).To(BeTrue())
			Expect(res.Value(contextKey(2))).To(BeTrue())
			Expect(log).To(Equal([]int{2, 1}))
		})
	})

	Describe("TraceConnectStart / TraceConnectEnd", func() {
		It("supports standalone ConnectTracer without QueryTracer", func() {
			log := []int{}
			m1 := &mockConnectOnlyTracer{id: 1, endLog: &log}
			m2 := &mockAllTracer{id: 2, endLog: &log}
			t := pgxtrace.New(m1, m2)

			res := t.TraceConnectStart(ctx, pgx.TraceConnectStartData{})
			t.TraceConnectEnd(res, pgx.TraceConnectEndData{})

			Expect(m1.startCalls).To(Equal(1))
			Expect(m1.endCalls).To(Equal(1))
			Expect(m2.connectStartCalls).To(Equal(1))
			Expect(res.Value(contextKey(1))).To(BeTrue())
			Expect(res.Value(contextKey(2))).To(BeTrue())
			Expect(log).To(Equal([]int{2, 1}))
		})
	})

	Describe("TracePrepareStart / TracePrepareEnd", func() {
		It("chains contexts and calls End in LIFO order", func() {
			log := []int{}
			m1 := &mockAllTracer{id: 1, endLog: &log}
			m2 := &mockAllTracer{id: 2, endLog: &log}
			t := pgxtrace.New(m1, m2)

			res := t.TracePrepareStart(ctx, nil, pgx.TracePrepareStartData{})
			t.TracePrepareEnd(res, nil, pgx.TracePrepareEndData{})

			Expect(res.Value(contextKey(1))).To(BeTrue())
			Expect(res.Value(contextKey(2))).To(BeTrue())
			Expect(log).To(Equal([]int{2, 1}))
		})
	})

	Describe("TraceBatchStart / TraceBatchQuery / TraceBatchEnd", func() {
		It("chains contexts, calls BatchQuery, and calls End in LIFO order", func() {
			log := []int{}
			m1 := &mockAllTracer{id: 1, endLog: &log}
			m2 := &mockAllTracer{id: 2, endLog: &log}
			t := pgxtrace.New(m1, m2)

			res := t.TraceBatchStart(ctx, nil, pgx.TraceBatchStartData{})
			t.TraceBatchQuery(res, nil, pgx.TraceBatchQueryData{})
			t.TraceBatchEnd(res, nil, pgx.TraceBatchEndData{})

			Expect(m1.batchQueryCalls).To(Equal(1))
			Expect(m2.batchQueryCalls).To(Equal(1))
			Expect(res.Value(contextKey(1))).To(BeTrue())
			Expect(res.Value(contextKey(2))).To(BeTrue())
			Expect(log).To(Equal([]int{2, 1}))
		})
	})

	Describe("TraceCopyFromStart / TraceCopyFromEnd", func() {
		It("chains contexts and calls End in LIFO order", func() {
			log := []int{}
			m1 := &mockAllTracer{id: 1, endLog: &log}
			m2 := &mockAllTracer{id: 2, endLog: &log}
			t := pgxtrace.New(m1, m2)

			res := t.TraceCopyFromStart(ctx, nil, pgx.TraceCopyFromStartData{})
			t.TraceCopyFromEnd(res, nil, pgx.TraceCopyFromEndData{})

			Expect(res.Value(contextKey(1))).To(BeTrue())
			Expect(res.Value(contextKey(2))).To(BeTrue())
			Expect(log).To(Equal([]int{2, 1}))
		})
	})

	Describe("TraceAcquireStart / TraceAcquireEnd / TraceRelease", func() {
		It("chains acquire contexts, calls AcquireEnd in LIFO order, and dispatches Release", func() {
			log := []int{}
			m1 := &mockAllTracer{id: 1, endLog: &log}
			m2 := &mockAllTracer{id: 2, endLog: &log}
			t := pgxtrace.New(m1, m2)

			res := t.TraceAcquireStart(ctx, nil, pgxpool.TraceAcquireStartData{})
			t.TraceAcquireEnd(res, nil, pgxpool.TraceAcquireEndData{})
			t.TraceRelease(nil, pgxpool.TraceReleaseData{})

			Expect(res.Value(contextKey(1))).To(BeTrue())
			Expect(res.Value(contextKey(2))).To(BeTrue())
			Expect(log).To(Equal([]int{2, 1}))
			Expect(m1.releaseCalls).To(Equal(1))
			Expect(m2.releaseCalls).To(Equal(1))
		})
	})

	Describe("WithInternalQuery / IsInternalQuery", func() {
		It("reports false for nil or unmarked context and true when marked", func() {
			Expect(pgxtrace.IsInternalQuery(nil)).To(BeFalse())
			Expect(pgxtrace.IsInternalQuery(ctx)).To(BeFalse())

			internal := pgxtrace.WithInternalQuery(ctx)
			Expect(pgxtrace.IsInternalQuery(internal)).To(BeTrue())
			Expect(pgxtrace.IsInternalQuery(pgxtrace.WithInternalQuery(nil))).To(BeTrue())
		})

		It("suppresses dispatch across all context-bearing hooks when marked internal", func() {
			m := &mockAllTracer{id: 1}
			t := pgxtrace.New(m)
			internal := pgxtrace.WithInternalQuery(ctx)

			Expect(t.TraceQueryStart(internal, nil, pgx.TraceQueryStartData{})).To(Equal(internal))
			t.TraceQueryEnd(internal, nil, pgx.TraceQueryEndData{})
			Expect(t.TraceConnectStart(internal, pgx.TraceConnectStartData{})).To(Equal(internal))
			t.TraceConnectEnd(internal, pgx.TraceConnectEndData{})
			Expect(t.TracePrepareStart(internal, nil, pgx.TracePrepareStartData{})).To(Equal(internal))
			t.TracePrepareEnd(internal, nil, pgx.TracePrepareEndData{})
			Expect(t.TraceBatchStart(internal, nil, pgx.TraceBatchStartData{})).To(Equal(internal))
			t.TraceBatchQuery(internal, nil, pgx.TraceBatchQueryData{})
			t.TraceBatchEnd(internal, nil, pgx.TraceBatchEndData{})
			Expect(t.TraceCopyFromStart(internal, nil, pgx.TraceCopyFromStartData{})).To(Equal(internal))
			t.TraceCopyFromEnd(internal, nil, pgx.TraceCopyFromEndData{})
			Expect(t.TraceAcquireStart(internal, nil, pgxpool.TraceAcquireStartData{})).To(Equal(internal))
			t.TraceAcquireEnd(internal, nil, pgxpool.TraceAcquireEndData{})

			Expect(m.queryStartCalls).To(Equal(0))
			Expect(m.queryEndCalls).To(Equal(0))
			Expect(m.connectStartCalls).To(Equal(0))
			Expect(m.connectEndCalls).To(Equal(0))
			Expect(m.prepareStartCalls).To(Equal(0))
			Expect(m.prepareEndCalls).To(Equal(0))
			Expect(m.batchStartCalls).To(Equal(0))
			Expect(m.batchQueryCalls).To(Equal(0))
			Expect(m.batchEndCalls).To(Equal(0))
			Expect(m.copyFromStartCalls).To(Equal(0))
			Expect(m.copyFromEndCalls).To(Equal(0))
			Expect(m.acquireStartCalls).To(Equal(0))
			Expect(m.acquireEndCalls).To(Equal(0))
		})
	})

	Describe("concurrency", func() {
		It("dispatches safely from concurrent goroutines", func() {
			t := pgxtrace.New(noopQueryTracer{}, noopQueryTracer{})
			var wg sync.WaitGroup
			for range 16 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for range 100 {
						c := t.TraceQueryStart(ctx, nil, pgx.TraceQueryStartData{})
						t.TraceQueryEnd(c, nil, pgx.TraceQueryEndData{})
					}
				}()
			}
			wg.Wait()
		})
	})
})

func BenchmarkCompositeTracer_Query(b *testing.B) {
	ctx := context.Background()
	t := pgxtrace.New(noopQueryTracer{}, noopQueryTracer{}, noopQueryTracer{})
	startData := pgx.TraceQueryStartData{SQL: "SELECT 1"}
	endData := pgx.TraceQueryEndData{}

	b.ReportAllocs()
	for b.Loop() {
		c := t.TraceQueryStart(ctx, nil, startData)
		t.TraceQueryEnd(c, nil, endData)
	}
}
