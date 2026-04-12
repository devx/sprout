CREATE TABLE IF NOT EXISTS approvals (
  id TEXT PRIMARY KEY,
  machine_id TEXT NOT NULL REFERENCES machines(id) ON DELETE CASCADE,
  site_id TEXT NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
  action TEXT NOT NULL,
  decision TEXT NOT NULL,
  approved_by TEXT NOT NULL,
  reason TEXT NULL,
  expires_at TIMESTAMPTZ NULL,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_approvals_machine_id ON approvals(machine_id);

CREATE TABLE IF NOT EXISTS action_executions (
  id TEXT PRIMARY KEY,
  machine_id TEXT NOT NULL REFERENCES machines(id) ON DELETE CASCADE,
  site_id TEXT NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
  action TEXT NOT NULL,
  status TEXT NOT NULL,
  requested_by TEXT NOT NULL,
  approval_id TEXT NULL REFERENCES approvals(id) ON DELETE SET NULL,
  workflow_id TEXT NULL REFERENCES workflows(id) ON DELETE SET NULL,
  reason TEXT NULL,
  command TEXT NULL,
  image_ref TEXT NULL,
  profile_ref TEXT NULL,
  result_summary TEXT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_action_executions_machine_id ON action_executions(machine_id);
CREATE INDEX IF NOT EXISTS idx_action_executions_workflow_id ON action_executions(workflow_id);

CREATE TABLE IF NOT EXISTS evidence_records (
  id TEXT PRIMARY KEY,
  execution_id TEXT NOT NULL REFERENCES action_executions(id) ON DELETE CASCADE,
  uri TEXT NOT NULL,
  kind TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_evidence_records_execution_id ON evidence_records(execution_id);
