# Data Model

## Core Entities

### Site

Represents an execution boundary such as a rack, room, data center zone, or edge location.

Suggested fields:

- `id`
- `name`
- `slug`
- `status`
- `labels`
- `agent_count`

### Machine

Represents a managed physical host.

Suggested fields:

- `id`
- `site_id`
- `hostname`
- `serial_number`
- `asset_tag`
- `architecture`
- `lifecycle_state`
- `power_state`
- `management_state`
- `labels`

### Interface

Represents a network interface discovered or attached to a machine.

Suggested fields:

- `id`
- `machine_id`
- `name`
- `mac_address`
- `ip_address`
- `pxe_enabled`
- `network_name`

### Disk

Represents storage relevant to commissioning and provisioning.

Suggested fields:

- `id`
- `machine_id`
- `name`
- `size_bytes`
- `model`
- `serial_number`
- `boot_candidate`

### BMC Endpoint

Represents the out-of-band management reference for a machine.

Suggested fields:

- `id`
- `machine_id`
- `address`
- `protocol`
- `credential_ref`
- `capabilities`

### Workflow Run

Represents an execution record for commissioning, provisioning, release, or Day 2 actions.

Suggested fields:

- `id`
- `machine_id`
- `site_id`
- `type`
- `status`
- `requested_by`
- `assigned_agent_id`
- `started_at`
- `completed_at`
- `result_summary`

### Audit Event

Represents a durable record of an important change or action.

Suggested fields:

- `id`
- `actor_type`
- `actor_id`
- `resource_type`
- `resource_id`
- `action`
- `timestamp`
- `outcome`
- `metadata`

### Network

Represents a network definition scoped to a site. Used by the builtin IPAM and DHCP providers to allocate IPs and serve provisioning leases. When the external network model provider is active, this table may remain empty.

Suggested fields:

- `id`
- `site_id`
- `name`
- `cidr`
- `gateway`
- `dns`
- `range_start`
- `range_end`
- `vlan_id`
- `purpose`

### IP Allocation

Represents a reserved IP address for a machine on a specific network. Managed by the builtin IPAM provider. When the external IPAM provider is active, this table remains empty.

Suggested fields:

- `id`
- `network_id`
- `machine_id`
- `ip_address`
- `mac_address`
- `hostname`
- `allocated_at`
- `released_at`

## Lifecycle Model

The exact state names may evolve, but the first release should center on a simple machine lifecycle:

- `discovered`
- `enlisted`
- `commissioning`
- `ready`
- `provisioning`
- `provisioned`
- `maintenance`
- `releasing`
- `failed`
- `retired`

## State Transition Principles

- transitions must be explicit
- invalid transitions should be rejected
- state changes should be auditable
- asynchronous work should update workflow state separately from operator intent

## Relationship Overview

```mermaid
erDiagram
  SITE ||--o{ MACHINE : contains
  SITE ||--o{ NETWORK : defines
  MACHINE ||--o{ INTERFACE : has
  MACHINE ||--o{ DISK : has
  MACHINE ||--|| BMC_ENDPOINT : uses
  MACHINE ||--o{ WORKFLOW_RUN : participates_in
  MACHINE ||--o{ AUDIT_EVENT : appears_in
  MACHINE ||--o{ IP_ALLOCATION : receives
  NETWORK ||--o{ IP_ALLOCATION : provides
  SITE ||--o{ WORKFLOW_RUN : scopes
```

## Modeling Rules

- secrets are referenced, not embedded
- vendor quirks belong in capabilities or adapter-specific metadata, not the common core schema
- machines and workflows should be representable without assuming a single provisioning backend
- audit data should preserve actor, action, target, and result
- network and IP allocation tables are always created by migrations but may remain empty when external providers are active
- provider-specific state should not leak into core domain entities
