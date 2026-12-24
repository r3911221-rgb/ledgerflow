#!/data/data/com.termux/files/usr/bin/bash
set -e

export DATABASE_URL="postgres://u0_a222@localhost:5432/ledgerflow?sslmode=disable"
export LEDGER_URL="http://localhost:8080"
export BILLING_URL="http://localhost:8081"
export FRAUD_URL="http://localhost:8089"

export REVENUE_ACCOUNT_ID=$(psql -t -A -d ledgerflow -c "SELECT account_id FROM account_balances WHERE name='Subscription Revenue' LIMIT 1;" || true)
export CASH_ACCOUNT_ID=$(psql -t -A -d ledgerflow -c "SELECT account_id FROM account_balances WHERE name='Cash' LIMIT 1;" || true)

pkill -9 -f ledger-api || true
pkill -9 -f billing-api || true
pkill -9 -f payments-api || true
pkill -9 -f webhook-api || true
pkill -9 -f reconciliation-api || true
pkill -9 -f dunning-api || true
pkill -9 -f auth-api || true
pkill -9 -f metering-api || true
pkill -9 -f notification-api || true
pkill -9 -f tax-api || true
pkill -9 -f fraud_api.py || true
sleep 0.5

nohup ~/ledgerflow/services/ledger/ledger-api > ~/ledger.log 2>&1 &
nohup ~/ledgerflow/services/billing/billing-api > ~/billing.log 2>&1 &
nohup ~/ledgerflow/services/payments/payments-api > ~/payments.log 2>&1 &
nohup ~/ledgerflow/services/webhook/webhook-api > ~/webhook.log 2>&1 &
nohup ~/ledgerflow/services/reconciliation/reconciliation-api > ~/reconciliation.log 2>&1 &
nohup ~/ledgerflow/services/dunning/dunning-api > ~/dunning.log 2>&1 &
nohup ~/ledgerflow/services/auth/auth-api > ~/auth.log 2>&1 &
nohup ~/ledgerflow/services/metering/metering-api > ~/metering.log 2>&1 &
nohup ~/ledgerflow/services/notification/notification-api > ~/notification.log 2>&1 &
nohup ~/ledgerflow/services/tax/tax-api > ~/tax.log 2>&1 &
nohup python3 ~/ledgerflow/services/fraud/fraud_api.py > ~/fraud.log 2>&1 &

sleep 1
echo "--- fraud.log ---"; cat ~/fraud.log
