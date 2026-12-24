package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ledgerflow/payments/internal/adapter/billing"
	fraudadapter "github.com/ledgerflow/payments/internal/adapter/fraud"
	httpadapter "github.com/ledgerflow/payments/internal/adapter/http"
	"github.com/ledgerflow/payments/internal/adapter/postgres"
	"github.com/ledgerflow/payments/internal/usecase"
)

type fraudWrapper struct{ c *fraudadapter.Client }

func (f fraudWrapper) ScoreRisk(ctx context.Context, accountID string, amount int64) (int, string, error) {
	res, err := f.c.ScoreRisk(ctx, accountID, amount)
	if err != nil {
		return 0, "", err
	}
	return res.Score, res.Decision, nil
}

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://u0_a222@localhost:5432/ledgerflow?sslmode=disable"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}
	billingURL := os.Getenv("BILLING_URL")
	if billingURL == "" {
		billingURL = "http://localhost:8081"
	}
	fraudURL := os.Getenv("FRAUD_URL")
	if fraudURL == "" {
		fraudURL = "http://localhost:8089"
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

	repo := postgres.NewPaymentRepo(pool)
	billingClient := billing.NewClient(billingURL)
	fraudClient := fraudWrapper{c: fraudadapter.NewClient(fraudURL)}
	uc := usecase.NewPaymentUsecase(repo, billingClient, fraudClient)
	handler := httpadapter.NewHandler(uc, pool)

	log.Printf("Payments API running on :%s (billing=%s fraud=%s)", port, billingURL, fraudURL)
	log.Fatal(http.ListenAndServe(":"+port, handler.Routes()))
}
