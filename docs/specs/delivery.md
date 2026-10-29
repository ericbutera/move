# Delivery

- Tasks: mise; no shell wrapper scripts.
- Local: Compose PostgreSQL, Goose migration, Air API, Next.js hot reload and a separate auth gateway.
- Source: host bind mount; caches/dependencies/output: Move-owned Docker storage.
- Containers inject environment settings; database startup fails naturally on connection errors.
- Release: pinned API/UI/gateway images; API image includes the migration executable.
- CI: Woodpecker; same strict lint, formatting, UI audit/types and meaningful happy-path units.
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
