# Sprout Product Vision

## Vision

Sprout exists to give operators a clean, open, and business-friendly way to manage the lifecycle of bare-metal infrastructure without inheriting the licensing, coupling, or operational weight common in older platforms.

## Product Promise

Sprout should let an operator:

- discover or register physical infrastructure
- understand the current lifecycle state of each machine
- commission and provision hardware through auditable workflows
- execute a narrow set of safe Day 2 actions
- operate multiple sites without forcing every hardware-facing concern into a central control plane

## Target Users

- platform engineering teams operating dedicated hardware
- private cloud and edge infrastructure operators
- SRE and data-center teams who need API-driven hardware workflows
- organizations that need permissive licensing and self-hosted operation

## Core Product Principles

### 1. API First

Every major operator workflow should be accessible through a documented public API and reflected in a CLI-friendly model.

### 2. Small Core, Replaceable Edges

Inventory, lifecycle, workflow, audit, and policy belong in the core. Netboot, BMC control, metadata serving, and Day 2 execution belong behind interfaces and site-local modules. Infrastructure services (DHCP, IPAM, DNS, network model, hardware testing, machine allocation) ship as builtin providers that work out of the box but can each be replaced by an external system through runtime configuration.

### 3. Site-Local Execution

Hardware-facing services should run close to the hardware when possible. This reduces central complexity, limits blast radius, and improves survivability during site disruption or WAN loss.

### 4. Security as a Product Property

Human authentication, workload identity, secret handling, auditability, and safe operational controls are part of the product, not afterthoughts.

### 5. Business-Friendly Reuse

Sprout should stay compatible with permissive licensing goals and avoid deep dependence on stacks that force heavy architectural or legal tradeoffs.

## What Success Looks Like

Sprout is successful when a team can use it to:

- manage a fleet of physical machines through an API-first workflow
- delegate site execution safely through agents
- provision and repurpose hardware with clear lifecycle visibility
- run a complete provisioning stack (DHCP, IPAM, DNS, boot) out of the box without external dependencies
- integrate with existing identity, secret, network, and metadata systems when they exist
- adopt the platform without inheriting an unrelated monolithic stack

## Product Positioning

Sprout is not trying to be the biggest infrastructure platform in the room. It is trying to be the cleanest lifecycle core:

- simpler than an OpenStack-centered deployment model
- more cohesive than stitching together one-off boot and inventory tools
- more licensing-friendly than copyleft-heavy foundations

## First Release Intent

The first public release should prove the architectural model, not chase feature parity with every legacy platform. It should deliver:

- a stable control-plane API
- site registration and delegated execution
- inventory and lifecycle tracking
- one real provisioning path
- audited operator actions

## Long-Term Direction

Over time, Sprout should evolve into a trusted lifecycle platform with:

- multi-site support
- workload identity and strong internal trust boundaries
- controlled Day 2 operations
- integration hooks for metadata, secrets, and adjacent systems
- mature external provider implementations for enterprise IPAM, DHCP, DNS, and DCIM systems

The core discipline remains the same: do a few infrastructure lifecycle jobs well, and keep the rest modular.
