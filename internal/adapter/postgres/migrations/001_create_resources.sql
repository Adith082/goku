-- internal/adapter/postgres/migrations/001_create_resources.sql
-- +migrate Up
CREATE TABLE IF NOT EXISTS resources (
    id         BIGSERIAL PRIMARY KEY,
    name       VARCHAR(255) NOT NULL UNIQUE,
    kind       VARCHAR(100) NOT NULL,
    data       JSONB        NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_resources_kind ON resources(kind);
CREATE INDEX idx_resources_name ON resources(name);

-- +migrate Down
DROP TABLE IF EXISTS resources;