package auth

import (
	"log"
	"net/http"
	"strings"
	"time"

	"drawwwy-back/internal/api/httputil"
	"drawwwy-back/internal/config"
	"drawwwy-back/internal/observability"
	"github.com/go-chi/chi/v5"
)

func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Sync-Source")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		ctx := observability.WithQueryStats(r.Context())
		r = r.WithContext(ctx)
		next.ServeHTTP(rw, r)

		route := chi.RouteContext(r.Context()).RoutePattern()
		if route == "" {
			route = r.URL.Path
		}
		duration := time.Since(start)
		dbStats := observability.QueryStatsFrom(ctx)
		syncSource := "-"
		if r.Method == http.MethodPut && strings.Contains(route, "/projects/") {
			syncSource = normalizeSyncSource(r.Header.Get("X-Sync-Source"))
		}
		log.Printf(
			"[HTTP] method=%s route=%q status=%d duration_ms=%.2f db_queries=%d db_duration_ms=%.2f sync_source=%s",
			r.Method, route, rw.statusCode, float64(duration.Microseconds())/1000,
			dbStats.Count, float64(dbStats.Duration.Microseconds())/1000, syncSource,
		)
	})
}

func normalizeSyncSource(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "manual", "idle", "navigation":
		return strings.ToLower(strings.TrimSpace(value))
	case "":
		return "legacy"
	default:
		return "invalid"
	}
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func AuthMiddleware(cfg *config.Config, authService *Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				httputil.RespondUnauthorized(w, "Token requerido")
				return
			}

			token := strings.TrimPrefix(authHeader, "Bearer ")
			if token == authHeader {
				httputil.RespondUnauthorized(w, "Formato de token invalido")
				return
			}

			claims, err := authService.ValidateToken(token)
			if err != nil {
				httputil.RespondUnauthorized(w, "Token invalido")
				return
			}

			ctx := httputil.WithUser(r.Context(), claims.UserID, claims.Name, claims.Email)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
