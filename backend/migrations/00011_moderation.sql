-- +goose Up

-- Removal by a moderator: the listing disappears for everyone but its owner,
-- who sees the reason. Restoring returns it to 'active'.
ALTER TABLE listings
    ADD COLUMN removed_reason text CHECK (removed_reason IN ('spam', 'fake', 'scam', 'prohibited', 'offensive', 'contact_info', 'duplicate', 'other')),
    ADD COLUMN removed_note   text CHECK (char_length(removed_note) <= 500),
    ADD COLUMN removed_at     timestamptz,
    ADD CONSTRAINT listings_removed_reason CHECK ((status = 'removed') = (removed_reason IS NOT NULL));

-- A user's report about a listing. One per reporter and listing.
CREATE TABLE listing_reports (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    listing_id  uuid        NOT NULL REFERENCES listings (id) ON DELETE CASCADE,
    reporter_id uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    reason      text        NOT NULL CHECK (reason IN ('spam', 'fake', 'scam', 'prohibited', 'offensive', 'contact_info', 'duplicate', 'other')),
    note        text        CHECK (char_length(note) <= 500),
    status      text        NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'actioned', 'dismissed')),
    reviewed_by uuid        REFERENCES users (id) ON DELETE SET NULL,
    reviewed_at timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (listing_id, reporter_id)
);
CREATE INDEX listing_reports_status ON listing_reports (status, created_at);
CREATE INDEX listing_reports_listing ON listing_reports (listing_id);

-- Message reports get the same review outcome as listing reports.
ALTER TABLE message_reports DROP CONSTRAINT message_reports_status_check;
UPDATE message_reports SET status = 'dismissed' WHERE status = 'reviewed';
ALTER TABLE message_reports
    ADD CONSTRAINT message_reports_status_check CHECK (status IN ('open', 'actioned', 'dismissed')),
    ADD COLUMN reviewed_by uuid REFERENCES users (id) ON DELETE SET NULL,
    ADD COLUMN reviewed_at timestamptz;

-- Handovers waiting for the owner's confirmation get one reminder.
ALTER TABLE handovers ADD COLUMN reminded_at timestamptz;
CREATE INDEX handovers_stalled ON handovers (handed_over_at) WHERE status = 'handed_over';

-- +goose Down
DROP INDEX IF EXISTS handovers_stalled;
ALTER TABLE handovers DROP COLUMN IF EXISTS reminded_at;
ALTER TABLE message_reports DROP COLUMN IF EXISTS reviewed_at, DROP COLUMN IF EXISTS reviewed_by,
    DROP CONSTRAINT IF EXISTS message_reports_status_check;
UPDATE message_reports SET status = 'reviewed' WHERE status <> 'open';
ALTER TABLE message_reports ADD CONSTRAINT message_reports_status_check CHECK (status IN ('open', 'reviewed'));
DROP TABLE IF EXISTS listing_reports;
ALTER TABLE listings DROP CONSTRAINT IF EXISTS listings_removed_reason,
    DROP COLUMN IF EXISTS removed_at, DROP COLUMN IF EXISTS removed_note, DROP COLUMN IF EXISTS removed_reason;
