-- +goose Up
-- App Brief (non-technical user guardrails) + hybrid vector/keyword code index for Auto PR runs.
ALTER TABLE project_repos
  ADD COLUMN IF NOT EXISTS app_summary TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS business_rules TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS off_limits TEXT[] NOT NULL DEFAULT '{}'::text[],
  ADD COLUMN IF NOT EXISTS custom_off_limits TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS verify_command TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS preferred_model TEXT NOT NULL DEFAULT 'auto',
  ADD COLUMN IF NOT EXISTS tech_stack TEXT[] NOT NULL DEFAULT '{}'::text[],
  ADD COLUMN IF NOT EXISTS brief_confirmed BOOLEAN NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS index_status TEXT NOT NULL DEFAULT 'none'
    CHECK (index_status IN ('none', 'indexing', 'ready', 'failed')),
  ADD COLUMN IF NOT EXISTS indexed_files_count INT NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS last_indexed_at TIMESTAMPTZ;

CREATE TABLE IF NOT EXISTS repo_code_index (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  repo_id UUID NOT NULL REFERENCES project_repos(id) ON DELETE CASCADE,
  file_path TEXT NOT NULL,
  kind TEXT NOT NULL DEFAULT 'module',
  source TEXT NOT NULL DEFAULT 'code'
    CHECK (source IN ('code', 'user')),
  route_pattern TEXT NOT NULL DEFAULT '',
  symbols TEXT[] NOT NULL DEFAULT '{}'::text[],
  summary TEXT NOT NULL DEFAULT '',
  embedding FLOAT4[] NOT NULL DEFAULT '{}'::float4[],
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (repo_id, file_path)
);

CREATE INDEX IF NOT EXISTS repo_code_index_repo_idx ON repo_code_index (repo_id);
CREATE INDEX IF NOT EXISTS repo_code_index_project_idx ON repo_code_index (project_id);

ALTER TABLE autopr_runs
  ADD COLUMN IF NOT EXISTS base_branch TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS model_used TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS review_status TEXT NOT NULL DEFAULT 'pending'
    CHECK (review_status IN ('pending', 'approved', 'rejected')),
  ADD COLUMN IF NOT EXISTS review_note TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS reviewed_at TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS explanation TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS sequence_diagram TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS acceptance_criteria TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS unit_test_proof TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS smoke_test_proof TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE autopr_runs
  DROP COLUMN IF EXISTS smoke_test_proof,
  DROP COLUMN IF EXISTS unit_test_proof,
  DROP COLUMN IF EXISTS acceptance_criteria,
  DROP COLUMN IF EXISTS sequence_diagram,
  DROP COLUMN IF EXISTS explanation,
  DROP COLUMN IF EXISTS reviewed_at,
  DROP COLUMN IF EXISTS review_note,
  DROP COLUMN IF EXISTS review_status,
  DROP COLUMN IF EXISTS model_used,
  DROP COLUMN IF EXISTS base_branch;
DROP TABLE IF EXISTS repo_code_index;
ALTER TABLE project_repos
  DROP COLUMN IF EXISTS last_indexed_at,
  DROP COLUMN IF EXISTS indexed_files_count,
  DROP COLUMN IF EXISTS index_status,
  DROP COLUMN IF EXISTS brief_confirmed,
  DROP COLUMN IF EXISTS tech_stack,
  DROP COLUMN IF EXISTS preferred_model,
  DROP COLUMN IF EXISTS verify_command,
  DROP COLUMN IF EXISTS custom_off_limits,
  DROP COLUMN IF EXISTS off_limits,
  DROP COLUMN IF EXISTS business_rules,
  DROP COLUMN IF EXISTS app_summary;

