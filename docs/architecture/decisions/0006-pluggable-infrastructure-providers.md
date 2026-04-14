# ADR-0006: Pluggable Infrastructure Providers

## Status

Proposed

## Context

Sprout is positioned as a bare-metal lifecycle core with replaceable edges. The product scope explicitly excludes full DCIM/IPAM replacement, network fabric orchestration, and broad infrastructure management. That boundary is correct for teams that already operate those systems.

However, teams without existing IPAM, DHCP, DNS, or hardware-testing infrastructure face a gap: Sprout can orchestrate provisioning workflows, but it cannot deliver a working provisioning path on its own. The iPXE boot script assumes external DHCP. IP addresses are stored on machine records but not allocated. DNS records are not managed. Hardware validation during commissioning is not implemented. Machine selection is manual.

This creates a deployment cliff. Small teams and greenfield environments must assemble and integrate external infrastructure services before Sprout becomes useful, even though the provisioning workflow itself is ready.

The question is whether Sprout should absorb these capabilities into the core or offer them as switchable defaults that defer to external systems when those systems exist.

## Decision

Introduce a pluggable provider model for infrastructure capabilities adjacent to the lifecycle core. Each capability boundary gets a Go interface with two standard implementations:

- A **builtin** provider that ships with Sprout and works out of the box.
- An **external** provider that delegates to an existing infrastructure system via API.

Runtime configuration determines which provider is active for each capability. The builtin is the default. Configuring an external endpoint disables the builtin. The switch is passive deferral through explicit operator configuration, not automatic detection.

### Provider Boundaries

Six capabilities are expressed as provider interfaces:

| Capability | Location | Builtin Behavior | External Delegates To |
| --- | --- | --- | --- |
| DHCP | site agent | Embedded DHCP server scoped to provisioning VLANs | External DHCP management API (Kea, ISC) |
| IPAM | control plane | PostgreSQL-backed subnet allocator | NetBox, Nautobot, phpIPAM via REST |
| DNS | site agent (builtin) or control plane (external) | Embedded DNS responder for provisioning domain | External DNS API (PowerDNS, Route53, RFC 2136) |
| Network model | control plane | DB-backed network, subnet, and VLAN definitions | External DCIM source of truth via REST |
| Hardware testing | site agent | Built-in test runner for CPU, memory, disk, and NIC validation | External test framework or webhook |
| Machine allocation | control plane | Tag and constraint matcher against inventory | External scheduler or orchestrator |

### Provider Interface Pattern

Each provider follows the same structural pattern used by the existing secrets `Resolver` and BMC `Executor` interfaces: a capability-specific Go interface with implementations selected at startup based on configuration.

```go
// Example: IPAM provider interface
type Provider interface {
    Allocate(ctx context.Context, req AllocationRequest) (Allocation, error)
    Release(ctx context.Context, machineID, networkID string) error
    Get(ctx context.Context, machineID, networkID string) (Allocation, error)
    ListAllocations(ctx context.Context, networkID string) ([]Allocation, error)
}
```

Builtin implementations use PostgreSQL and local resources. External implementations are REST clients. Both satisfy the same interface. The workflow logic never knows which is active.

### Configuration Model

Each provider is controlled by environment variables following the existing `SPROUT_` prefix convention:

```
SPROUT_DHCP_PROVIDER=builtin          # default
SPROUT_IPAM_PROVIDER=builtin          # default
SPROUT_DNS_PROVIDER=builtin           # default
SPROUT_NETWORK_PROVIDER=builtin       # default
SPROUT_HWTEST_PROVIDER=builtin        # default
SPROUT_ALLOCATION_PROVIDER=builtin    # default
```

Switching to an external provider:

```
SPROUT_IPAM_PROVIDER=external
SPROUT_IPAM_EXTERNAL_URL=http://netbox:8080
SPROUT_IPAM_EXTERNAL_TOKEN=vault://secrets/netbox-token
```

Hardware testing supports a third mode, `disabled`, which skips validation entirely and allows commissioning to proceed without tests.

All providers default to `builtin`. A minimal deployment changes nothing. An enterprise deployment overrides the capabilities it wants to delegate.

### Package Layout

```
internal/
  providers/
    provider.go             # shared types and resolution logic
    dhcp/
      dhcp.go               # Provider interface and types
      builtin.go            # embedded DHCP server
      external.go           # external DHCP API client
    ipam/
      ipam.go               # Provider interface and types
      builtin.go            # PostgreSQL-backed allocator
      external.go           # NetBox/Nautobot REST client
    dns/
      dns.go                # Provider interface and types
      builtin.go            # embedded DNS responder
      external.go           # external DNS API client
    network/
      network.go            # Provider interface and types
      builtin.go            # DB-backed network definitions
      external.go           # external DCIM REST client
    hwtest/
      hwtest.go             # Provider interface and types
      builtin.go            # built-in test runner
      external.go           # external test framework client
      disabled.go           # no-op pass-through
    allocation/
      allocation.go         # Provider interface and types
      builtin.go            # tag/constraint matcher
      external.go           # external scheduler client
```

### Builtin Provider Scope

The builtin providers are intentionally scoped to provisioning concerns:

- **DHCP builtin** serves PXE options and static leases on provisioning interfaces only. It is not a general-purpose DHCP server for the estate.
- **IPAM builtin** allocates IPs within operator-defined provisioning subnets. It does not attempt to model the entire address space.
- **DNS builtin** serves an authoritative zone for the provisioning domain (e.g., `provisioning.sprout.local`). It does not manage production DNS.
- **Network model builtin** stores operator-defined network and subnet definitions in PostgreSQL. It does not discover or model physical fabric topology.
- **Hardware testing builtin** runs standard validation checks (memory, disk SMART, CPU stress, NIC link) through the existing task runner. It does not replace a full hardware certification suite.
- **Machine allocation builtin** matches machines in `ready` state against label, architecture, and hardware constraints. It does not implement rack-aware placement or power-budget optimization.

