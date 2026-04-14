# Sprout Use Cases

## 1. Register a New Site

An operator creates a site record and installs a site agent in that location. The site agent registers with the control plane and becomes eligible to receive work for its site.

Success outcome:

- the site appears in inventory
- the agent is trusted and visible
- future workflows can target that site

## 2. Adopt or Import Existing Hardware

An operator imports a machine record or accepts newly discovered hardware into managed inventory, attaching site, interface, and BMC context.

Success outcome:

- the machine has a canonical record
- the machine enters a valid lifecycle state
- operators can target it with workflows

## 3. Commission Hardware

An operator triggers a commissioning workflow to validate or refresh hardware facts before the machine is used for provisioning. The hardware testing provider runs CPU, memory, disk, and NIC validation during commissioning. If the provider is set to `disabled`, commissioning proceeds without hardware tests.

Success outcome:

- commissioning results are attached to the machine record
- hardware test outcomes are recorded in workflow events
- the lifecycle state changes appropriately
- failures are visible and auditable

## 4. Provision an Operating System

An operator selects a machine, image, and provisioning profile. The control plane allocates an IP from the IPAM provider, the site agent registers a DHCP lease and DNS record through the respective providers, and the site agent drives installation through completion.

Success outcome:

- the machine receives an IP allocation on the provisioning network
- the DHCP provider serves the correct PXE options for the machine's MAC
- the machine boots through the approved provisioning path
- status is visible throughout the workflow
- success or failure is recorded in workflow and audit history
- DHCP lease is cleaned up after provisioning completes

## 5. Perform a Safe Day 2 Action

An operator performs a bounded action such as reboot, release, reprovision, or maintenance preparation.

Success outcome:

- authorization is enforced
- the action is attributed and auditable
- status and evidence are retained

## 6. Operate Across Multiple Sites

An operator uses one control plane to manage multiple sites while allowing site-local services to handle hardware-facing concerns.

Success outcome:

- site boundaries remain clear
- central state remains consistent
- site disruption does not require unsafe fallback behavior

## 7. Integrate with Existing Enterprise Systems

An operator connects Sprout to existing identity, secrets, infrastructure, or metadata systems rather than replacing them. Each infrastructure capability (DHCP, IPAM, DNS, network model, hardware testing, machine allocation) can be independently switched from builtin to external through runtime configuration.

Success outcome:

- human users authenticate through the existing IdP
- credentials remain in external secret stores
- selected metadata can be exported to external governance tools
- infrastructure providers defer to external systems when configured
- builtin providers remain inert when external providers are active

## 8. Allocate Machines by Constraints

An operator requests a set of machines matching specific constraints (architecture, labels, minimum hardware specs, site) through the allocation provider. The builtin provider matches against inventory in `ready` state. An external provider can delegate to a scheduler with rack-aware or power-budget-aware placement logic.

Success outcome:

- matching machines are identified and returned
- the operator can trigger provisioning workflows against the allocated machines
- allocation respects concurrent requests without double-booking
