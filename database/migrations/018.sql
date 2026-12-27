ALTER TABLE estates ADD COLUMN IF NOT EXISTS cover_image text NOT NULL DEFAULT '';
ALTER TABLE estates ADD COLUMN IF NOT EXISTS contact_email text NOT NULL DEFAULT '';
ALTER TABLE estates ADD COLUMN IF NOT EXISTS pickup_instructions text NOT NULL DEFAULT '';
ALTER TABLE estates ADD COLUMN IF NOT EXISTS preview_at timestamptz;
