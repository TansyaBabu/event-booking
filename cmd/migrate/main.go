// Command migrate applies the Ent schema to PostgreSQL.
//
//	go run ./cmd/migrate            # apply migrations
//	go run ./cmd/migrate -dry-run   # print the SQL only
package main

import (
	"context"
	"flag"
	"log"
	"os"

	"event-booking/internal/config"
	"event-booking/internal/database"
)

func main() {
	dryRun := flag.Bool("dry-run", false, "print the migration SQL instead of applying it")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	ctx := context.Background()
	client, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer client.Close()

	if *dryRun {
		if err := database.WriteMigrationSQL(ctx, client, os.Stdout); err != nil {
			log.Fatalf("migrate: %v", err)
		}
		return
	}
	if err := database.Migrate(ctx, client); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	log.Println("migrations applied")
}
