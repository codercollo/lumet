BEGIN;

CREATE TYPE proposal_status AS ENUM (
  'draft',
  'sent',
  'won',
  'lost',
  'cancelled'
);

CREATE TYPE reservation_kind AS ENUM (
  'hold',
  'booked'
);

CREATE TYPE reservation_status AS ENUM (
  'active',
  'released'
);

CREATE TYPE link_event_type AS ENUM (
  'opened',
  'board_viewed'
);

CREATE TYPE response_kind AS ENUM (
  'accept',
  'changes'
);

CREATE TABLE IF NOT EXISTS proposals (
  id              BIGSERIAL PRIMARY KEY,
  operator_id     BIGINT NOT NULL REFERENCES operators(id),
  created_by      BIGINT NOT NULL REFERENCES users(id),
  client_name     TEXT NOT NULL,
  client_email    CITEXT,
  title           TEXT NOT NULL,
  status          proposal_status NOT NULL DEFAULT 'draft',
  slug            TEXT UNIQUE,
  link_expires_at TIMESTAMPTZ,
  hold_hours      SMALLINT NOT NULL DEFAULT 48 CHECK (hold_hours IN (48, 72)),
  flight_start    DATE NOT NULL,
  flight_end      DATE NOT NULL,
  notes           TEXT,
  version         INTEGER NOT NULL DEFAULT 1,
  sent_at         TIMESTAMPTZ,
  closed_at       TIMESTAMPTZ,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CHECK (flight_end >= flight_start)
);

CREATE INDEX IF NOT EXISTS idx_proposals_operator_status ON proposals(operator_id, status);

CREATE TABLE IF NOT EXISTS proposal_items (
  id                BIGSERIAL PRIMARY KEY,
  proposal_id       BIGINT NOT NULL REFERENCES proposals(id) ON DELETE CASCADE,
  structure_id      BIGINT NOT NULL REFERENCES structures(id),
  price_kes         INTEGER NOT NULL CHECK (price_kes >= 0),
  method_version_id BIGINT,
  weekly_p10        INTEGER,
  weekly_p50        INTEGER,
  weekly_p90        INTEGER,
  UNIQUE (proposal_id, structure_id)
);

CREATE TABLE IF NOT EXISTS reservations (
  id           BIGSERIAL PRIMARY KEY,
  operator_id  BIGINT NOT NULL REFERENCES operators(id),
  structure_id BIGINT NOT NULL REFERENCES structures(id),
  proposal_id  BIGINT REFERENCES proposals(id) ON DELETE SET NULL,
  kind         reservation_kind NOT NULL,
  status       reservation_status NOT NULL DEFAULT 'active',
  starts_on    DATE NOT NULL,
  ends_on      DATE NOT NULL,
  expires_at   TIMESTAMPTZ,
  client_name  TEXT,
  price_kes    INTEGER,
  created_by   BIGINT REFERENCES users(id),
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CHECK (ends_on >= starts_on),
  EXCLUDE USING gist (
    structure_id WITH =,
    daterange(starts_on, ends_on, '[]') WITH &&
  ) WHERE (status = 'active')
);

CREATE INDEX IF NOT EXISTS idx_reservations_structure_starts ON reservations(structure_id, starts_on);

CREATE TABLE IF NOT EXISTS link_events (
  id           BIGSERIAL PRIMARY KEY,
  proposal_id  BIGINT NOT NULL REFERENCES proposals(id) ON DELETE CASCADE,
  structure_id BIGINT REFERENCES structures(id),
  event        link_event_type NOT NULL,
  viewer_key   TEXT NOT NULL,
  duration_ms  INTEGER,
  user_agent   TEXT,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_link_events_proposal_event ON link_events(proposal_id, event);

CREATE TABLE IF NOT EXISTS proposal_responses (
  id          BIGSERIAL PRIMARY KEY,
  proposal_id BIGINT NOT NULL REFERENCES proposals(id) ON DELETE CASCADE,
  kind        response_kind NOT NULL,
  name        TEXT NOT NULL,
  note        TEXT,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_proposal_responses_proposal ON proposal_responses(proposal_id);

COMMIT;
