#!/data/data/com.termux/files/usr/bin/bash
# Usage: ./start-one.sh ledger|billing|payments|webhook|reconciliation|dunning|auth|metering|notification
set -e
SVC="$1"
export DATABASE_URL="postgres://u0_a222@localhost:5432/ledgerflow?sslmode=disable"
export LEDGER_URL="http://localhost:8080"
export BILLING_URL="http://localhost:8081"
export REVENUE_ACCOUNT_ID=$(psql -t -A -d ledgerflow -c "SELECT account_id FROM account_balances WHERE name='Subscription Revenue' LIMIT 1;" || true)
export CASH_ACCOUNT_ID=$(psql -t -A -d ledgerflow -c "SELECT account_id FROM account_balances WHERE name='Cash' LIMIT 1;" || true)

pkill -9 -f "${SVC}-api" || true
sleep 0.3
nohup ~/ledgerflow/services/${SVC}/${SVC}-api > ~/${SVC}.log 2>&1 &
sleep 1
cat ~/${SVC}.log
