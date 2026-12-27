ALTER TABLE disposition_records ADD COLUMN IF NOT EXISTS recipient text NOT NULL DEFAULT '';
ALTER TABLE disposition_records ADD COLUMN IF NOT EXISTS offer_amount bigint CHECK(offer_amount>=0);
ALTER TABLE disposition_records ADD COLUMN IF NOT EXISTS completed_at timestamptz;
