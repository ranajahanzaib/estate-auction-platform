ALTER TABLE estates ADD COLUMN IF NOT EXISTS payment_deadline_hours integer NOT NULL DEFAULT 48 CHECK(payment_deadline_hours BETWEEN 1 AND 720);
ALTER TABLE invoices ADD COLUMN IF NOT EXISTS due_at timestamptz;
