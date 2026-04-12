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

## In Scope for the MVP

- a documented HTTP API
- CLI-oriented workflows
- PostgreSQL-backed inventory, workflow, and audit state
- NATS-backed asynchronous workflow and agent messaging
- one supported provisioning path
- one supported site-agent execution path
- Redfish-first BMC abstraction planning, even if the initial supported matrix is narrow

## Explicitly Out of Scope

- a full content, repository, or patch-management platform
- broad hypervisor or VM lifecycle management
- full DCIM/IPAM replacement
- switch and network fabric orchestration
- full OpenStack service management
- broad vendor-specific feature parity in the first release
- a web UI before the API and CLI are stable

## Near-Term Optional Integrations

- OpenMetadata for metadata publishing and governance overlays
- SPIFFE-compatible workload identity for service-to-service trust
- external secrets managers such as Vault

## Scope Boundaries

Sprout is responsible for:

- lifecycle intent
- state tracking
- policy and audit context
- delegated execution orchestration

Sprout is not responsible for owning every adjacent system. It should integrate with external identity, secrets, metadata, and infrastructure systems through explicit boundaries instead of absorbing them into the core.
