CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS citext;
CREATE EXTENSION IF NOT EXISTS btree_gist;

CREATE TYPE plan_tier AS ENUM ('starter', 'growth', 'network');
CREATE TYPE token_scope AS ENUM ('activation', 'authentication', 'password_reset');

CREATE TABLE operators (
    id bigserial PRIMARY KEY,
    name text NOT NULL,
    slug text NOT NULL UNIQUE,
    logo_path text,
    brand_color text,
    plan plan_tier NOT NULL DEFAULT 'starter',
    structure_limit int NOT NULL DEFAULT 25,
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE users (
    id bigserial PRIMARY KEY,
    operator_id bigint REFERENCES operators(id) ON DELETE CASCADE,
    name text NOT NULL,
    email citext NOT NULL UNIQUE,
    password_hash bytea NOT NULL,
    activated boolean NOT NULL DEFAULT false,
    version int NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE tokens (
    hash bytea PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expiry timestamptz NOT NULL,
    scope token_scope NOT NULL
);

CREATE TABLE permissions (
    id bigserial PRIMARY KEY,
    code text NOT NULL UNIQUE
);

CREATE TABLE users_permissions (
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    permission_id bigint NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, permission_id)
);

INSERT INTO permissions (code) VALUES
    ('structures:read'),
    ('structures:write'),
    ('proposals:read'),
    ('proposals:write'),
    ('users:write'),
    ('operator:write'),
    ('buyer:read'),
    ('buyer:write'),
    ('admin:all')
ON CONFLICT (code) DO NOTHING;
