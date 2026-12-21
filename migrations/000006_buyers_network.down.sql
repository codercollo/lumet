BEGIN;

DROP INDEX IF EXISTS idx_proposals_buyer_id;
ALTER TABLE proposals
  DROP COLUMN IF EXISTS source_brief_id,
  DROP COLUMN IF EXISTS buyer_id;

DROP TABLE IF EXISTS brief_targets;
DROP TABLE IF EXISTS brief_corridors;
DROP TABLE IF EXISTS briefs;

DROP INDEX IF EXISTS idx_structures_operator_discoverable;
ALTER TABLE structures
  DROP COLUMN IF EXISTS discoverable;

DROP INDEX IF EXISTS idx_users_buyer_id;
ALTER TABLE users
  DROP COLUMN IF EXISTS buyer_id;

ALTER TABLE operators
  DROP COLUMN IF EXISTS network_opt_in,
  DROP COLUMN IF EXISTS public_page_enabled;

DROP TABLE IF EXISTS buyers;

DROP TYPE IF EXISTS brief_target_status;
DROP TYPE IF EXISTS brief_status;
DROP TYPE IF EXISTS brief_source;

COMMIT;
