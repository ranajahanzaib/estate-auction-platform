ALTER TABLE payments ADD COLUMN IF NOT EXISTS processing_fee bigint CHECK(processing_fee>=0);
ALTER TABLE estates ADD COLUMN IF NOT EXISTS commission_bps integer NOT NULL DEFAULT 0 CHECK(commission_bps BETWEEN 0 AND 10000);
