-- +goose Up
-- Fiscal receipts for live Payme payments (DECISIONS D9). Payme fiscalises
-- each performed or refunded transaction and reports the receipt through
-- SetFiscalData; the raw data is kept per transaction and type, and the
-- payment receipt's public QR link (ofd.soliq.uz) is shown to the payer.
ALTER TABLE payments
    ADD COLUMN receipt_url text
        CHECK (receipt_url IS NULL OR (receipt_url LIKE 'https://%' AND char_length(receipt_url) <= 2048));

CREATE TABLE payme_fiscal_receipts (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    payme_tx_id uuid        NOT NULL REFERENCES payme_transactions (id) ON DELETE RESTRICT,
    type        text        NOT NULL CHECK (type IN ('PERFORM', 'CANCEL')),
    fiscal_data jsonb       NOT NULL CHECK (jsonb_typeof(fiscal_data) = 'object'),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (payme_tx_id, type)
);

CREATE TRIGGER payme_fiscal_receipts_updated_at
    BEFORE UPDATE ON payme_fiscal_receipts
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose Down
DROP TABLE IF EXISTS payme_fiscal_receipts;
ALTER TABLE payments DROP COLUMN IF EXISTS receipt_url;
