package observability

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestQueryTracerCountsRequestQueries(t *testing.T) {
	ctx := WithQueryStats(context.Background())
	tracer := QueryTracer{}

	queryCtx := tracer.TraceQueryStart(ctx, nil, pgx.TraceQueryStartData{})
	time.Sleep(time.Millisecond)
	tracer.TraceQueryEnd(queryCtx, nil, pgx.TraceQueryEndData{})

	stats := QueryStatsFrom(ctx)
	if stats.Count != 1 {
		t.Fatalf("expected one query, got %d", stats.Count)
	}
	if stats.Duration <= 0 {
		t.Fatal("expected query duration to be recorded")
	}
}

func TestQueryTracerIgnoresContextsWithoutRequestStats(t *testing.T) {
	ctx := context.Background()
	tracer := QueryTracer{}

	queryCtx := tracer.TraceQueryStart(ctx, nil, pgx.TraceQueryStartData{})
	tracer.TraceQueryEnd(queryCtx, nil, pgx.TraceQueryEndData{})

	if stats := QueryStatsFrom(ctx); stats.Count != 0 || stats.Duration != 0 {
		t.Fatalf("expected empty stats, got %+v", stats)
	}
}
