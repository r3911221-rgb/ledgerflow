package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	httpadapter "github.com/ledgerflow/metering/internal/adapter/http"
	"github.com/ledgerflow/metering/internal/adapter/postgres"
	"github.com/ledgerflow/metering/internal/usecase"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://u0_a222@localhost:5432/ledgerflow?sslmode=disable"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8087"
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

	repo := postgres.NewMeteringRepo(pool)
	uc := usecase.NewMeteringUsecase(repo)
	handler := httpadapter.NewHandler(uc, pool)

	log.Printf("Metering API running on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, handler.Routes()))
}
