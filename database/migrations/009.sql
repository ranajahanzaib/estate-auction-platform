ALTER TABLE payments ADD COLUMN IF NOT EXISTS provider_payment_id text;
CREATE TABLE IF NOT EXISTS payment_authorizations(id uuid PRIMARY KEY DEFAULT gen_random_uuid(),invoice_id uuid REFERENCES invoices NOT NULL,provider_payment_id text UNIQUE NOT NULL,amount bigint NOT NULL,status text NOT NULL,created_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS refunds(id uuid PRIMARY KEY DEFAULT gen_random_uuid(),payment_id uuid REFERENCES payments NOT NULL,amount bigint NOT NULL CHECK(amount>0),reason text NOT NULL,provider_ref text UNIQUE,status text NOT NULL DEFAULT 'pending',created_at timestamptz NOT NULL DEFAULT now());
CREATE INDEX IF NOT EXISTS refunds_payment ON refunds(payment_id);
ALTER TABLE estates ADD COLUMN IF NOT EXISTS approval_required boolean NOT NULL DEFAULT false;
