# Delivery

- Tasks: mise; no shell wrapper scripts. Host-facing compose:up/compose:down tasks only invoke the installed Docker CLI; all preparation, dependency installation, builds and application processes run in Move containers.
- Local: compose:up prepares Move build storage and starts PostgreSQL, Goose migration, Air API, Next.js hot reload, the auth gateway, Temporal and import-worker, with imports enabled. compose:down stops the stack while preserving PostgreSQL, uploads and Temporal volumes. Strava activity intake uses its own opt-in worker and requires configured strava-integration credentials.
- Source: host bind mount; caches/dependencies/output: Move-owned Docker storage.
- Containers inject environment settings; database startup fails naturally on connection errors.
- Release: pinned API/UI/gateway images; API image includes the migration executable.
- CI: Woodpecker; same strict lint, formatting, UI audit/types and meaningful happy-path units. Tests use mocked repositories/clients and never connect to PostgreSQL; CI provisions no database. SQL query and locking behavior has no automated database coverage.
- Kubernetes: external deployment configuration; independent test/production stacks, namespaces and database URLs.
- UI origin: `SITE_URL`; API: same origin under `/api`.
- Set test/production hosts explicitly outside public source; never embed deployment repository or stack identities.
- Release inputs: immutable image digests, source revision and encrypted database URL.
- Order: migration Job -> API readiness -> UI readiness -> gateway readiness -> Ingress.
- Shared services supply ingress, TLS, DNS routing and the tail-sampling telemetry collector.
- Move deployment is authorized after login validation; merging remains a separate action.

- API probes: readiness `/api/ready` checks PostgreSQL; liveness `/api/health` checks the process.
- UI probes: readiness `/ready` checks the upstream API; liveness `/health` checks the Next.js process.
- Startup probes allow initialization before liveness enforcement.

- Gateway probes: readiness `/ready`, liveness `/ping`; all browser ingress passes through the gateway.
- PR readiness: keep the PR in draft while any current-head CI check is pending or failing. Verify successful checks before marking or describing it as ready for review; report local results separately.

## Main releases

- Successful main checks publish API, UI and auth-gateway images before deployment; each image is tagged with the same source revision and handed off by its exact build-reported digest. PRs run checks only; manual releases are restricted to main.
- Managed CI secrets supply the external builder, image repositories, deployment repository and stack. Keep these identities out of public source. The infrastructure task refreshes production configuration before changing only release images/revision.
- Compile the infrastructure program separately from application images and retain it on persistent CI storage. Reuse it across fresh checkouts until IaC build inputs or the Go toolchain/target change; registry pruning must never own it.
