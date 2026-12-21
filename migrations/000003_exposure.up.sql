BEGIN;

CREATE TYPE calibration_method AS ENUM (
  'manual_count',
  'corridor_proxy',
  'traffic_sensor',
  'osm_fallback'
);

CREATE TABLE IF NOT EXISTS traffic_counts (
  id              BIGSERIAL PRIMARY KEY,
  structure_id    BIGINT REFERENCES structures(id) ON DELETE SET NULL,
  corridor_id     BIGINT REFERENCES corridors(id) ON DELETE SET NULL,
  source          TEXT NOT NULL,
  method          calibration_method NOT NULL DEFAULT 'manual_count',
  daily_volume    INTEGER NOT NULL CHECK (daily_volume >= 0),
  observed_at     TIMESTAMPTZ NOT NULL,
  verified        BOOLEAN NOT NULL DEFAULT FALSE,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_traffic_counts_structure ON traffic_counts(structure_id);
CREATE INDEX IF NOT EXISTS idx_traffic_counts_corridor ON traffic_counts(corridor_id);

CREATE TABLE IF NOT EXISTS exposure_estimates (
  id                  BIGSERIAL PRIMARY KEY,
  structure_id        BIGINT NOT NULL REFERENCES structures(id) ON DELETE CASCADE,
  method              calibration_method NOT NULL,
  daily_impressions   INTEGER NOT NULL CHECK (daily_impressions >= 0),
  weekly_impressions  INTEGER NOT NULL CHECK (weekly_impressions >= 0),
  monthly_impressions INTEGER NOT NULL CHECK (monthly_impressions >= 0),
  confidence_score    NUMERIC(4,3) NOT NULL CHECK (confidence_score >= 0 AND confidence_score <= 1),
  computed_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_exposure_estimates_structure_computed
  ON exposure_estimates(structure_id, computed_at DESC);

COMMIT;
