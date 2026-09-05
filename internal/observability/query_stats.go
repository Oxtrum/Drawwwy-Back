package observability

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
)

type requestStatsKey struct{}
type queryStartKey struct{}

type requestStats struct {
	queries    atomic.Int64
	queryNanos atomic.Int64
}

type QueryStats struct {
	Count    int64
	Duration time.Duration
}

// WithQueryStats attaches request-scoped database counters. Queries executed
// with a derived context are recorded by QueryTracer.
func WithQueryStats(ctx context.Context) context.Context {
	return context.WithValue(ctx, requestStatsKey{}, &requestStats{})
}

func QueryStatsFrom(ctx context.Context) QueryStats {
	stats, _ := ctx.Value(requestStatsKey{}).(*requestStats)
	if stats == nil {
		return QueryStats{}
	}
	return QueryStats{
		Count:    stats.queries.Load(),
		Duration: time.Duration(stats.queryNanos.Load()),
	}
}

// QueryTracer records pgx Query, QueryRow and Exec calls without logging SQL,
// arguments or user data.
type QueryTracer struct{}

func (QueryTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	stats, _ := ctx.Value(requestStatsKey{}).(*requestStats)
	if stats == nil {
		return ctx
	}
	stats.queries.Add(1)
	return context.WithValue(ctx, queryStartKey{}, time.Now())
}

func (QueryTracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryEndData) {
	stats, _ := ctx.Value(requestStatsKey{}).(*requestStats)
	startedAt, ok := ctx.Value(queryStartKey{}).(time.Time)
	if stats == nil || !ok {
		return
	}
	stats.queryNanos.Add(time.Since(startedAt).Nanoseconds())
}
