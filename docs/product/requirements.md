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
- The platform must allocate and manage IP addresses for provisioning networks, either through a builtin IPAM provider or by delegating to an external system.
- The platform must manage DHCP leases for provisioning interfaces, either through a builtin DHCP provider in the site agent or by delegating to an external DHCP management API.
- The platform must manage provisioning-domain DNS records, either through a builtin DNS provider or by delegating to an external DNS API.
- The platform must support hardware validation during commissioning through a builtin test runner or an external test framework.
- The platform must support constraint-based machine allocation (architecture, labels, hardware minimums) through a builtin matcher or an external scheduler.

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
- Infrastructure capabilities (DHCP, IPAM, DNS, network model, hardware testing, machine allocation) must be expressed as provider interfaces with builtin and external implementations, switchable through runtime configuration.

## Non-Functional Requirements

| Area | Requirement |
| --- | --- |
| Licensing | Core project and primary implementation path should remain Apache-2.0 friendly. |
| Operability | The first developer and operator experience should work without requiring Kubernetes. |
| Architecture | Core services should be modular, explicit, and replaceable at the edges. |
| Reliability | Site disruption should not corrupt central state; control-plane unavailability should not force unsafe hardware behavior. |
| Security | Identity, secrets boundaries, auditability, and transport protection must be designed in from the start. |
| Extensibility | Hardware protocols, execution mechanisms, and infrastructure services (DHCP, IPAM, DNS) must sit behind clean provider interfaces. |
| Observability | Workflow state, audit events, and service health must be inspectable through logs, metrics, and API-visible status. |

## Technical Requirements

- Go is the default implementation language for the core platform.
- PostgreSQL is the source of truth for inventory, workflow, and audit state.
- NATS JetStream is the preferred asynchronous messaging layer.
- OpenAPI is the source of truth for the public HTTP API.

## Success Criteria for MVP

- An operator can register a site.
- An operator can create or import a machine record.
- An operator can define a provisioning network and have IPs allocated automatically.
- A workflow can move a machine through a basic lifecycle path.
- A site agent can receive and report work.
- The system records auditable workflow and action history.
- All six infrastructure providers work in builtin mode without external dependencies.

## Constraints

- The product must remain focused on bare-metal lifecycle, not general infrastructure sprawl.
- The first release should not depend on a web UI.
- The project should avoid copying external schemas or tight runtime dependencies from legacy platforms unless there is a clear modular boundary.
