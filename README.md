# Move

Move is a Go and Next.js application with OIDC accounts and Temporal workflows for activity imports.

[Activity ingestion](docs/specs/activity-ingestion.md) · [Activity data lineage](docs/activity-data-lineage.md) · [Current scope](docs/TODO.md) · [Database](docs/database.md) · [Authentication proxy](services/auth-proxy/README.md)

## Quickstart

Configure the OIDC issuer, audience and auth-proxy credentials, then start the local stack:

```sh
docker volume create move-build-storage
docker compose run --rm --no-deps devtools mise run dev:prepare
docker compose --profile app up -d
```

Open http://localhost:3021. Run development tools through the mise tasks inside Docker. Stop with `docker compose --profile app down`; application data is kept.
