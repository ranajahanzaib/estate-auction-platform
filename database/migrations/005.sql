ALTER TABLE estates ADD COLUMN IF NOT EXISTS paused boolean NOT NULL DEFAULT false;
ALTER TABLE lots ADD COLUMN IF NOT EXISTS remaining_ms bigint;
ALTER TABLE estates ADD COLUMN IF NOT EXISTS duration_seconds integer NOT NULL DEFAULT 75 CHECK(duration_seconds BETWEEN 60 AND 90);
ALTER TABLE estates ADD COLUMN IF NOT EXISTS soft_window integer NOT NULL DEFAULT 10 CHECK(soft_window BETWEEN 1 AND 60);
ALTER TABLE estates ADD COLUMN IF NOT EXISTS extension_seconds integer NOT NULL DEFAULT 15 CHECK(extension_seconds BETWEEN 1 AND 120);
