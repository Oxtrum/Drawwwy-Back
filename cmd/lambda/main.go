// Command lambda is the AWS Lambda entrypoint. It reuses the exact same
// router/service/repository wiring as cmd/api, only swapping the network
// transport: instead of net/http.ListenAndServe, requests arrive as API
// Gateway v2 / Lambda Function URL events and are adapted to http.Handler
// via aws-lambda-go-api-proxy.
//
// DB connection and migrations run once per cold start (package-level
// init), not per request, so warm invocations pay no extra latency.
package main

import (
	"context"
	"log"
	"time"

	"drawwwy-back/internal/api"
	"drawwwy-back/internal/config"
	"drawwwy-back/internal/db"
	"drawwwy-back/internal/modules/auth"
	"drawwwy-back/internal/modules/projects"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
)

var adapter *httpadapter.HandlerAdapterV2

func init() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("[Drawwwy] Cold start...")

	cfg := config.Load()
	ctx := context.Background()

	if err := db.RunMigrations(ctx, cfg.MigrationsDatabaseURL()); err != nil {
		log.Printf("[Drawwwy] Migration warning: %v", err)
	}

	pool, err := db.Connect(ctx, cfg.DatabaseURL(), int32(cfg.DBPoolMaxConns), int32(cfg.DBPoolMinConns))
	if err != nil {
		log.Fatalf("[Drawwwy] Database connection failed: %v", err)
	}

	authRepo := auth.NewRepository(pool)
	authService := auth.NewService(cfg, authRepo)
	authHandler := auth.NewHandler(authService)

	projectsRepo := projects.NewRepository(pool)
	projectsService := projects.NewService(projectsRepo, cfg.CollaborationTicketSecret, time.Duration(cfg.CollaborationTicketTTLSeconds)*time.Second)
	projectsHandler := projects.NewHandler(projectsService)

	router := api.NewRouter(cfg, authHandler, authService, projectsHandler)
	adapter = httpadapter.NewV2(router)
}

func handler(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	return adapter.ProxyWithContext(ctx, req)
}

func main() {
	lambda.Start(handler)
}
