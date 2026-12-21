BEGIN;

DROP TABLE IF EXISTS proposal_responses;
DROP TABLE IF EXISTS link_events;
DROP TABLE IF EXISTS reservations;
DROP TABLE IF EXISTS proposal_items;
DROP TABLE IF EXISTS proposals;

DROP TYPE IF EXISTS response_kind;
DROP TYPE IF EXISTS link_event_type;
DROP TYPE IF EXISTS reservation_status;
DROP TYPE IF EXISTS reservation_kind;
DROP TYPE IF EXISTS proposal_status;

COMMIT;
