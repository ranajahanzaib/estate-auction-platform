CREATE TABLE IF NOT EXISTS bidder_term_acceptances(
 estate_id uuid NOT NULL REFERENCES estates,
 user_id uuid NOT NULL REFERENCES users,
 terms text NOT NULL,
 accepted_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(estate_id,user_id)
);
