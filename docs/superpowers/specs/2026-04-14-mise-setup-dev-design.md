# Design: `mise setup-dev` Local Development Environment Bootstrap

## Summary

Add a `mise setup-dev` target that prepares a usable local Sprout development environment end to end and exits with the API and site agent still running.

The target should:

- provision local prerequisites already managed by the repo
- initialize application-side state required for normal CLI and agent workflows
- persist the resulting local token and site ID into `.env`
- be safe to re-run without duplicating resources or spawning conflicting processes

## Context

The repository already has partial local-development building blocks:

- `.mise.toml` defines tool versions and a small set of tasks
- `make bootstrap` downloads Go modules and creates `.env`
- `make dev-up` starts PostgreSQL, NATS, and Keycloak
- `.env.example` contains all required runtime environment variables
- the CLI can create and list sites through the API

Today, a developer still has to manually:

1. copy `.env.example` to `.env`
2. start local dependencies
3. mint an OIDC token from Keycloak
4. start the API
5. create a site
6. write `SPROUT_SITE_ID` into `.env`
7. start the site agent

That is too much ceremony for a normal local iteration loop.

## Goals

- Provide a single local bootstrap entrypoint: `mise setup-dev`
- Leave `sprout-api` and `sprout-site-agent` running after setup completes
- Ensure `.env` contains a valid `SPROUT_API_TOKEN` and `SPROUT_SITE_ID`
- Reuse an existing local site when present instead of creating duplicates
- Avoid starting duplicate API or agent processes on repeated runs
- Keep the implementation understandable and maintainable

## Non-Goals

- Running the API and agent inside Docker
- Full production-style process supervision
- Managing remote environments
- Seeding machines, images, artifacts, or profiles
- Replacing the current `Makefile`

## Recommended Approach

Use `mise` as the user-facing entrypoint, but put the orchestration logic in a checked-in shell script.

### Why this approach

- `.mise.toml` stays readable and focused on task definitions
- complex bootstrap logic is easier to test and maintain in a dedicated script
- process management, health checks, token minting, and `.env` mutation are easier to express with normal shell control flow
- future companion tasks such as `dev-stop` and `dev-status` can share the same helper conventions

## User Experience

The main developer flow becomes:

```bash
mise setup-dev
```

Expected result:

- local dependencies are running
- `sprout-api` is listening on `http://localhost:8080`
- `sprout-site-agent` is listening on `http://localhost:8081`
- `.env` contains a valid `SPROUT_API_TOKEN`
- `.env` contains a valid `SPROUT_SITE_ID`
- the command prints where logs and PID files live

After setup, the developer can immediately run commands such as:

```bash
mise x -- go run ./cmd/sprout-cli sites list
mise x -- go run ./cmd/sprout-cli sites health "$(grep '^SPROUT_SITE_ID=' .env | cut -d= -f2-)"
```

If a developer wants to run the API or agent manually in the foreground for debugging, they should first stop the repo-managed background processes with `mise dev-stop`.

## Design Details

### 1. Task Layout

Add these `mise` tasks:

- `setup-dev`: full bootstrap and start sequence
- `dev-stop`: stop locally managed API and agent processes
- `dev-status`: report dependency health, process health, and key local state

`setup-dev` should call a checked-in script rather than embedding the logic inline.

### 2. Script Location

Add a script at:

`scripts/setup-dev.sh`

The script is the source of truth for local bootstrap orchestration.

### 3. Local State Directory

Store generated local runtime artifacts under:

`./.local/dev/`

Contents:

- `sprout-api.pid`
- `sprout-site-agent.pid`
- `sprout-api.log`
- `sprout-site-agent.log`

This directory should be gitignored.

### 4. Bootstrap Sequence

`scripts/setup-dev.sh` should perform these steps in order:

1. Ensure `.env` exists, copying from `.env.example` if needed
2. Run `go mod download`
3. Start `postgres`, `nats`, and `keycloak` with Docker Compose
4. Wait for dependency readiness:
   - PostgreSQL healthy through Compose health status
   - Keycloak reachable on `http://localhost:8082/realms/sprout/.well-known/openid-configuration`
   - NATS TCP port reachable on `localhost:4222`
