ALTER TABLE pickup_windows ADD COLUMN IF NOT EXISTS heavy_capacity integer NOT NULL DEFAULT 0 CHECK(heavy_capacity>=0 AND heavy_capacity<=capacity);
ALTER TABLE pickup_windows ADD COLUMN IF NOT EXISTS loading_assistance boolean NOT NULL DEFAULT false;
ALTER TABLE pickup_windows ADD COLUMN IF NOT EXISTS instructions text NOT NULL DEFAULT '';
ALTER TABLE pickup_windows ADD COLUMN IF NOT EXISTS vehicle_restrictions text NOT NULL DEFAULT '';
ALTER TABLE pickup_windows ADD COLUMN IF NOT EXISTS reschedule_minutes integer NOT NULL DEFAULT 60 CHECK(reschedule_minutes>=0);
ALTER TABLE pickup_bookings ADD COLUMN IF NOT EXISTS heavy boolean NOT NULL DEFAULT false;
CREATE TABLE IF NOT EXISTS pickup_authorizations(
 booking_id uuid PRIMARY KEY REFERENCES pickup_bookings,
 collector_name text NOT NULL, authorized_at timestamptz NOT NULL DEFAULT now()
);
