CREATE TABLE IF NOT EXISTS ip_allocations (
  id TEXT PRIMARY KEY,
  network_id TEXT NOT NULL REFERENCES networks(id) ON DELETE CASCADE,
  machine_id TEXT NOT NULL REFERENCES machines(id) ON DELETE CASCADE,
  ip_address TEXT NOT NULL,
  mac_address TEXT NOT NULL,
  hostname TEXT NOT NULL,
  allocated_at TIMESTAMPTZ NOT NULL,
  released_at TIMESTAMPTZ NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_ip_allocations_network_ip ON ip_allocations(network_id, ip_address);
CREATE UNIQUE INDEX IF NOT EXISTS idx_ip_allocations_active_machine_network ON ip_allocations(network_id, machine_id) WHERE released_at IS NULL;