5. Obtain a local OIDC access token from Keycloak using the seeded `admin` user and public `sprout-api` client
6. Persist `SPROUT_API_TOKEN` into `.env`
7. Start `sprout-api` in the background if not already healthy
8. Wait for `http://localhost:8080/healthz`
9. Use the CLI to list sites and reuse the default local site if present
10. If the default local site does not exist, create it
11. Persist the resulting `SPROUT_SITE_ID` into `.env`
12. Start `sprout-site-agent` in the background if not already healthy
13. Wait for `http://localhost:8081/healthz`
14. Print a short success summary

### 5. Default Local Site Convention

Use a stable default site:

- name: `Lab A`
- slug: `lab-a`

If multiple sites exist, the script should specifically look for slug `lab-a` and reuse it. It should not guess across arbitrary sites.

### 6. Process Management

The script should manage only repo-local API and agent processes.

Rules:

- If the health endpoint is already up, do not start another instance
- If a PID file exists but the process is gone, replace the stale PID file
- When starting a process, redirect output to its log file and save its PID
- If startup fails, surface the relevant log path before exiting

The process launch commands should use the repo-local environment file:

- API: `go run ./cmd/sprout-api`
- Agent: `go run ./cmd/sprout-site-agent`

### 7. `.env` Mutation Strategy

The script should update only the keys it owns:

- `SPROUT_API_TOKEN`
- `SPROUT_SITE_ID`

Behavior:

- replace the value if the key already exists
- append the key if it does not exist
- preserve all unrelated environment settings

This should be implemented with predictable shell text replacement, not ad hoc manual instructions to the developer.

### 8. Token Acquisition

Acquire the token directly from local Keycloak using password grant against the seeded realm:

- realm base: `http://localhost:8082/realms/sprout`
- client id: `sprout-api`
- username: `admin`
- password: `admin`

The script should parse the returned JSON and persist `access_token`.

### 9. Idempotency Rules

Repeated `mise setup-dev` runs must be safe.

Safe re-run behavior:

- dependencies stay up or are started if missing
- token is refreshed and rewritten
- site is reused if already present
- API and agent are reused if already healthy
- stale PID files are cleaned up

### 10. Failure Handling

The script should fail fast with targeted messages.

Examples:

- Docker unavailable or Compose startup failure
- Keycloak not becoming ready
- token request failure
- API failing health check after launch
- site creation or lookup failure
- agent failing health check after launch

Each failure should point to the most relevant log or endpoint.

## Files Expected To Change During Implementation

- `.mise.toml`
- `.gitignore`
- `README.md`
- `scripts/setup-dev.sh`

The documentation update in `README.md` should replace the current multi-step manual bootstrap with the new `mise setup-dev` flow while still mentioning:

- `mise x -- go run ...` for commands that rely on `.env`
- `mise dev-stop` before manual foreground API or agent debugging
- the lower-level commands for troubleshooting when needed

## Verification Plan

Implementation will be considered complete when all of the following are true:

1. `mise setup-dev` succeeds in a clean local checkout with Docker available
2. `.env` contains non-empty `SPROUT_API_TOKEN` and `SPROUT_SITE_ID`
3. `curl http://localhost:8080/healthz` succeeds
4. `curl http://localhost:8081/healthz` succeeds
5. `mise x -- go run ./cmd/sprout-cli sites list` succeeds using the persisted token
6. A second `mise setup-dev` run completes without creating duplicate local processes or duplicate `lab-a` sites

## Trade-Offs

### Chosen

Dedicated script plus thin `mise` task.

Pros:

- clearer ownership of bootstrap logic
- easier future extension
- easier debugging when startup fails

Cons:

- one more checked-in script to maintain

### Rejected

Inline `.mise.toml` only.

Rejected because the required orchestration is too stateful and error-prone for a long embedded shell string.

### Rejected

Dockerize the API and agent as part of local bootstrap.

Rejected because it weakens the normal local Go development loop and adds friction when iterating on runtime code.

## Open Implementation Notes

- `dev-stop` should stop only the repo-managed API and agent processes, not Docker dependencies
- `dev-status` should report PID presence, process liveness, and health endpoint results
- the implementation should prefer `curl`, `jq`, and standard POSIX shell techniques already compatible with the repo toolchain
