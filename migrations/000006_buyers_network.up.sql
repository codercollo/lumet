BEGIN;

CREATE TYPE brief_source AS ENUM (
  'network',
  'public_page'
);

CREATE TYPE brief_status AS ENUM (
  'open',
  'closed',
  'expired'
);

CREATE TYPE brief_target_status AS ENUM (
  'sent',
  'responded',
  'declined'
);

CREATE TABLE IF NOT EXISTS buyers (
  id         BIGSERIAL PRIMARY KEY,
  name       TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE operators
  ADD COLUMN IF NOT EXISTS public_page_enabled BOOLEAN NOT NULL DEFAULT FALSE,
  ADD COLUMN IF NOT EXISTS network_opt_in BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE users
  ADD COLUMN IF NOT EXISTS buyer_id BIGINT REFERENCES buyers(id);

CREATE INDEX IF NOT EXISTS idx_users_buyer_id ON users(buyer_id);

ALTER TABLE structures
  ADD COLUMN IF NOT EXISTS discoverable BOOLEAN NOT NULL DEFAULT FALSE;

CREATE INDEX IF NOT EXISTS idx_structures_operator_discoverable
  ON structures(operator_id, discoverable);

CREATE TABLE IF NOT EXISTS briefs (
  id            BIGSERIAL PRIMARY KEY,
  source        brief_source NOT NULL,
  buyer_id      BIGINT REFERENCES buyers(id),
  contact_name  TEXT NOT NULL,
  contact_email CITEXT NOT NULL,
  org_name      TEXT,
  title         TEXT NOT NULL,
  flight_start  DATE NOT NULL,
  flight_end    DATE NOT NULL,
  budget_kes    INTEGER,
  notes         TEXT,
  status        brief_status NOT NULL DEFAULT 'open',
  expires_at    TIMESTAMPTZ NOT NULL DEFAULT (NOW() + INTERVAL '14 days'),
  created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CHECK (flight_end >= flight_start)
);

CREATE INDEX IF NOT EXISTS idx_briefs_buyer_status ON briefs(buyer_id, status);

CREATE TABLE IF NOT EXISTS brief_corridors (
  brief_id    BIGINT NOT NULL REFERENCES briefs(id) ON DELETE CASCADE,
  corridor_id BIGINT NOT NULL REFERENCES corridors(id),
  PRIMARY KEY (brief_id, corridor_id)
);

CREATE TABLE IF NOT EXISTS brief_targets (
  id           BIGSERIAL PRIMARY KEY,
  brief_id     BIGINT NOT NULL REFERENCES briefs(id) ON DELETE CASCADE,
  operator_id  BIGINT NOT NULL REFERENCES operators(id),
  status       brief_target_status NOT NULL DEFAULT 'sent',
  proposal_id  BIGINT REFERENCES proposals(id),
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  responded_at TIMESTAMPTZ,
  UNIQUE (brief_id, operator_id)
);

CREATE INDEX IF NOT EXISTS idx_brief_targets_operator_status
  ON brief_targets(operator_id, status);

ALTER TABLE proposals
  ADD COLUMN IF NOT EXISTS buyer_id BIGINT REFERENCES buyers(id),
  ADD COLUMN IF NOT EXISTS source_brief_id BIGINT REFERENCES briefs(id);

CREATE INDEX IF NOT EXISTS idx_proposals_buyer_id ON proposals(buyer_id);

COMMIT;
