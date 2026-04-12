CREATE TABLE IF NOT EXISTS sync_jobs (
  id TEXT PRIMARY KEY,
  site_id TEXT NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
  artifact_ref TEXT NOT NULL REFERENCES artifacts(ref) ON DELETE RESTRICT,
  mode TEXT NOT NULL,
  status TEXT NOT NULL,
  assigned_agent_id TEXT NULL REFERENCES agents(id) ON DELETE SET NULL,
  lease_expires_at TIMESTAMPTZ NULL,
  result_summary TEXT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_sync_jobs_site_id ON sync_jobs(site_id);
