// Package database opens the Ent client on PostgreSQL and runs migrations.
package database

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/lib/pq" // PostgreSQL driver

	"event-booking/ent"
	"event-booking/ent/migrate"
)

// Open connects to PostgreSQL, verifies the connection and returns an Ent
// client that uses it.
func Open(ctx context.Context, dsn string) (*ent.Client, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	drv := entsql.OpenDB(dialect.Postgres, db)
	return ent.NewClient(ent.Driver(drv)), nil
}

// Migrate creates or updates tables, indexes, foreign keys and CHECK
// constraints so they match the Ent schemas (auto-migration).
func Migrate(ctx context.Context, client *ent.Client) error {
	if err := client.Schema.Create(ctx,
		migrate.WithDropIndex(true),
		migrate.WithForeignKeys(true),
	); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}
	return nil
}

// WriteMigrationSQL prints the SQL the migration would run, without running it.
func WriteMigrationSQL(ctx context.Context, client *ent.Client, w io.Writer) error {
	return client.Schema.WriteTo(ctx, w,
		migrate.WithDropIndex(true),
		migrate.WithForeignKeys(true),
	)
}
