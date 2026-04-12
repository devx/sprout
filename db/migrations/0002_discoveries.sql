CREATE TABLE IF NOT EXISTS discoveries (
  id TEXT PRIMARY KEY,
  site_id TEXT NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
  agent_id TEXT NOT NULL REFERENCES agents(id) ON DELETE CASCADE,
  source TEXT NOT NULL,
  hostname TEXT NULL,
  serial_number TEXT NULL,
  architecture TEXT NOT NULL,
  interfaces JSONB NOT NULL DEFAULT '[]'::jsonb,
  disks JSONB NOT NULL DEFAULT '[]'::jsonb,
  status TEXT NOT NULL,
  accepted_machine_id TEXT NULL REFERENCES machines(id) ON DELETE SET NULL,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_discoveries_site_id ON discoveries(site_id);
