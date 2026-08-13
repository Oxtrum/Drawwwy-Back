package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"drawwwy-back/internal/api"
	"drawwwy-back/internal/config"
	"drawwwy-back/internal/db"
	"drawwwy-back/internal/modules/auth"
	"drawwwy-back/internal/modules/projects"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("[Drawwwy] Starting...")

	cfg := config.Load()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := db.Connect(ctx, cfg.DatabaseURL(), int32(cfg.DBPoolMaxConns), int32(cfg.DBPoolMinConns))
	if err != nil {
		log.Fatalf("[Drawwwy] Database connection failed: %v", err)
	}
	defer pool.Close()

	if err := db.RunMigrations(ctx, cfg.MigrationsDatabaseURL()); err != nil {
		log.Printf("[Drawwwy] Migration warning: %v", err)
	}

	// --- Auth module ---
	authRepo := auth.NewRepository(pool)
	authService := auth.NewService(cfg, authRepo)
	authHandler := auth.NewHandler(authService)

	// --- Projects module ---
	projectsRepo := projects.NewRepository(pool)
	projectsService := projects.NewService(projectsRepo, cfg.CollaborationTicketSecret, time.Duration(cfg.CollaborationTicketTTLSeconds)*time.Second)
	projectsHandler := projects.NewHandler(projectsService)

	router := api.NewRouter(cfg, authHandler, authService, projectsHandler)

	srv := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("[Drawwwy] HTTP server listening on :%s", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[Drawwwy] Server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[Drawwwy] Shutting down...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("[Drawwwy] Server forced shutdown: %v", err)
	}

	log.Println("[Drawwwy] Stopped")
}
