-- name: GetAgreement :one
SELECT * FROM reward_agreements WHERE id = $1;

-- name: GetAgreementByClaim :one
SELECT * FROM reward_agreements WHERE claim_id = $1;

-- name: GetAgreementForUpdate :one
SELECT * FROM reward_agreements WHERE id = $1 FOR UPDATE;

-- name: CreateAgreement :one
INSERT INTO reward_agreements (claim_id, owner_id, finder_id)
VALUES ($1, $2, $3)
ON CONFLICT (claim_id) DO NOTHING
RETURNING *;

-- name: UpdateAgreement :one
UPDATE reward_agreements
SET status = $2, amount = $3, proposed_by = $4, rounds = $5,
    commission_bps = $6, commission = $7, finder_amount = $8, agreed_at = $9
WHERE id = $1
RETURNING *;

-- name: SetAgreementStatus :one
UPDATE reward_agreements SET status = $2 WHERE id = $1 RETURNING *;

-- name: InsertRewardEvent :exec
INSERT INTO reward_events (agreement_id, actor_role, kind, amount, note)
VALUES ($1, $2, $3, $4, $5);

-- name: ListRewardEvents :many
SELECT * FROM reward_events WHERE agreement_id = $1 ORDER BY id;

-- name: CreatePayment :one
INSERT INTO payments (agreement_id, payer_id, payee_id, provider, amount, commission, finder_amount)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetPayment :one
SELECT * FROM payments WHERE id = $1;

-- name: GetPaymentForUpdate :one
SELECT * FROM payments WHERE id = $1 FOR UPDATE;

-- name: LivePaymentForAgreement :one
SELECT * FROM payments
WHERE agreement_id = $1 AND status IN ('pending', 'paid', 'refund_requested')
LIMIT 1;

-- name: ListPaymentsForAgreement :many
SELECT * FROM payments WHERE agreement_id = $1 ORDER BY created_at DESC;

-- name: SetPaymentStatus :one
UPDATE payments
SET status = $2, payout_status = $3, paid_at = COALESCE(sqlc.narg('paid_at'), paid_at),
    refunded_at = COALESCE(sqlc.narg('refunded_at'), refunded_at)
WHERE id = $1
RETURNING *;

-- name: ListPaymentsForUser :many
SELECT * FROM payments
WHERE payer_id = @user_id OR payee_id = @user_id
ORDER BY created_at DESC
LIMIT 100;

-- name: ListPaymentsByStatus :many
SELECT * FROM payments
WHERE cardinality(@statuses::text[]) = 0 OR status = ANY(@statuses::text[])
ORDER BY created_at DESC
LIMIT @lim OFFSET @off;

-- name: GetCommissionBps :one
SELECT value::int AS bps FROM platform_settings WHERE key = 'reward.commission_bps';

-- name: SetCommissionBps :exec
UPDATE platform_settings SET value = to_jsonb(@bps::int) WHERE key = 'reward.commission_bps';

-- ----------------------------------------------------------------- Payme

-- name: GetPaymeTx :one
SELECT * FROM payme_transactions WHERE payme_id = $1;

-- name: GetPaymeTxForUpdate :one
SELECT * FROM payme_transactions WHERE payme_id = $1 FOR UPDATE;

-- name: WaitingPaymeTx :one
SELECT * FROM payme_transactions WHERE payment_id = $1 AND state = 1 FOR UPDATE;

-- name: CreatePaymeTx :one
INSERT INTO payme_transactions (payme_id, payment_id, payme_time, amount, state, create_time)
VALUES ($1, $2, $3, $4, 1, $5)
RETURNING *;

-- name: UpdatePaymeTx :one
UPDATE payme_transactions
SET state = $2, reason = $3, perform_time = $4, cancel_time = $5
WHERE id = $1
RETURNING *;

-- name: PaymeStatement :many
SELECT * FROM payme_transactions
WHERE payme_time >= @from_ms AND payme_time <= @to_ms
ORDER BY payme_time;

-- name: UpsertPaymeFiscalReceipt :exec
INSERT INTO payme_fiscal_receipts (payme_tx_id, type, fiscal_data)
VALUES (@payme_tx_id, @type, @fiscal_data)
ON CONFLICT (payme_tx_id, type) DO UPDATE SET fiscal_data = EXCLUDED.fiscal_data;

-- name: SetPaymentReceiptURL :exec
UPDATE payments SET receipt_url = @receipt_url WHERE id = @id;

-- name: PaymentStats :one
SELECT
  count(*) FILTER (WHERE status = 'paid')::int                                        AS paid,
  COALESCE(sum(amount) FILTER (WHERE status = 'paid'), 0)::bigint                     AS paid_amount,
  COALESCE(sum(commission) FILTER (WHERE status = 'paid'), 0)::bigint                 AS commission,
  COALESCE(sum(finder_amount) FILTER (WHERE status = 'paid' AND payout_status IN ('pending_payout', 'on_hold')), 0)::bigint AS pending_payout,
  count(*) FILTER (WHERE status = 'refund_requested')::int                            AS refund_requested
FROM payments;

-- name: CountOpenPaymentsForUser :one
-- Money in flight or owed (incl. a finder's share awaiting payout) blocks
-- account deletion: the person must stay reachable until it is settled.
SELECT count(*) FROM payments WHERE (payer_id = $1 OR payee_id = $1)
    AND (status IN ('pending', 'refund_requested') OR payout_status IN ('pending_payout', 'on_hold'));
