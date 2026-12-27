ALTER TABLE outbox_events ADD COLUMN IF NOT EXISTS published_at timestamptz;
CREATE INDEX IF NOT EXISTS outbox_pending ON outbox_events(seq) WHERE published_at IS NULL;
