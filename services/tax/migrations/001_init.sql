-- Tax rules per country with basis points (bps)
CREATE TABLE IF NOT EXISTS tax_rules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    country TEXT NOT NULL UNIQUE,
    tax_name TEXT NOT NULL,
    rate_bps INT NOT NULL CHECK (rate_bps >= 0)
);

INSERT INTO tax_rules (country, tax_name, rate_bps) VALUES
  ('US', 'US Sales Tax', 800),
  ('IN', 'India GST', 1800),
  ('EU', 'EU VAT', 2000),
  ('GB', 'UK VAT', 2000)
ON CONFLICT (country) DO NOTHING;
