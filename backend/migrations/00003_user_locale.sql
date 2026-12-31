-- +goose Up
-- Preferred language for emails and notifications.
ALTER TABLE users ADD COLUMN locale text NOT NULL DEFAULT 'uz' CHECK (locale IN ('uz', 'ru', 'en'));

-- +goose Down
ALTER TABLE users DROP COLUMN locale;
