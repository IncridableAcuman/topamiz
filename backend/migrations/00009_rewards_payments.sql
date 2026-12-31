-- +goose Up

-- A reward agreement on an approved claim (D2: the owner offers, the finder
-- accepts, counters or waives). One per claim.
--   negotiating → agreed → paid (→ refunded)
--   negotiating / agreed → free (finder waived) | cancelled (owner withdrew, claim reversed)
-- Money is integer tiyin (D1). The commission rate is copied when the parties
-- agree, so later admin changes never alter an agreement (D5).
CREATE TABLE reward_agreements (
    id               uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    claim_id         uuid        NOT NULL UNIQUE REFERENCES claims (id) ON DELETE CASCADE,
    owner_id         uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,  -- pays (the claimant)
    finder_id        uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,  -- receives
    status           text        NOT NULL DEFAULT 'negotiating'
                     CHECK (status IN ('negotiating', 'agreed', 'paid', 'free', 'cancelled', 'refunded')),
    amount           bigint      CHECK (amount > 0),        -- current proposal / agreed amount
    proposed_by      text        CHECK (proposed_by IN ('owner', 'finder')),
    rounds           smallint    NOT NULL DEFAULT 0,
    commission_bps   integer     CHECK (commission_bps BETWEEN 0 AND 10000),
    commission       bigint      CHECK (commission >= 0),
    finder_amount    bigint      CHECK (finder_amount >= 0),
    agreed_at        timestamptz,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    CHECK (owner_id <> finder_id),
    CHECK (status <> 'agreed' OR (amount IS NOT NULL AND commission IS NOT NULL AND commission + finder_amount = amount))
);
CREATE INDEX reward_agreements_owner ON reward_agreements (owner_id, updated_at DESC);
CREATE INDEX reward_agreements_finder ON reward_agreements (finder_id, updated_at DESC);

CREATE TRIGGER reward_agreements_updated_at
    BEFORE UPDATE ON reward_agreements
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Negotiation history and payment milestones, shown to both parties.
CREATE TABLE reward_events (
    id           bigserial   PRIMARY KEY,
    agreement_id uuid        NOT NULL REFERENCES reward_agreements (id) ON DELETE CASCADE,
    actor_role   text        NOT NULL CHECK (actor_role IN ('owner', 'finder', 'staff', 'system', 'provider')),
    kind         text        NOT NULL,
    amount       bigint,
    note         text        CHECK (char_length(note) <= 300),
    created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX reward_events_agreement ON reward_events (agreement_id, id);

-- A payment of an agreed reward through a provider. Success is recorded only
-- from the provider's authenticated callback, never from the frontend.
--   pending → paid → refund_requested → refunded
--   pending → cancelled (provider cancel / timeout)
-- payout_status: the finder's share stays on hold until a legal payout model
-- is approved (D6) — no money movement is simulated.
CREATE TABLE payments (
    id             uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    agreement_id   uuid        NOT NULL REFERENCES reward_agreements (id) ON DELETE RESTRICT,
    payer_id       uuid        NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    payee_id       uuid        NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    provider       text        NOT NULL CHECK (provider IN ('payme')),
    status         text        NOT NULL DEFAULT 'pending'
                   CHECK (status IN ('pending', 'paid', 'cancelled', 'refund_requested', 'refunded')),
    amount         bigint      NOT NULL CHECK (amount > 0),
    commission     bigint      NOT NULL CHECK (commission >= 0),
    finder_amount  bigint      NOT NULL CHECK (finder_amount >= 0),
    payout_status  text        NOT NULL DEFAULT 'none'
                   CHECK (payout_status IN ('none', 'pending_payout', 'on_hold', 'cancelled')),
    paid_at        timestamptz,
    refunded_at    timestamptz,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    CHECK (commission + finder_amount = amount)
);
-- One live payment per agreement.
CREATE UNIQUE INDEX payments_live_uniq ON payments (agreement_id) WHERE status IN ('pending', 'paid', 'refund_requested');
CREATE INDEX payments_payer ON payments (payer_id, created_at DESC);
CREATE INDEX payments_payee ON payments (payee_id, created_at DESC);
CREATE INDEX payments_status ON payments (status, created_at DESC);

CREATE TRIGGER payments_updated_at
    BEFORE UPDATE ON payments
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Payme Merchant API transactions (JSON-RPC callbacks). payme_id is Payme's
-- transaction id: repeated calls with it are answered from this row
-- (idempotency). Times are kept as Payme expects them (Unix ms).
CREATE TABLE payme_transactions (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    payme_id     text        NOT NULL UNIQUE CHECK (char_length(payme_id) BETWEEN 1 AND 64),
    payment_id   uuid        NOT NULL REFERENCES payments (id) ON DELETE RESTRICT,
    payme_time   bigint      NOT NULL,
    amount       bigint      NOT NULL CHECK (amount > 0),
    state        smallint    NOT NULL CHECK (state IN (1, 2, -1, -2)),
    reason       smallint,
    create_time  bigint      NOT NULL,
    perform_time bigint      NOT NULL DEFAULT 0,
    cancel_time  bigint      NOT NULL DEFAULT 0,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);
-- At most one waiting transaction per payment.
CREATE UNIQUE INDEX payme_transactions_waiting_uniq ON payme_transactions (payment_id) WHERE state = 1;
CREATE INDEX payme_transactions_time ON payme_transactions (create_time);

CREATE TRIGGER payme_transactions_updated_at
    BEFORE UPDATE ON payme_transactions
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

INSERT INTO platform_settings (key, value, description) VALUES
    ('reward.commission_bps', '1000', 'Commission on paid rewards in basis points (1000 = 10%), deducted from the reward (D5)');

-- +goose Down
DELETE FROM platform_settings WHERE key = 'reward.commission_bps';
DROP TABLE IF EXISTS payme_transactions;
DROP TABLE IF EXISTS payments;
DROP TABLE IF EXISTS reward_events;
DROP TABLE IF EXISTS reward_agreements;
