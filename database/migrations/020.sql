CREATE TABLE IF NOT EXISTS estate_documents(
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),estate_id uuid NOT NULL REFERENCES estates,
 disposition_id uuid NOT NULL REFERENCES disposition_records,filename text NOT NULL,
 content bytea NOT NULL,uploaded_by uuid NOT NULL REFERENCES users,created_at timestamptz NOT NULL DEFAULT now()
);
