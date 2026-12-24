-- Reconciliation records table for matching PSP/bank statements against internal payments
CREATE TABLE IF NOT EXISTS recon_records (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    external_id TEXT NOT NULL UNIQUE,
    invoice_id TEXT NOT NULL,
    amount BIGINT NOT NULL,
    currency TEXT NOT NULL,
    provider TEXT NOT NULL,
    status TEXT NOT NULL,
    reason TEXT,
    matched_payment_id TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
