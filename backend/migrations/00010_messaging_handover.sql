-- +goose Up

-- A private conversation between the owner (claimant) and the finder of an
-- approved claim. Opened when the claim is approved; closed (read-only) when
-- the approval is overturned. Phone numbers and card numbers are refused in
-- messages (business rule 1, D7), so people talk only here.
CREATE TABLE conversations (
    id              uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    claim_id        uuid        NOT NULL UNIQUE REFERENCES claims (id) ON DELETE CASCADE,
    listing_id      uuid        NOT NULL REFERENCES listings (id) ON DELETE CASCADE,
    owner_id        uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    finder_id       uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    status          text        NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
    -- Last message id each side has read (messages.id is increasing).
    owner_read_id   bigint      NOT NULL DEFAULT 0,
    finder_read_id  bigint      NOT NULL DEFAULT 0,
    last_message_at timestamptz NOT NULL DEFAULT now(),
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    CHECK (owner_id <> finder_id)
);
CREATE INDEX conversations_owner ON conversations (owner_id, last_message_at DESC);
CREATE INDEX conversations_finder ON conversations (finder_id, last_message_at DESC);

CREATE TRIGGER conversations_updated_at
    BEFORE UPDATE ON conversations
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- kind 'system': body is a stable key ("handover.completed") the client
-- translates; sender_id is NULL.
CREATE TABLE messages (
    id              bigserial   PRIMARY KEY,
    conversation_id uuid        NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
    sender_id       uuid        REFERENCES users (id) ON DELETE SET NULL,
    kind            text        NOT NULL DEFAULT 'text' CHECK (kind IN ('text', 'system')),
    body            text        NOT NULL CHECK (char_length(body) BETWEEN 1 AND 2000),
    -- Chosen by the sender's client: a retried send is stored once.
    client_id       uuid,
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX messages_conversation ON messages (conversation_id, id);
CREATE UNIQUE INDEX messages_client_uniq ON messages (conversation_id, sender_id, client_id) WHERE client_id IS NOT NULL;

-- Abuse reports on messages, reviewed by moderators (Phase 7 UI).
CREATE TABLE message_reports (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    message_id  bigint      NOT NULL REFERENCES messages (id) ON DELETE CASCADE,
    reporter_id uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    reason      text        NOT NULL CHECK (reason IN ('spam', 'abuse', 'scam', 'off_platform', 'other')),
    note        text        CHECK (char_length(note) <= 500),
    status      text        NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'reviewed')),
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (message_id, reporter_id)
);
CREATE INDEX message_reports_status ON message_reports (status, created_at DESC);

-- Handing the item over (business rule 10).
--   pending     → the owner holds a one-time code (shown only to the owner)
--   handed_over → the finder entered the owner's code at the meeting
--   completed   → the owner confirmed receiving the item
--   cancelled   → the approval was overturned
-- The code is AES-GCM encrypted (platform/secretbox) and bound to the row id;
-- five wrong entries lock it until the owner issues a new one.
CREATE TABLE handovers (
    id              uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    claim_id        uuid        NOT NULL UNIQUE REFERENCES claims (id) ON DELETE CASCADE,
    owner_id        uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    finder_id       uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    status          text        NOT NULL DEFAULT 'pending'
                    CHECK (status IN ('pending', 'handed_over', 'completed', 'cancelled')),
    code_enc        bytea,
    code_expires_at timestamptz,
    failed_attempts smallint    NOT NULL DEFAULT 0,
    handed_over_at  timestamptz,
    completed_at    timestamptz,
    cancelled_at    timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    CHECK (owner_id <> finder_id),
    CHECK (status <> 'completed' OR (handed_over_at IS NOT NULL AND completed_at IS NOT NULL))
);
CREATE INDEX handovers_owner ON handovers (owner_id);
CREATE INDEX handovers_finder ON handovers (finder_id);

CREATE TRIGGER handovers_updated_at
    BEFORE UPDATE ON handovers
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Conversations for claims approved before this migration.
INSERT INTO conversations (claim_id, listing_id, owner_id, finder_id, last_message_at)
SELECT id, listing_id, claimant_id, finder_id, COALESCE(decided_at, updated_at)
FROM claims WHERE status = 'approved'
ON CONFLICT (claim_id) DO NOTHING;

-- +goose Down
DROP TABLE IF EXISTS handovers;
DROP TABLE IF EXISTS message_reports;
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS conversations;
