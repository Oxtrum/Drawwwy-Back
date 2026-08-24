package main

import (
	"context"
	"flag"
	"log"
	"time"

	"drawwwy-back/internal/config"
	"drawwwy-back/internal/db"
	"drawwwy-back/internal/modules/projects"
)

func main() {
	batchSize := flag.Int("batch-size", 250, "number of projects fetched per batch")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	cfg := config.Load()

	if err := db.RunMigrations(ctx, cfg.MigrationsDatabaseURL()); err != nil {
		log.Fatalf("run migrations before backfill: %v", err)
	}

	pool, err := db.Connect(ctx, cfg.DatabaseURL(), int32(cfg.DBPoolMaxConns), int32(cfg.DBPoolMinConns))
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer pool.Close()

	updated, err := projects.BackfillPublicIDs(ctx, pool, *batchSize)
	if err != nil {
		log.Fatalf("backfill public IDs: %v", err)
	}
	log.Printf("public ID backfill complete: %d projects updated", updated)
}
