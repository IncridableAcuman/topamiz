-- +goose Up
CREATE TABLE listings (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id        uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind            text NOT NULL CHECK (kind IN ('lost', 'found')),
    status          text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'closed', 'removed')),
    close_reason    text CHECK (close_reason IN ('returned', 'self_resolved', 'not_relevant')),
    title           text NOT NULL CHECK (char_length(title) BETWEEN 3 AND 120),
    description     text NOT NULL DEFAULT '' CHECK (char_length(description) <= 4000),
    category_id     smallint NOT NULL REFERENCES categories (id),
    region_id       smallint NOT NULL REFERENCES regions (id),
    place           text NOT NULL DEFAULT '' CHECK (char_length(place) <= 200),
    occurred_on     date NOT NULL,
    color           text CHECK (char_length(color) <= 40),
    brand           text CHECK (char_length(brand) <= 60),
    -- Ownership-verification details (IMEI, hidden marks, contents). Visible
    -- to the listing owner only; never in public responses (business rule 2).
    private_details text NOT NULL DEFAULT '' CHECK (char_length(private_details) <= 2000),
    expires_at      timestamptz NOT NULL,
    closed_at       timestamptz,
    deleted_at      timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    CHECK ((status = 'closed') = (close_reason IS NOT NULL))
);

CREATE TRIGGER listings_set_updated_at BEFORE UPDATE ON listings
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Public feed: active, not deleted, newest first.
CREATE INDEX listings_feed_idx ON listings (kind, created_at DESC) WHERE status = 'active' AND deleted_at IS NULL;
CREATE INDEX listings_owner_idx ON listings (owner_id, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX listings_category_idx ON listings (category_id) WHERE status = 'active' AND deleted_at IS NULL;
CREATE INDEX listings_region_idx ON listings (region_id) WHERE status = 'active' AND deleted_at IS NULL;
-- Keyword search with ILIKE (Phase 3 adds full-text ranking).
CREATE INDEX listings_title_trgm_idx ON listings USING gin (title gin_trgm_ops);

CREATE TABLE listing_images (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    listing_id uuid NOT NULL REFERENCES listings (id) ON DELETE CASCADE,
    key_full   text NOT NULL,
    key_thumb  text NOT NULL,
    width      int NOT NULL,
    height     int NOT NULL,
    position   smallint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX listing_images_listing_idx ON listing_images (listing_id, position);

-- +goose Down
DROP TABLE listing_images;
DROP TABLE listings;
