package main

import (
	"context"
	"log"
	"os"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ledgerflow/billing/migrations"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://u0_a222@localhost:5432/ledgerflow?sslmode=disable"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatal("db connect: ", err)
	}
	defer pool.Close()

	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS billing_schema_migrations (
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
			`SELECT EXISTS(SELECT 1 FROM billing_schema_migrations WHERE version=$1)`, f,
		).Scan(&exists); err != nil {
			log.Fatal(err)
		}
		if exists {
			continue
		}
		sqlBytes, err := migrations.FS.ReadFile(f)
		if err != nil {
			log.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(sqlBytes)); err != nil {
			log.Fatalf("apply %s: %v", f, err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO billing_schema_migrations (version) VALUES ($1)`, f); err != nil {
			log.Fatal(err)
		}
		log.Println("applied billing migration:", f)
	}
	log.Println("billing migrations up to date")
}
