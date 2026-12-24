.PHONY: start stop test ledger billing payments webhook reconciliation

start:
	./scripts/start-all.sh

stop:
	pkill -9 -f ledger-api || true
	pkill -9 -f billing-api || true
	pkill -9 -f payments-api || true
	pkill -9 -f webhook-api || true
	pkill -9 -f reconciliation-api || true

test:
	cd services/ledger && go test ./...
	cd services/billing && go test ./...
	cd services/payments && go test ./...
	cd services/reconciliation && go test ./...

ledger:
	cd services/ledger && go build -o ledger-api ./cmd/api && go build -o ledger-migrate ./cmd/migrate

billing:
	cd services/billing && go build -o billing-api ./cmd/api && go build -o billing-migrate ./cmd/migrate

payments:
	cd services/payments && go build -o payments-api ./cmd/api && go build -o payments-migrate ./cmd/migrate

webhook:
	cd services/webhook && go build -o webhook-api ./cmd/api && go build -o webhook-migrate ./cmd/migrate

reconciliation:
	cd services/reconciliation && go build -o reconciliation-api ./cmd/api && go build -o reconciliation-migrate ./cmd/migrate
