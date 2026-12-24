package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	httpadapter "github.com/ledgerflow/billing/internal/adapter/http"
	ledgeradapter "github.com/ledgerflow/billing/internal/adapter/ledger"
	"github.com/ledgerflow/billing/internal/adapter/events"
	"github.com/ledgerflow/billing/internal/adapter/postgres"
	"github.com/ledgerflow/billing/internal/usecase"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://u0_a222@localhost:5432/ledgerflow?sslmode=disable"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}
	ledgerURL := os.Getenv("LEDGER_URL")
	if ledgerURL == "" {
		ledgerURL = "http://localhost:8080"
	}
	revenueAccountID := os.Getenv("REVENUE_ACCOUNT_ID")
	cashAccountID := os.Getenv("CASH_ACCOUNT_ID")
	webhookURL := os.Getenv("WEBHOOK_URL")
	if webhookURL == "" { webhookURL = "http://localhost:8083" }
	notifURL := os.Getenv("NOTIFICATION_URL")
	if notifURL == "" { notifURL = "http://localhost:8088" }

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatal("db connect: ", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatal("db ping: ", err)
	}

	repo := postgres.NewBillingRepo(pool)
	ledgerClient := ledgeradapter.NewClient(ledgerURL)
	eventsClient := events.NewClient(webhookURL, notifURL)
	uc := usecase.NewBillingUsecase(repo, ledgerClient, revenueAccountID, cashAccountID, eventsClient)
	handler := httpadapter.NewHandler(uc, pool)

	log.Printf("Billing API running on :%s (ledger=%s)", port, ledgerURL)
	log.Fatal(http.ListenAndServe(":"+port, handler.Routes()))
}
