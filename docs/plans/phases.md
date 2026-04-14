# Sprout Delivery Phases

## Phase 0: Foundation and Contract Freeze

Objective:

- establish domain model, repo shape, API contracts, and local development flow

Key outputs:

- lifecycle model
- API baseline
- repo conventions
- core service skeletons

## Phase 1: Minimal Vertical Slice

Objective:

- let an operator define a host, trigger a workflow, and observe the result through the real control plane

Key outputs:

- inventory CRUD
- lifecycle transitions
- workflow runtime
- audit trail

## Phase 2: Discovery and Site Execution

Objective:

- introduce site-local execution and host fact ingestion

Key outputs:

- site-agent protocol
- discovery ingestion
- hardware facts model
- adopt or accept host workflows

## Phase 3: Provisioning Pipeline

Objective:

- make Day 0 and Day 1 provisioning real

Key outputs:

- netboot service
- metadata service
- artifact path
- installed-state reporting

## Phase 3.5: Pluggable Infrastructure Providers

Objective:

- make Sprout self-contained for standalone deployments while allowing enterprise integration

Key outputs:

- provider interface definitions for DHCP, IPAM, DNS, network model, hardware testing, and machine allocation
- builtin IPAM and network model providers backed by PostgreSQL
- builtin DHCP provider embedded in the site agent
- builtin DNS provider for provisioning-domain records
- builtin hardware testing provider for commissioning validation
- builtin machine allocation provider for constraint-based selection
- runtime configuration to switch each provider between builtin and external
- external provider REST client stubs

## Phase 4: BMC and Imaging

Objective:

- add out-of-band control and alternative imaging paths

Key outputs:

- BMC abstraction
- Redfish-first driver support
- virtual media support where available
- operator-visible power and boot actions

## Phase 5: Day 2 Operations

Objective:

- add a bounded operational surface beyond provisioning

Key outputs:

- approved Day 2 actions
- operation history
- remote execution adapter
- evidence retention

## Phase 6: Security, Identity, and Compliance

Objective:

- harden the platform for more serious production use

Key outputs:

- stronger RBAC and site scoping
- external secrets integration
- improved audit model
- SPIFFE-compatible workload identity integration

## Phase 7: Multi-Site, HA, and Air-Gap

Objective:

- prove the platform can survive larger and less friendly environments

Key outputs:

- HA patterns
- disconnected-site behavior
- artifact pre-seeding
- upgrade and recovery guidance

## Phase 8: Integrations and Production Readiness

Objective:

- make the product easier to adopt and integrate

Key outputs:

- mature external provider implementations for NetBox, Nautobot, Kea, PowerDNS, and other enterprise systems
- integration adapters
- migration guidance
- installer improvements
- stronger operator documentation
