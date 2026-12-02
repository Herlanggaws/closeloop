-- +goose Up
CREATE TABLE IF NOT EXISTS ticket_sentry_links (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  ticket_id UUID NOT NULL REFERENCES tickets(id) ON DELETE CASCADE,
  report_id UUID REFERENCES reports(id) ON DELETE SET NULL,
  project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  sentry_issue_id TEXT NOT NULL,
  sentry_short_id TEXT,
  title TEXT,
  culprit TEXT,
  level TEXT,
  event_count BIGINT,
  user_count BIGINT,
  first_seen TIMESTAMPTZ,
  last_seen TIMESTAMPTZ,
  first_release TEXT,
  permalink TEXT,
  frames JSONB,
  breadcrumbs JSONB,
  match_method TEXT NOT NULL CHECK (match_method IN ('event_id', 'user_time')),
  fetched_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (ticket_id, sentry_issue_id)
);

CREATE INDEX IF NOT EXISTS ticket_sentry_links_project_issue_idx
  ON ticket_sentry_links (project_id, sentry_issue_id);

-- +goose Down
DROP INDEX IF EXISTS ticket_sentry_links_project_issue_idx;
DROP TABLE IF EXISTS ticket_sentry_links;
