# Sprout Product Scope

## In Scope for the Initial Product

- site management and agent registration
- machine inventory and lifecycle state
- commissioning and provisioning workflows
- boot and node metadata services
- artifact retrieval and caching needed for provisioning
- audited operator actions
- a limited Day 2 operations surface
- external identity integration for human users
- external secrets integration for sensitive credentials
- pluggable infrastructure providers for DHCP, IPAM, DNS, network modeling, hardware testing, and machine allocation, each with a builtin default and an external option

## In Scope for the MVP

- a documented HTTP API
- CLI-oriented workflows
- PostgreSQL-backed inventory, workflow, and audit state
- NATS-backed asynchronous workflow and agent messaging
- one supported provisioning path
- one supported site-agent execution path
- Redfish-first BMC abstraction planning, even if the initial supported matrix is narrow
- builtin IPAM and network model providers backed by PostgreSQL
- builtin DHCP and DNS providers embedded in the site agent for provisioning networks
- builtin hardware testing provider for commissioning validation
- builtin machine allocation provider for constraint-based selection

## Explicitly Out of Scope

- a full content, repository, or patch-management platform
- broad hypervisor or VM lifecycle management
- estate-wide DHCP, DNS, or IPAM authority (builtin providers are scoped to provisioning concerns only)
- switch and network fabric orchestration
- full OpenStack service management
- broad vendor-specific feature parity in the first release
- a web UI before the API and CLI are stable

## Near-Term Optional Integrations

- OpenMetadata for metadata publishing and governance overlays
- SPIFFE-compatible workload identity for service-to-service trust
- external secrets managers such as Vault
- external IPAM systems such as NetBox, Nautobot, or phpIPAM
- external DHCP management APIs such as Kea or ISC
- external DNS APIs such as PowerDNS or Route53

## Scope Boundaries

Sprout is responsible for:

- lifecycle intent
- state tracking
- policy and audit context
- delegated execution orchestration
- provisioning-scoped infrastructure services (DHCP, IPAM, DNS) when no external system is configured

Sprout is not responsible for owning every adjacent system. When external infrastructure systems exist, Sprout defers to them through explicit provider configuration. The builtin providers are scoped defaults for standalone deployments, not a pivot toward becoming a general-purpose infrastructure platform.
