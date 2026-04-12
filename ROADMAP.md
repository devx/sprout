# Roadmap

## Current Focus

Sprout is in the foundation stage. The immediate goal is to turn the documented product and architecture baseline into a working control-plane skeleton with a stable API contract, local development environment, and the first end-to-end provisioning slice.

## Delivery Sequence

### Milestone 0: Foundation

- repository scaffolding and local developer workflow
- control-plane service skeletons
- OpenAPI-first API surface
- PostgreSQL migrations and base domain model
- NATS JetStream messaging baseline

### Milestone 1: Minimal Vertical Slice

- site registration
- machine inventory CRUD
- lifecycle state transitions
- workflow creation and status tracking
- audit trail for operator actions

### Milestone 2: Real Provisioning Path

- netboot service
- node metadata service
- site-agent driven provisioning
- artifact retrieval and caching
- successful install reporting back into inventory

### Milestone 3: Controlled Day 2 Operations

- safe reboot, reprovision, release, and maintenance actions
- remote execution adapter for approved tasks
- action history and evidence retention
- policy and approval hooks for sensitive operations

### Milestone 4: Security and Multi-Site Hardening

- stronger authorization and site scoping
- SPIFFE-compatible workload identity integration
- degraded-mode site behavior
- upgrade, recovery, and air-gap workflows

## Explicitly Deferred

These areas are intentionally not part of the near-term roadmap:

- building a full content or patch-management suite
- turning Sprout into an OpenStack distribution
- broad vendor-specific BMC feature parity in the first release
- fabric orchestration and full DCIM/IPAM replacement
- a web UI before the API and CLI are stable

## Success Criteria for the First Public Release

- a documented and testable control-plane API
- a working site-agent model
- one supported provisioning path from intent to installed host
- auditable operator actions
- a bounded and safe Day 2 surface
- a local development story that does not require Kubernetes

## Planning References

- [MVP Plan](/Users/victor.palma/projects/openCenter-cloud/openCenter-sprout/docs/plans/mvp.md)
- [Phases](/Users/victor.palma/projects/openCenter-cloud/openCenter-sprout/docs/plans/phases.md)
- [Risks](/Users/victor.palma/projects/openCenter-cloud/openCenter-sprout/docs/plans/risks.md)
