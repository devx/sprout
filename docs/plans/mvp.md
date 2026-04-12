# Sprout MVP Plan

## Goal

Deliver a usable first vertical slice of Sprout that proves the control-plane, site-agent, and provisioning model without overextending the product surface.

## MVP Includes

- site registration
- machine inventory CRUD
- lifecycle state tracking
- workflow creation and status tracking
- audit records for major actions
- one functioning site-agent path
- one functioning provisioning path
- CLI-first operator workflows

## MVP Does Not Include

- a production-grade web UI
- broad hardware vendor parity
- a built-in secrets platform
- a full repository or patch-management suite
- expansive Day 2 automation

## MVP Workstreams

### 1. Platform Foundation

- repository scaffolding
- local development environment
- base service configuration
- PostgreSQL schema and migrations
- NATS messaging baseline

### 2. Core Domain

- site model
- machine model
- lifecycle state model
- workflow model
- audit model

### 3. Control Plane

- health and readiness endpoints
- machine and site API resources
- workflow endpoints
- authorization hooks and audit emission

### 4. Site Execution

- site-agent registration
- delegated workflow consumption
- status reporting
- one task execution path

### 5. Provisioning Path

- boot intent publication
- metadata delivery
- artifact retrieval
- install completion reporting

## MVP Exit Criteria

- an operator can register a site and see agent status
- an operator can create or import a machine
- an operator can trigger commissioning or provisioning through the API
- the site agent can execute and report the workflow
- audit records show who requested the action and what happened

## MVP Success Measures

- end-to-end demo from API request to installed host status
- all MVP resources documented in OpenAPI
- local lab environment can run the core workflow without Kubernetes
- failure states are visible, not hidden
