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

## High-Level Topology

```mermaid
flowchart LR
  operator["Operators / CI / Automation"] --> api["Sprout API"]
  api --> inventory["Inventory + Lifecycle"]
  api --> workflow["Workflow Orchestrator"]
  api --> audit["Audit Service"]
  api --> bus["NATS JetStream"]
  inventory --> db["PostgreSQL"]
  workflow --> db
  audit --> db

  workflow --> siteController["Site Execution Topics"]
  siteController --> agent["Site Agent"]
  agent --> netboot["Netboot Service"]
  agent --> metadata["Node Metadata Service"]
  agent --> bmc["BMC Driver"]
  agent --> runner["Task Runner"]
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

- PostgreSQL is the system of record for durable state.
- NATS JetStream is the asynchronous message bus for workflows and agent communication.
- OpenAPI defines the public HTTP contract.

This combination supports a clean split between durable intent and asynchronous work execution.

## Deployment Model

The initial target is a local and small-scale deployment model using container-friendly services and direct binaries. Kubernetes remains an optional later deployment topology, not a prerequisite for the first usable platform.

See [Deployment](/Users/victor.palma/projects/openCenter-cloud/openCenter-sprout/docs/architecture/deployment.md) for more detail.
