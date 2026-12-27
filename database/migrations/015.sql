CREATE TABLE IF NOT EXISTS collection_records(
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),lot_id uuid NOT NULL UNIQUE REFERENCES lots,
 booking_id uuid NOT NULL REFERENCES pickup_bookings,attendant_id uuid NOT NULL REFERENCES users,
 collected_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS disposition_records(
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),lot_id uuid NOT NULL REFERENCES lots,
 method text NOT NULL,notes text NOT NULL DEFAULT '',recorded_by uuid NOT NULL REFERENCES users,
 created_at timestamptz NOT NULL DEFAULT now()
);
