CREATE TABLE IF NOT EXISTS policy_decisions (
  id TEXT PRIMARY KEY,
  site_id TEXT NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
  machine_id TEXT NOT NULL REFERENCES machines(id) ON DELETE CASCADE,
  action TEXT NOT NULL,
  subject TEXT NOT NULL,
  allowed BOOLEAN NOT NULL,
  reason TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_policy_decisions_machine_id ON policy_decisions(machine_id);
CREATE INDEX IF NOT EXISTS idx_policy_decisions_site_id ON policy_decisions(site_id);
