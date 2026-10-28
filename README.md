# Move

- Personal activity tracking; Go, Echo v5, Ent/pgx, Goose, OpenTelemetry and Next.js.
- Multiple services: Go in `cmd/<name>/`; C# in `services/<name>/`.
- [Progress](docs/TODO.md) · [Specs](docs/specs/README.md) · [Architecture](docs/specs/architecture.md).
- Base OIDC login is deployed; feature UI will be imported one screen at a time. Private archives stay outside Git.
- Production UI: `https://move.nibelheim.dev`; API: `/api`.
- Kubernetes owner: `pulumi-iac/services/applications/move`; separate test/production stacks.

## Local development

- Host edits source; Docker runs every mise task.
- Use `move-build-storage`; never mount Bike containers or volumes.
- Start from the host checkout:

```sh
docker compose run --rm --no-deps devtools mise run dev:up
```

- Go: Air rebuild/restart; UI: Next.js hot reload; both watch the mounted checkout.
- UI: `http://localhost:3021`; API: `http://localhost:3020/api`.
- PostgreSQL uses separate persistent storage; Compose injects `DATABASE_URL`.
- Local auth requires `OIDC_CLIENT_SECRET` and a URL-safe base64 `AUTH_COOKIE_SECRET` for 32 random bytes; pass them to devtools as environment variables.
- Stop without deleting data: `docker compose run --rm --no-deps devtools mise run dev:down`.
- Enter tooling: `docker compose run --rm --no-deps devtools bash`.
- Agent clones/checks stay under `/cache/worktrees/`; set `MOVE_WORKTREE` accordingly.
- Traces go to the existing collector; tail sampling belongs there.

## Delivery and checks

- Publish the draft before checks; run `mise run check` inside tooling.
- Focused units: `mise run test:go ./internal/api TestHealth`; `mise run test:ui Navigation`.
- CI: `mise run ci:check`; full unit suites remain CI-only.
- Images: `mise run image:api move-api:dev`; `mise run image:ui move-ui:dev`.
- Start the Move-only builder with `mise run builder:up`; its native cache limit is 10 GB.
- Image tasks target `MOVE_TARGET_PLATFORM` (default linux/amd64); set `BUILDX_BUILDER` when needed.
- Images contain the same executables used by Kubernetes migration/API/UI workloads.
- Stack `ericbutera/move/brevard-move` deploys the base at `https://move.nibelheim.dev`; see progress for verification limits.
