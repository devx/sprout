CREATE TABLE IF NOT EXISTS integration_jobs (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  site_id TEXT NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
  machine_id TEXT REFERENCES machines(id) ON DELETE SET NULL,
  kind TEXT NOT NULL,
  provider TEXT NOT NULL,
  endpoint TEXT NOT NULL,
  status TEXT NOT NULL,
  last_run_at TIMESTAMPTZ,
  result_summary TEXT,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_integration_jobs_site_id ON integration_jobs(site_id);
CREATE INDEX IF NOT EXISTS idx_integration_jobs_machine_id ON integration_jobs(machine_id);
