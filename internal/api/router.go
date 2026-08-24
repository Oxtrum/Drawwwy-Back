package api

import (
	"net/http"

	"drawwwy-back/internal/api/httputil"
	"drawwwy-back/internal/config"
	"drawwwy-back/internal/modules/auth"
	"drawwwy-back/internal/modules/projects"
	"github.com/go-chi/chi/v5"
)

func NewRouter(
	cfg *config.Config,
	authHandler *auth.Handler,
	authService *auth.Service,
	projectsHandler *projects.Handler,
) *chi.Mux {
	r := chi.NewRouter()

	r.Use(auth.CORSMiddleware)
	r.Use(auth.LoggingMiddleware)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		httputil.RespondJSON(w, 200, map[string]string{"status": "ok"})
	})

	r.Route("/api/v1", func(r chi.Router) {
		// Auth — público
		r.Post("/auth/google", authHandler.GoogleLogin)

		// Auth — protegido
		r.With(auth.AuthMiddleware(cfg, authService)).Get("/auth/me", authHandler.Me)
		r.With(auth.AuthMiddleware(cfg, authService)).Post("/auth/refresh", authHandler.Refresh)

		// Projects — protegido
		r.With(auth.AuthMiddleware(cfg, authService)).Route("/projects", func(r chi.Router) {
			r.Get("/", projectsHandler.List)
			r.Post("/", projectsHandler.Create)
			r.Get("/ref/{publicID}", projectsHandler.GetByID)
			r.Post("/ref/{publicID}/duplicate", projectsHandler.Duplicate)
			r.Get("/ref/{publicID}/members", projectsHandler.Members)
			r.Get("/ref/{publicID}/versions", projectsHandler.Versions)
			r.Post("/ref/{publicID}/members", projectsHandler.AddMember)
			r.Patch("/ref/{publicID}/members/{userID}", projectsHandler.UpdateMember)
			r.Delete("/ref/{publicID}/members/{userID}", projectsHandler.RemoveMember)
			r.Put("/ref/{publicID}", projectsHandler.Update)
			r.Patch("/ref/{publicID}", projectsHandler.Rename)
			r.Delete("/ref/{publicID}", projectsHandler.Delete)
			r.Get("/{id}", projectsHandler.GetByID)
			r.Post("/{id}/duplicate", projectsHandler.Duplicate)
			r.Get("/{id}/members", projectsHandler.Members)
			r.Get("/{id}/versions", projectsHandler.Versions)
			r.Post("/{id}/members", projectsHandler.AddMember)
			r.Patch("/{id}/members/{userID}", projectsHandler.UpdateMember)
			r.Delete("/{id}/members/{userID}", projectsHandler.RemoveMember)
			r.Put("/{id}", projectsHandler.Update)
			r.Patch("/{id}", projectsHandler.Rename)
			r.Delete("/{id}", projectsHandler.Delete)
		})
	})

	return r
}
