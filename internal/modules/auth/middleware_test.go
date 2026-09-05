package auth

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"drawwwy-back/internal/observability"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

func TestNormalizeSyncSource(t *testing.T) {
	tests := map[string]string{
		"":             "legacy",
		"manual":       "manual",
		" IDLE ":       "idle",
		"Navigation":   "navigation",
		"pointer-move": "invalid",
	}
	for input, expected := range tests {
		if actual := normalizeSyncSource(input); actual != expected {
			t.Errorf("normalizeSyncSource(%q) = %q, expected %q", input, actual, expected)
		}
	}
}

func TestLoggingMiddlewareRecordsNormalizedRouteAndQueryCount(t *testing.T) {
	var output bytes.Buffer
	previousOutput := log.Writer()
	previousFlags := log.Flags()
	previousPrefix := log.Prefix()
	log.SetOutput(&output)
	log.SetFlags(0)
	log.SetPrefix("")
	t.Cleanup(func() {
		log.SetOutput(previousOutput)
		log.SetFlags(previousFlags)
		log.SetPrefix(previousPrefix)
	})

	router := chi.NewRouter()
	router.Use(LoggingMiddleware)
	router.Put("/api/v1/projects/ref/{publicID}", func(w http.ResponseWriter, r *http.Request) {
		tracer := observability.QueryTracer{}
		queryCtx := tracer.TraceQueryStart(r.Context(), nil, pgx.TraceQueryStartData{})
		tracer.TraceQueryEnd(queryCtx, nil, pgx.TraceQueryEndData{})
		w.WriteHeader(http.StatusNoContent)
	})

	request := httptest.NewRequest(http.MethodPut, "/api/v1/projects/ref/secret-reference", nil)
	request.Header.Set("X-Sync-Source", "manual")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	line := output.String()
	for _, expected := range []string{
		`route="/api/v1/projects/ref/{publicID}"`,
		"status=204",
		"db_queries=1",
		"sync_source=manual",
	} {
		if !strings.Contains(line, expected) {
			t.Errorf("expected log to contain %q, got %q", expected, line)
		}
	}
	if strings.Contains(line, "secret-reference") {
		t.Fatalf("log exposed the concrete public ID: %q", line)
	}
}
