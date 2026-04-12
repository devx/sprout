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

An operator triggers a commissioning workflow to validate or refresh hardware facts before the machine is used for provisioning.

Success outcome:

- commissioning results are attached to the machine record
- the lifecycle state changes appropriately
- failures are visible and auditable

## 4. Provision an Operating System

An operator selects a machine, image, and provisioning profile. Sprout publishes intent, site-local services expose boot and metadata, and the site agent drives installation through completion.

Success outcome:

- the machine boots through the approved provisioning path
- status is visible throughout the workflow
- success or failure is recorded in workflow and audit history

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

An operator connects Sprout to existing identity, secrets, or metadata systems rather than replacing them.

Success outcome:

- human users authenticate through the existing IdP
- credentials remain in external secret stores
- selected metadata can be exported to external governance tools
