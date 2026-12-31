-- +goose Up

-- An owner's appeal against a moderator's removal. One per removal: a new
-- appeal is possible only after the listing is removed again.
CREATE TABLE listing_appeals (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    listing_id  uuid        NOT NULL REFERENCES listings (id) ON DELETE CASCADE,
    owner_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    removed_at  timestamptz NOT NULL, -- the removal this appeal answers
    reason      text        NOT NULL CHECK (char_length(reason) BETWEEN 20 AND 2000),
    evidence    text        NOT NULL DEFAULT '' CHECK (char_length(evidence) <= 2000),
    status      text        NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'accepted', 'rejected')),
    resolution  text        CHECK (char_length(resolution) <= 1000),
    reviewed_by uuid        REFERENCES users (id) ON DELETE SET NULL,
    reviewed_at timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (listing_id, removed_at),
    CHECK ((status = 'open') = (reviewed_at IS NULL))
);
CREATE INDEX listing_appeals_status ON listing_appeals (status, created_at);

-- Who removed a listing: the appeal goes to someone else.
ALTER TABLE listings ADD COLUMN removed_by uuid REFERENCES users (id) ON DELETE SET NULL;

-- Automatic flags enter the same moderation queues as user reports, with no
-- reporter: links/handles/emails in chat, prohibited-item words in listings.
-- They never hide or remove anything by themselves.
ALTER TABLE message_reports ALTER COLUMN reporter_id DROP NOT NULL,
    DROP CONSTRAINT message_reports_reason_check,
    ADD CONSTRAINT message_reports_reason_check CHECK (reason IN ('spam', 'abuse', 'scam', 'off_platform', 'other', 'contact_detected'));
CREATE UNIQUE INDEX message_reports_one_system ON message_reports (message_id) WHERE reporter_id IS NULL;
ALTER TABLE messages ADD COLUMN contact_flag text CHECK (contact_flag IN ('telegram', 'instagram', 'whatsapp', 'email', 'link'));

ALTER TABLE listing_reports ALTER COLUMN reporter_id DROP NOT NULL;
CREATE UNIQUE INDEX listing_reports_one_system ON listing_reports (listing_id) WHERE reporter_id IS NULL;

-- +goose Down
DROP INDEX IF EXISTS listing_reports_one_system;
DELETE FROM listing_reports WHERE reporter_id IS NULL;
ALTER TABLE listing_reports ALTER COLUMN reporter_id SET NOT NULL;
ALTER TABLE messages DROP COLUMN IF EXISTS contact_flag;
DROP INDEX IF EXISTS message_reports_one_system;
DELETE FROM message_reports WHERE reporter_id IS NULL;
ALTER TABLE message_reports DROP CONSTRAINT IF EXISTS message_reports_reason_check,
    ADD CONSTRAINT message_reports_reason_check CHECK (reason IN ('spam', 'abuse', 'scam', 'off_platform', 'other'));
ALTER TABLE message_reports ALTER COLUMN reporter_id SET NOT NULL;
ALTER TABLE listings DROP COLUMN IF EXISTS removed_by;
DROP TABLE IF EXISTS listing_appeals;
