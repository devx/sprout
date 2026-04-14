# Architecture Components

## Core Components

| Component | Responsibility | Notes |
| --- | --- | --- |
| `sprout-api` | Public HTTP API for sites, machines, networks, workflows, and actions | API-first entrypoint for operators, automation, and the CLI |
| Inventory service | Owns machine, site, and lifecycle records | Backed by PostgreSQL |
| Workflow orchestrator | Creates, schedules, and tracks workflow runs | Publishes work to site boundaries through NATS |
| Audit service | Records important operator and system events | Security and compliance feature, not an afterthought |
| Authorization hooks | Evaluates policy for sensitive actions | Human identity comes from external IdP |
| IPAM provider | Allocates and releases IPs for provisioning networks | Builtin (PostgreSQL) or external (NetBox, Nautobot) |
| Network model provider | Source of truth for network, subnet, and VLAN definitions | Builtin (PostgreSQL) or external (DCIM) |
| Machine allocation provider | Matches machine requests to available inventory by constraints | Builtin (tag/constraint matcher) or external (scheduler) |

## Site-Local Components

| Component | Responsibility | Notes |
| --- | --- | --- |
| Site agent | Receives delegated work and reports status | Trust boundary between central intent and local execution |
| DHCP provider | Serves DHCP for provisioning interfaces | Builtin (embedded server scoped to provisioning VLANs) or external (Kea, ISC API) |
| DNS provider | Manages provisioning-domain DNS records | Builtin (embedded responder) or external (PowerDNS, Route53) |
| Hardware testing provider | Validates hardware during commissioning | Builtin (CPU, memory, disk, NIC tests) or external (test framework) or disabled |
| Netboot service | Serves iPXE, TFTP, and HTTP artifacts as needed | Uses allocated IPs and DHCP leases from the provider layer |
| Node metadata service | Serves per-host bootstrap metadata | Supports provisioning workflows and first-boot context |
| BMC driver service | Encapsulates Redfish-first power and media operations | IPMI fallback only where needed |
| Task runner | Executes provisioning and Day 2 tasks | Should remain explicit and auditable |
| Artifact cache | Reduces repeated large downloads at the site edge | Important for bandwidth and air-gap scenarios |

## External Systems

| System | Role |
| --- | --- |
| OIDC identity provider | Human authentication |
| Secrets manager | BMC credentials, signing keys, service secrets |
| OpenMetadata | Optional metadata and governance sink |
| Object storage or artifact registry | Boot images, workflow artifacts, task packages |
| External IPAM (NetBox, Nautobot, phpIPAM) | Optional replacement for builtin IP allocation |
| External DHCP (Kea, ISC) | Optional replacement for builtin provisioning DHCP |
| External DNS (PowerDNS, Route53) | Optional replacement for builtin provisioning DNS |
| External DCIM | Optional replacement for builtin network model |

## Packaging Principles

- The control plane should stay small and self-explanatory.
- Site-local modules should be independently deployable where practical.
- Vendor-specific logic should stay behind adapter interfaces.
- Optional integrations must remain optional.

## Component Boundaries

### What belongs in the core

- domain models
- public API resources
- lifecycle state transitions
- workflow scheduling and status
- audit context
- provider interface definitions and resolution logic
- builtin IPAM, network model, and allocation implementations (PostgreSQL-backed)

### What belongs behind adapters or agents

- Redfish and IPMI quirks
- boot service implementation details
- artifact download mechanics
- script or task execution environments
- metadata formatting specific to provisioning paths
- builtin DHCP, DNS, and hardware testing implementations (site-agent-local)
- external provider REST clients for all six capability boundaries

## Interface Expectations

- public HTTP interfaces are described in OpenAPI
- asynchronous control-plane to site-agent work uses explicit message subjects and payload schemas
- audit and workflow status updates must be attributable and time-ordered

## Anti-Goals

These patterns should be avoided:

- direct hardware operations from the public API process
- central services storing long-lived secrets as first-class domain state
- vendor-specific fields leaking into every core resource
- hidden coupling between workflow logic and a specific deployment platform
