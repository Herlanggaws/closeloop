-- +goose Up
ALTER TABLE organizations
  ADD COLUMN IF NOT EXISTS subscribe_deadline_at TIMESTAMPTZ NULL;

-- +goose Down
ALTER TABLE organizations
  DROP COLUMN IF EXISTS subscribe_deadline_at;
