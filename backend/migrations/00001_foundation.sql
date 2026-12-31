-- +goose Up
CREATE EXTENSION IF NOT EXISTS pgcrypto;  -- gen_random_uuid()
CREATE EXTENSION IF NOT EXISTS citext;    -- case-insensitive emails
CREATE EXTENSION IF NOT EXISTS pg_trgm;   -- fuzzy search (Phase 3)

-- Shared trigger function: keeps updated_at current on every UPDATE.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION set_updated_at() RETURNS trigger AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- Administrator-configurable platform settings (e.g. commission rate in basis points).
-- Values are JSONB so each setting can carry a typed payload validated in Go.
CREATE TABLE platform_settings (
    key         TEXT PRIMARY KEY CHECK (key ~ '^[a-z][a-z0-9_.]{1,99}$'),
    value       JSONB       NOT NULL,
    description TEXT        NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TRIGGER platform_settings_updated_at
    BEFORE UPDATE ON platform_settings
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

INSERT INTO platform_settings (key, value, description) VALUES
    ('platform.region',   '"UZ"',   'Operating country (ISO 3166-1 alpha-2)'),
    ('platform.currency', '"UZS"',  'Settlement currency (ISO 4217); amounts stored in tiyin');

-- +goose Down
DROP TABLE IF EXISTS platform_settings;
DROP FUNCTION IF EXISTS set_updated_at();
