BEGIN;

CREATE TABLE IF NOT EXISTS campaigns (
  id         BIGSERIAL PRIMARY KEY,
  buyer_id   BIGINT NOT NULL REFERENCES buyers(id) ON DELETE CASCADE,
  name       TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_campaigns_buyer ON campaigns(buyer_id);

CREATE TABLE IF NOT EXISTS campaign_quotes (
  campaign_id BIGINT NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
  proposal_id BIGINT NOT NULL REFERENCES proposals(id) ON DELETE CASCADE,
  PRIMARY KEY (campaign_id, proposal_id)
);

COMMIT;
