-- +goose Up
ALTER TABLE organizations
  ADD COLUMN subscribe_deadline_at TIMESTAMPTZ NULL;

-- +goose Down
ALTER TABLE organizations
  DROP COLUMN IF EXISTS subscribe_deadline_at;
