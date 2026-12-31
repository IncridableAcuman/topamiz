-- +goose Up
-- Listing private details (IMEI, hidden marks) are stored encrypted from now
-- on (AES-256-GCM, docs/security/ENCRYPTION.md). Existing plaintext rows are
-- encrypted by the application at startup, one verified row at a time; the
-- plaintext column is emptied per row only after the ciphertext was checked
-- to decrypt back to the same text. The column itself is dropped in a later
-- migration, once every environment has finished the backfill.
ALTER TABLE listings ADD COLUMN private_details_enc bytea;
CREATE INDEX listings_private_plain_idx ON listings (id) WHERE private_details <> '';

-- +goose Down
-- Down keeps encrypted values: decrypting needs the application key.
DROP INDEX IF EXISTS listings_private_plain_idx;
ALTER TABLE listings DROP COLUMN IF EXISTS private_details_enc;
