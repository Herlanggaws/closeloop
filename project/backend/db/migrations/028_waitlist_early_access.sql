-- +goose Up
ALTER TABLE waitlist
  ADD COLUMN early_access_invited_at TIMESTAMPTZ NULL;

-- +goose Down
ALTER TABLE waitlist
  DROP COLUMN IF EXISTS early_access_invited_at;
