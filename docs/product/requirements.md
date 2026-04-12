# Sprout Product Requirements

## Functional Requirements

### Inventory and Lifecycle

- The platform must manage machine records, site records, and lifecycle state.
- The platform must track key hardware facts such as identifiers, interfaces, disks, and BMC references.
- The platform must expose lifecycle transitions through a public API.

### Site and Agent Model

- The platform must support one or more sites.
- The platform must support delegated site-local execution through a site agent.
- The platform must allow site agents to register and report execution status back to the control plane.

### Provisioning

- The platform must support commissioning and provisioning workflows.
- The platform must support a boot and metadata path suitable for Day 0 and Day 1 operations.
- The platform must track provisioning workflow state and outcomes.

### Day 2 Operations

- The platform must expose a narrow set of approved operational actions such as reboot, reprovision, release, and maintenance-oriented tasks.
- The platform must retain action history and operator attribution for sensitive actions.

### Audit and Policy

- The platform must record auditable events for critical user and system actions.
- The platform must support role-aware authorization boundaries.
- The platform must integrate with external identity providers for human users.

### Integration Boundaries

- The platform must integrate with external secrets management instead of storing long-lived secrets directly in the core model.
- The platform should support workload identity and mTLS for services and site agents.
- The platform may publish selected metadata to external systems such as OpenMetadata, but those systems must remain optional.

## Non-Functional Requirements

| Area | Requirement |
| --- | --- |
| Licensing | Core project and primary implementation path should remain Apache-2.0 friendly. |
| Operability | The first developer and operator experience should work without requiring Kubernetes. |
| Architecture | Core services should be modular, explicit, and replaceable at the edges. |
| Reliability | Site disruption should not corrupt central state; control-plane unavailability should not force unsafe hardware behavior. |
| Security | Identity, secrets boundaries, auditability, and transport protection must be designed in from the start. |
| Extensibility | Hardware protocols and execution mechanisms must sit behind clean interfaces. |
| Observability | Workflow state, audit events, and service health must be inspectable through logs, metrics, and API-visible status. |

## Technical Requirements

- Go is the default implementation language for the core platform.
- PostgreSQL is the source of truth for inventory, workflow, and audit state.
- NATS JetStream is the preferred asynchronous messaging layer.
- OpenAPI is the source of truth for the public HTTP API.

## Success Criteria for MVP

- An operator can register a site.
- An operator can create or import a machine record.
- A workflow can move a machine through a basic lifecycle path.
- A site agent can receive and report work.
- The system records auditable workflow and action history.

## Constraints

- The product must remain focused on bare-metal lifecycle, not general infrastructure sprawl.
- The first release should not depend on a web UI.
- The project should avoid copying external schemas or tight runtime dependencies from legacy platforms unless there is a clear modular boundary.
