package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	httpadapter "github.com/ledgerflow/webhook/internal/adapter/http"
	"github.com/ledgerflow/webhook/internal/adapter/postgres"
	"github.com/ledgerflow/webhook/internal/usecase"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://u0_a222@localhost:5432/ledgerflow?sslmode=disable"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8083"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatal("db connect: ", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatal("db ping: ", err)
	}

	repo := postgres.NewWebhookRepo(pool)
	uc := usecase.NewWebhookUsecase(repo)
	handler := httpadapter.NewHandler(uc, pool)

	log.Printf("Webhook API running on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, handler.Routes()))
}
