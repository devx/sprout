# Architecture Overview

## Summary

Sprout is designed as a modular bare-metal lifecycle control plane with clear separation between central intent management and site-local execution.

The central control plane owns:

- inventory and lifecycle state
- workflow orchestration
- policy and authorization hooks
- audit and evidence context
- API contracts and operator intent

Site-local services own:

- hardware-facing execution
- boot and metadata delivery
- BMC interactions
- artifact retrieval and caching
- short-lived, local operational decisions needed to complete assigned work safely

## Architectural Goals

- keep the core small and understandable
- avoid forcing Kubernetes as a prerequisite for the first implementation
- preserve clean module boundaries around hardware-facing concerns
- make multi-site support possible without turning every site into a separate product
- support strong identity and transport security without overloading the domain model
- provide builtin infrastructure providers (DHCP, IPAM, DNS, network model, hardware testing, machine allocation) that work out of the box, while allowing each to be replaced by an external system through runtime configuration

## High-Level Topology

```mermaid
flowchart LR
  operator["Operators / CI / Automation"] --> api["Sprout API"]
  api --> inventory["Inventory + Lifecycle"]
  api --> workflow["Workflow Orchestrator"]
  api --> audit["Audit Service"]
  api --> bus["NATS JetStream"]
  api --> providers_cp["Providers: IPAM · Network Model · Allocation"]
  inventory --> db["PostgreSQL"]
  workflow --> db
  audit --> db
  providers_cp --> db

  workflow --> siteController["Site Execution Topics"]
  siteController --> agent["Site Agent"]
  agent --> netboot["Netboot Service"]
  agent --> metadata["Node Metadata Service"]
  agent --> bmc["BMC Driver"]
  agent --> runner["Task Runner"]
  agent --> providers_sa["Providers: DHCP · DNS · HW Test"]
  runner --> artifacts["Artifact Source / Cache"]
```

## Control-Plane Model

The public API is the source of operator intent. A request to commission, provision, or operate a machine creates or updates workflow state in the control plane. The workflow orchestrator then publishes work to the appropriate site boundary. Site agents report progress and results back into the central record.

This keeps the control plane authoritative for intent and history while allowing hardware-facing execution to happen close to the site.

## Site Model

A site is an execution boundary. It may represent:

- a rack or room
- a data center zone
- an edge location
- a lab or staging environment

Each site can host one or more agents and the services needed for provisioning traffic. The exact packaging can vary by deployment size, but the boundary remains the same: the control plane should not directly own every hardware transaction.

## Data and Messaging Model

- PostgreSQL is the system of record for durable state, including builtin IPAM and network model data.
- NATS JetStream is the asynchronous message bus for workflows and agent communication.
- OpenAPI defines the public HTTP contract.

This combination supports a clean split between durable intent and asynchronous work execution.

## Pluggable Infrastructure Providers

Six infrastructure capabilities are expressed as Go interfaces, each with a builtin and an external implementation. Runtime configuration determines which is active. The builtin is the default; configuring an external endpoint disables it.

| Capability | Location | Builtin Behavior | External Delegates To |
| --- | --- | --- | --- |
| DHCP | site agent | Embedded DHCP server scoped to provisioning VLANs | External DHCP management API |
| IPAM | control plane | PostgreSQL-backed subnet allocator | NetBox, Nautobot, phpIPAM |
| DNS | site agent (builtin) or control plane (external) | Embedded DNS responder for provisioning domain | External DNS API |
| Network model | control plane | DB-backed network, subnet, and VLAN definitions | External DCIM source of truth |
| Hardware testing | site agent | Built-in test runner for CPU, memory, disk, NIC | External test framework |
| Machine allocation | control plane | Tag and constraint matcher against inventory | External scheduler |

This model keeps the core small while making Sprout viable for standalone deployments. Teams with existing infrastructure systems configure external providers and Sprout stays an orchestrator. Teams without them get a working provisioning stack out of the box.

See [ADR-0006: Pluggable Infrastructure Providers](/docs/architecture/decisions/0006-pluggable-infrastructure-providers.md) for the full design rationale.

## Deployment Model

The initial target is a local and small-scale deployment model using container-friendly services and direct binaries. Kubernetes remains an optional later deployment topology, not a prerequisite for the first usable platform.

See [Deployment](/docs/architecture/deployment.md) for more detail.
