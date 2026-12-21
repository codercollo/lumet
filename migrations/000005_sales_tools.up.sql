BEGIN;

CREATE TYPE subscription_status AS ENUM (
  'trialing',
  'active',
  'past_due',
  'suspended',
  'cancelled'
);

CREATE TYPE payment_status AS ENUM (
  'pending',
  'succeeded',
  'failed'
);

CREATE TABLE IF NOT EXISTS packages (
  id           BIGSERIAL PRIMARY KEY,
  operator_id  BIGINT NOT NULL REFERENCES operators(id) ON DELETE CASCADE,
  name         TEXT NOT NULL,
  created_by   BIGINT REFERENCES users(id),
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (operator_id, name)
);

CREATE TABLE IF NOT EXISTS package_items (
  package_id   BIGINT NOT NULL REFERENCES packages(id) ON DELETE CASCADE,
  structure_id BIGINT NOT NULL REFERENCES structures(id) ON DELETE CASCADE,
  PRIMARY KEY (package_id, structure_id)
);

CREATE TABLE IF NOT EXISTS plans (
  tier            plan_tier PRIMARY KEY,
  price_kes       INTEGER NOT NULL CHECK (price_kes >= 0),
  structure_limit INTEGER NOT NULL CHECK (structure_limit > 0)
);

INSERT INTO plans (tier, price_kes, structure_limit) VALUES
  ('starter', 3500, 25),
  ('growth',  7500, 100),
  ('network', 15000, 300)
ON CONFLICT (tier) DO NOTHING;

CREATE TABLE IF NOT EXISTS subscriptions (
  operator_id          BIGINT PRIMARY KEY REFERENCES operators(id) ON DELETE CASCADE,
  plan                 plan_tier NOT NULL REFERENCES plans(tier),
  status               subscription_status NOT NULL DEFAULT 'trialing',
  current_period_start DATE NOT NULL,
  current_period_end   DATE NOT NULL,
  updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS payments (
  id                  BIGSERIAL PRIMARY KEY,
  operator_id         BIGINT NOT NULL REFERENCES operators(id) ON DELETE CASCADE,
  plan                plan_tier NOT NULL REFERENCES plans(tier),
  amount_kes          INTEGER NOT NULL CHECK (amount_kes >= 0),
  phone               TEXT NOT NULL,
  status              payment_status NOT NULL DEFAULT 'pending',
  provider            TEXT NOT NULL,
  reference           TEXT NOT NULL UNIQUE,
  provider_reference  TEXT,
  checkout_request_id TEXT,
  mpesa_receipt       TEXT UNIQUE,
  period_start        DATE NOT NULL,
  period_end          DATE NOT NULL,
  failure_reason      TEXT,
  provider_payload    JSONB,
  created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  paid_at             TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_payments_one_pending_per_operator
  ON payments (operator_id)
  WHERE status = 'pending';

CREATE INDEX IF NOT EXISTS idx_payments_operator_created
  ON payments (operator_id, created_at DESC);

CREATE TABLE IF NOT EXISTS audit_log (
  id          BIGSERIAL PRIMARY KEY,
  operator_id BIGINT REFERENCES operators(id) ON DELETE SET NULL,
  user_id     BIGINT REFERENCES users(id) ON DELETE SET NULL,
  action      TEXT NOT NULL,
  entity      TEXT NOT NULL,
  entity_id   BIGINT,
  meta        JSONB,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_audit_log_operator_created
  ON audit_log (operator_id, created_at DESC);

COMMIT;
