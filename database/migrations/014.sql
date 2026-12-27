ALTER TABLE estates ADD COLUMN IF NOT EXISTS auction_mode text NOT NULL DEFAULT 'sequential' CHECK(auction_mode IN ('sequential','concurrent','staggered','preview','manual'));
ALTER TABLE estates ADD COLUMN IF NOT EXISTS concurrent_lots integer NOT NULL DEFAULT 1 CHECK(concurrent_lots BETWEEN 1 AND 100);
ALTER TABLE estates ADD COLUMN IF NOT EXISTS stagger_seconds integer NOT NULL DEFAULT 10 CHECK(stagger_seconds BETWEEN 1 AND 90);
