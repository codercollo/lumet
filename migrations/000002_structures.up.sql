CREATE TYPE structure_format AS ENUM ('static', 'backlit', 'led');
CREATE TYPE structure_state AS ENUM ('active', 'under_renewal', 'offline');

CREATE TABLE corridors (
    id bigserial PRIMARY KEY,
    name text NOT NULL,
    city text NOT NULL,
    slug text NOT NULL UNIQUE
);

CREATE TABLE structures (
    id bigserial PRIMARY KEY,
    operator_id bigint NOT NULL REFERENCES operators(id) ON DELETE CASCADE,
    code text NOT NULL,
    name text NOT NULL,
    corridor_id bigint NOT NULL REFERENCES corridors(id),
    lat numeric(9,6) NOT NULL,
    lng numeric(9,6) NOT NULL,
    facing_deg smallint NOT NULL CHECK (facing_deg >= 0 AND facing_deg <= 359),
    format structure_format NOT NULL,
    width_m numeric(5,2) NOT NULL CHECK (width_m > 0),
    height_m numeric(5,2) NOT NULL CHECK (height_m > 0),
    illuminated boolean NOT NULL DEFAULT false,
    list_rate_kes int NOT NULL CHECK (list_rate_kes >= 0),
    state structure_state NOT NULL DEFAULT 'active',
    notes text,
    version int NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    geom geography(Point, 4326) GENERATED ALWAYS AS (ST_SetSRID(ST_MakePoint(lng::double precision, lat::double precision), 4326)::geography) STORED,
    search tsvector GENERATED ALWAYS AS (to_tsvector('english', coalesce(name,'') || ' ' || coalesce(code,'') || ' ' || coalesce(notes,''))) STORED,
    UNIQUE (operator_id, code)
);

CREATE INDEX structures_operator_corridor_idx ON structures (operator_id, corridor_id);
CREATE INDEX structures_geom_idx ON structures USING GIST (geom);
CREATE INDEX structures_search_idx ON structures USING GIN (search);

CREATE TABLE structure_photos (
    id bigserial PRIMARY KEY,
    structure_id bigint NOT NULL REFERENCES structures(id) ON DELETE CASCADE,
    path text NOT NULL,
    sort_order smallint NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now()
);
