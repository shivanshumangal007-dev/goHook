-- 002_foundation.sql
-- (check the constraint name with \d deliveries first)
ALTER TABLE deliveries DROP CONSTRAINT deliveries_attempts_check;

ALTER TABLE deliveries
    ADD COLUMN last_error text,
  ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now(),
  ADD COLUMN completed_at timestamptz,
  ADD CONSTRAINT deliveries_status_check
    CHECK (status IN ('PENDING','IN_FLIGHT','RETRYING','SUCCEEDED','DEAD','CANCELLED')),
  ADD CONSTRAINT deliveries_event_endpoint_uniq UNIQUE (event_id, endpoint_id);

CREATE INDEX deliveries_due_idx ON deliveries (next_attempt_at)
    WHERE status IN ('PENDING','RETRYING');

ALTER TABLE endpoints
    ADD COLUMN description text NOT NULL DEFAULT '',
  ADD COLUMN event_types text[] NOT NULL DEFAULT '{*}',
  ADD COLUMN rate_limit_rps int NOT NULL DEFAULT 10;

CREATE TABLE delivery_attempts (
                                   id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
                                   delivery_id uuid NOT NULL REFERENCES deliveries(id) ON DELETE CASCADE,
                                   attempt_no int NOT NULL,
                                   started_at timestamptz NOT NULL,
                                   duration_ms int NOT NULL,
                                   status_code int,
                                   error text,
                                   response_snippet text,
                                   UNIQUE (delivery_id, attempt_no)
);

CREATE TABLE idempotency_keys (
                                  key text PRIMARY KEY,
                                  body_hash bytea NOT NULL,
                                  event_id uuid NOT NULL REFERENCES events(id) ON DELETE CASCADE,
                                  expires_at timestamptz NOT NULL
);