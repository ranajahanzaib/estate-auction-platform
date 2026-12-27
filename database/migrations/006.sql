ALTER TABLE users ADD COLUMN IF NOT EXISTS instance_admin boolean NOT NULL DEFAULT false;
