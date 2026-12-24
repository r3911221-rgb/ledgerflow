package main

import (
	"context"
	"log"
	"os"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ledgerflow/notification/migrations"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://u0_a222@localhost:5432/ledgerflow?sslmode=disable"
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS notification_schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`)
	if err != nil {
		log.Fatal(err)
	}

	entries, err := migrations.FS.ReadDir(".")
	if err != nil {
		log.Fatal(err)
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)

	for _, f := range files {
		var exists bool
		if err := pool.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM notification_schema_migrations WHERE version=$1)`, f,
		).Scan(&exists); err != nil {
			log.Fatal(err)
		}
		if exists {
			continue
		}
		b, err := migrations.FS.ReadFile(f)
		if err != nil {
			log.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(b)); err != nil {
			log.Fatalf("apply %s: %v", f, err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO notification_schema_migrations (version) VALUES ($1)`, f); err != nil {
			log.Fatal(err)
		}
		log.Println("applied notification migration:", f)
	}
	log.Println("notification migrations up to date")
}
