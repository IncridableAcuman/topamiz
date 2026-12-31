-- +goose Up

-- Questions a finder asks anyone claiming a found listing ("What is on the
-- lock screen?"). Visible to claimants, never in public listing responses.
CREATE TABLE listing_questions (
    listing_id uuid        NOT NULL REFERENCES listings (id) ON DELETE CASCADE,
    position   smallint    NOT NULL CHECK (position BETWEEN 0 AND 4),
    question   text        NOT NULL CHECK (char_length(question) BETWEEN 5 AND 200),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (listing_id, position)
);

-- An ownership claim on a found listing.
--   pending        → waiting for the finder
--   info_requested → the finder asked follow-up questions
--   approved / rejected / cancelled (by the claimant) / expired  (final)
CREATE TABLE claims (
    id              uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    listing_id      uuid        NOT NULL REFERENCES listings (id) ON DELETE CASCADE,
    claimant_id     uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    finder_id       uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    lost_listing_id uuid        REFERENCES listings (id) ON DELETE SET NULL,
    match_id        uuid        REFERENCES matches (id) ON DELETE SET NULL,
    status          text        NOT NULL DEFAULT 'pending'
                    CHECK (status IN ('pending', 'info_requested', 'approved', 'rejected', 'cancelled', 'expired')),
    -- AES-GCM (platform/secretbox), bound to the claim id.
    proof_enc       bytea       NOT NULL,
    flags           text[]      NOT NULL DEFAULT '{}',
    decision_reason text        CHECK (decision_reason IN ('wrong_answers', 'insufficient_proof', 'suspicious', 'other_approved', 'listing_closed', 'other')),
    decision_note   text        CHECK (char_length(decision_note) <= 500),
    decided_at      timestamptz,
    expires_at      timestamptz NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    CHECK (claimant_id <> finder_id)
);
-- One open claim per person per listing.
CREATE UNIQUE INDEX claims_open_uniq ON claims (listing_id, claimant_id) WHERE status IN ('pending', 'info_requested');
-- At most one approved claim per listing.
CREATE UNIQUE INDEX claims_approved_uniq ON claims (listing_id) WHERE status = 'approved';
CREATE INDEX claims_listing_idx ON claims (listing_id, created_at DESC);
CREATE INDEX claims_claimant_idx ON claims (claimant_id, created_at DESC);
CREATE INDEX claims_finder_idx ON claims (finder_id, created_at DESC);
CREATE INDEX claims_expiry_idx ON claims (expires_at) WHERE status IN ('pending', 'info_requested');

-- Questions and answers: the listing's questions copied at submission, then
-- any follow-ups. Answers are encrypted, bound to the claim id and position.
CREATE TABLE claim_answers (
    claim_id    uuid        NOT NULL REFERENCES claims (id) ON DELETE CASCADE,
    position    smallint    NOT NULL CHECK (position BETWEEN 0 AND 19),
    round       smallint    NOT NULL CHECK (round BETWEEN 0 AND 3), -- 0 = at submission
    question    text        NOT NULL CHECK (char_length(question) BETWEEN 5 AND 200),
    answer_enc  bytea,
    asked_at    timestamptz NOT NULL DEFAULT now(),
    answered_at timestamptz,
    PRIMARY KEY (claim_id, position)
);

-- Who did what, for the claim history and investigations.
CREATE TABLE claim_events (
    id         bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    claim_id   uuid        NOT NULL REFERENCES claims (id) ON DELETE CASCADE,
    actor_id   uuid        REFERENCES users (id) ON DELETE SET NULL,
    actor_role text        NOT NULL CHECK (actor_role IN ('claimant', 'finder', 'staff', 'system')),
    kind       text        NOT NULL,
    data       jsonb       NOT NULL DEFAULT '{}',
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX claim_events_claim_idx ON claim_events (claim_id, id);

-- A party contests a decision; staff investigate.
--   open → investigating → resolved (upheld / overturned) | dismissed
CREATE TABLE disputes (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    claim_id    uuid        NOT NULL REFERENCES claims (id) ON DELETE CASCADE,
    opened_by   uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    opener_role text        NOT NULL CHECK (opener_role IN ('claimant', 'finder')),
    reason      text        NOT NULL CHECK (reason IN ('wrongly_rejected', 'false_claim', 'fraud', 'other')),
    description text        NOT NULL CHECK (char_length(description) BETWEEN 20 AND 2000),
    status      text        NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'investigating', 'resolved', 'dismissed')),
    outcome     text        CHECK (outcome IN ('upheld', 'overturned')),
    resolution  text        CHECK (char_length(resolution) <= 2000),
    assignee_id uuid        REFERENCES users (id) ON DELETE SET NULL,
    resolved_by uuid        REFERENCES users (id) ON DELETE SET NULL,
    resolved_at timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX disputes_open_uniq ON disputes (claim_id) WHERE status IN ('open', 'investigating');
CREATE INDEX disputes_status_idx ON disputes (status, created_at);
CREATE INDEX disputes_opened_by_idx ON disputes (opened_by, created_at DESC);

-- +goose Down
DROP TABLE disputes;
DROP TABLE claim_events;
DROP TABLE claim_answers;
DROP TABLE claims;
DROP TABLE listing_questions;
