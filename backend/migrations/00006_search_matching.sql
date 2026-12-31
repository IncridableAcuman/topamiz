-- +goose Up
-- Phase 3: search and matching.

-- Region centres (capitals) for distance between listings and the map view.
ALTER TABLE regions ADD COLUMN lat double precision NOT NULL DEFAULT 0,
                    ADD COLUMN lng double precision NOT NULL DEFAULT 0;
UPDATE regions r SET lat = v.lat, lng = v.lng FROM (VALUES
    ('tashkent-city', 41.2995, 69.2401), ('tashkent', 41.0400, 69.3600), ('andijan', 40.7821, 72.3442),
    ('bukhara', 39.7747, 64.4286), ('fergana', 40.3864, 71.7864), ('jizzakh', 40.1158, 67.8422),
    ('kashkadarya', 38.8606, 65.7891), ('khorezm', 41.5500, 60.6333), ('namangan', 40.9983, 71.6726),
    ('navoi', 40.0844, 65.3792), ('samarkand', 39.6542, 66.9597), ('surkhandarya', 37.2242, 67.2783),
    ('syrdarya', 40.4897, 68.7842), ('karakalpakstan', 42.4531, 59.6103)
) AS v(slug, lat, lng) WHERE r.slug = v.slug;

-- Folded public text (title, brand, colour, place, description) written by
-- the app (textnorm.Fold: lower case, Cyrillic → Latin). Never includes
-- private_details.
ALTER TABLE listings ADD COLUMN search_text text NOT NULL DEFAULT '';
UPDATE listings SET search_text = lower(concat_ws(' ', title, brand, color, place, description));
DROP INDEX IF EXISTS listings_title_trgm_idx;
CREATE INDEX listings_search_trgm_idx ON listings USING gin (search_text gin_trgm_ops)
    WHERE status = 'active' AND deleted_at IS NULL;
-- Matching candidates: opposite kind, same category, event date window.
CREATE INDEX listings_match_idx ON listings (kind, category_id, occurred_on)
    WHERE status = 'active' AND deleted_at IS NULL;
CREATE INDEX listings_occurred_idx ON listings (occurred_on DESC) WHERE status = 'active' AND deleted_at IS NULL;

-- Algorithmic suggestions pairing a lost and a found listing. A score never
-- proves ownership (business rule 3); "confirmed" is set only by the claims
-- workflow (Phase 4) after verification.
CREATE TABLE matches (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    lost_id        uuid NOT NULL REFERENCES listings (id) ON DELETE CASCADE,
    found_id       uuid NOT NULL REFERENCES listings (id) ON DELETE CASCADE,
    score          smallint NOT NULL CHECK (score BETWEEN 0 AND 100),
    -- Per-factor explanation built from public fields only.
    breakdown      jsonb NOT NULL,
    algorithm      text NOT NULL,
    status         text NOT NULL DEFAULT 'suggested' CHECK (status IN ('suggested', 'confirmed', 'rejected')),
    -- Each side's own view: hidden ("dismissed") or flagged as wrong ("reported").
    lost_feedback  text CHECK (lost_feedback IN ('dismissed', 'reported')),
    found_feedback text CHECK (found_feedback IN ('dismissed', 'reported')),
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (lost_id, found_id)
);
CREATE TRIGGER matches_set_updated_at BEFORE UPDATE ON matches FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE INDEX matches_lost_idx ON matches (lost_id, score DESC);
CREATE INDEX matches_found_idx ON matches (found_id, score DESC);

-- "This match is wrong" reports: hide the match for the reporter and feed
-- weight tuning.
CREATE TABLE match_reports (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    match_id    uuid NOT NULL REFERENCES matches (id) ON DELETE CASCADE,
    reporter_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    reason      text NOT NULL CHECK (reason IN ('different_item', 'different_place', 'different_time', 'other')),
    comment     text NOT NULL DEFAULT '' CHECK (char_length(comment) <= 500),
    score       smallint NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (match_id, reporter_id)
);

-- Outbox: listings to (re)match, written in the same transaction as the
-- listing change and drained by the matching worker.
CREATE TABLE match_queue (
    listing_id  uuid PRIMARY KEY REFERENCES listings (id) ON DELETE CASCADE,
    enqueued_at timestamptz NOT NULL DEFAULT now(),
    attempts    int NOT NULL DEFAULT 0
);

-- In-app notifications (polling now, WebSocket in Phase 6).
CREATE TABLE notifications (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind       text NOT NULL,
    data       jsonb NOT NULL DEFAULT '{}',
    read_at    timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX notifications_user_idx ON notifications (user_id, created_at DESC);
CREATE INDEX notifications_unread_idx ON notifications (user_id) WHERE read_at IS NULL;

-- +goose Down
DROP TABLE notifications;
DROP TABLE match_queue;
DROP TABLE match_reports;
DROP TABLE matches;
DROP INDEX listings_occurred_idx;
DROP INDEX listings_match_idx;
DROP INDEX listings_search_trgm_idx;
ALTER TABLE listings DROP COLUMN search_text;
CREATE INDEX listings_title_trgm_idx ON listings USING gin (title gin_trgm_ops);
ALTER TABLE regions DROP COLUMN lat, DROP COLUMN lng;
