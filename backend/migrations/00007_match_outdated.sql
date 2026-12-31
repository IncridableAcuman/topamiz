-- +goose Up
-- A pair that no longer passes the threshold after an edit is deleted, unless
-- someone acted on it (dismissed/reported): then it is kept for history and
-- tuning but marked outdated, so it is no longer offered as a suggestion.
ALTER TABLE matches ADD COLUMN outdated boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE matches DROP COLUMN outdated;
