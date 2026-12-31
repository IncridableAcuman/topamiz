-- +goose Up
-- Account deletion anonymizes the user row instead of deleting it: claims,
-- chats, payments and audit records of the other party stay intact and
-- point at a person who no longer has a name, email, phone or avatar.
ALTER TABLE users DROP CONSTRAINT users_status_check,
    ADD CONSTRAINT users_status_check CHECK (status IN ('active', 'suspended', 'blocked', 'deleted')),
    ADD COLUMN deleted_at timestamptz,
    ADD CONSTRAINT users_deleted_at CHECK ((status = 'deleted') = (deleted_at IS NOT NULL));

-- +goose Down
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_deleted_at, DROP COLUMN IF EXISTS deleted_at,
    DROP CONSTRAINT IF EXISTS users_status_check;
UPDATE users SET status = 'blocked' WHERE status = 'deleted';
ALTER TABLE users ADD CONSTRAINT users_status_check CHECK (status IN ('active', 'suspended', 'blocked'));
