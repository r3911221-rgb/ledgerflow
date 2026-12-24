package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	httpadapter "github.com/ledgerflow/dunning/internal/adapter/http"
	"github.com/ledgerflow/dunning/internal/adapter/postgres"
	"github.com/ledgerflow/dunning/internal/usecase"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://u0_a222@localhost:5432/ledgerflow?sslmode=disable"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8085"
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

	repo := postgres.NewDunningRepo(pool)
	uc := usecase.NewDunningUsecase(repo)
	handler := httpadapter.NewHandler(uc, pool)

	log.Printf("Dunning API running on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, handler.Routes()))
}
