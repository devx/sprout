CREATE TABLE IF NOT EXISTS networks (
  id TEXT PRIMARY KEY,
  site_id TEXT NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  cidr TEXT NOT NULL,
  gateway TEXT NOT NULL,
  dns JSONB NOT NULL DEFAULT '[]'::jsonb,
  range_start TEXT NOT NULL,
  range_end TEXT NOT NULL,
  vlan_id INTEGER NULL,
  purpose TEXT NOT NULL DEFAULT 'provisioning',
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_networks_site_id ON networks(site_id);