This scoping keeps the builtins useful for standalone deployments without pulling Sprout toward becoming a general-purpose infrastructure platform.

### Builtin Data Model

The IPAM and network model builtins require new PostgreSQL tables:

```sql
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

CREATE TABLE IF NOT EXISTS ip_allocations (
    id TEXT PRIMARY KEY,
    network_id TEXT NOT NULL REFERENCES networks(id) ON DELETE CASCADE,
    machine_id TEXT NOT NULL REFERENCES machines(id) ON DELETE CASCADE,
    ip_address TEXT NOT NULL,
    mac_address TEXT NOT NULL,
    hostname TEXT NOT NULL,
    allocated_at TIMESTAMPTZ NOT NULL,
    released_at TIMESTAMPTZ NULL,
    UNIQUE(network_id, ip_address)
);
```

These tables are created by the migration system regardless of provider mode. When the external IPAM provider is active, the tables remain empty. This avoids conditional migration logic.

### Workflow Integration

Providers integrate into the existing provisioning and commissioning workflows at defined points:

**Provisioning workflow:**

1. Control plane resolves the provisioning network via `network.GetNetwork`.
2. Control plane allocates an IP via `ipam.Allocate`.
3. Control plane ensures a DNS record via `dns.Ensure` (when the external DNS provider is active).
4. Workflow assignment payload includes the allocated IP, subnet, gateway, and DNS.
5. Site agent registers a DHCP lease via `dhcp.AddLease`.
6. Site agent ensures a DNS record via `dns.Ensure` (when the builtin DNS provider is active).
7. Site agent renders iPXE and autoinstall with the allocated network context.
8. Machine boots, installs, reports completion.
9. Site agent removes the DHCP lease via `dhcp.RemoveLease`.
10. Control plane records the final state.

**Commissioning workflow:**

1. Site agent boots the machine into a commissioning environment.
2. Site agent gathers hardware facts (interfaces, disks, CPU, memory).
3. Site agent runs hardware validation via `hwtest.RunSuite`.
4. Test results are attached to workflow events.
5. Control plane transitions the machine to `ready` or `failed` based on results.

**Machine allocation (optional layer):**

1. Operator requests N machines matching constraints via `allocation.Allocate`.
2. Provider returns matching machine IDs.
3. Operator triggers provisioning workflows against the returned machines.

### Provider Resolution at Startup

The control plane and site agent each resolve their providers at startup based on configuration and inject them through the existing constructor pattern:

```go
func buildProviders(cfg config.Config) (Providers, error) {
    var ipamProvider ipam.Provider
    switch cfg.IPAMProvider {
    case "builtin":
        ipamProvider = ipam.NewBuiltin(db)
    case "external":
        ipamProvider = ipam.NewExternal(cfg.IPAMExternalURL, cfg.IPAMExternalToken, httpClient)
    default:
        return Providers{}, fmt.Errorf("unknown IPAM provider: %s", cfg.IPAMProvider)
    }
    // same pattern for each capability
    return Providers{IPAM: ipamProvider, ...}, nil
}
```

This matches how `PowerCycler`, `BMCExecutor`, and `TaskRunner` are already injected into the site agent.

## Consequences

### Product positioning

- Sprout remains a lifecycle core. The builtin providers are scoped defaults, not a pivot toward becoming an infrastructure platform.
- Standalone deployments get a working provisioning stack without assembling external infrastructure first.
- Enterprise deployments configure external providers and Sprout stays an orchestrator.
- The comparison with MAAS and UnderStack remains accurate: Sprout is smaller and more modular, but now viable without external dependencies for basic provisioning.

### Architecture

- Six new interface boundaries are added to the codebase. Each must be tested independently for both builtin and external implementations.
- The provisioning workflow gains new steps (IP allocation, DHCP lease management, DNS records) that must handle failure and rollback.
- The builtin DHCP and DNS providers run embedded servers inside the site agent process, increasing its operational surface.
- New PostgreSQL tables are added for the builtin IPAM and network model. These tables exist but remain empty when external providers are active.

### Operational complexity

- The default configuration requires no changes. Operators who want the builtin behavior get it without additional setup beyond defining their provisioning networks.
- Each provider switch is independent. An operator can use builtin DHCP with external IPAM, or any other combination.
- Debugging requires knowing which provider is active. Provider selection should be logged at startup and visible through the health endpoint.

### Risks

- Builtin providers may accumulate feature requests that push them beyond provisioning scope. The scoping constraints described above must be enforced through review, not just documentation.
- External provider implementations depend on third-party API stability. Each external client should handle version differences and degrade gracefully.
- The DHCP builtin runs a network service inside the agent process. Misconfiguration (wrong interface, overlapping ranges) can disrupt provisioning networks. The builtin should validate its configuration at startup and refuse to serve if the configuration is invalid.

### Delivery sequence

The providers do not need to ship simultaneously. A reasonable order:

1. Provider interfaces and package structure (establishes the pattern).
2. Network model builtin and IPAM builtin (enables IP allocation).
3. DHCP builtin (completes the self-contained provisioning path).
4. Hardware testing builtin (improves commissioning).
5. DNS builtin (completes provisioning-domain name resolution).
6. Machine allocation builtin (enables constraint-based selection).
7. External provider implementations (enables enterprise integration).

Each step is independently useful and testable.
