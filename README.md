# Move

Move is a Go and Next.js application with OIDC accounts and Temporal activity-import workflows. Manual FIT/GPX/TCX uploads retain their originals, decode into typed PostgreSQL/PostGIS recordings and expose saved owner-scoped summaries through list/basic detail screens.

Full-resolution observations are retained. Garmin/Strava ZIP history imports feed the same pipeline. GPS/elevation quality rules and map/chart/segment/heatmap/training outputs remain unfinished; see the [next work](docs/TODO.md).

## Documentation

| Question | Source of truth |
| --- | --- |
| What works, where is data saved, and which stages come next? | [Activity ingestion contract](docs/specs/activity-ingestion.md) |
| What should happen next? | [Unfinished work](docs/TODO.md) |
| What is covered by unit tests and optional database checks? | [Activity test map](docs/testing/activity-summary.md) |
| What did the historical exports reveal? | [Dated history inspection](docs/reviews/activity-history-import.md) |
| How does session proxying work? | [Authentication proxy](services/auth-proxy/README.md) |

## Quickstart

The local stack includes a test OIDC provider and development client/session settings. No external account or credentials are required:

```sh
docker volume create move-build-storage
docker compose run --rm --no-deps devtools mise run dev:prepare
docker compose --profile app up -d
```

Open http://localhost:3021, choose sign in and submit any username. The local test issuer signs you in as Local Developer (developer@move.local). See [local sign-in](services/local-oidc/README.md) for issuer networking and optional external-provider settings.

Local services bind only to loopback:

| Service                      | Local address             |
| ---------------------------- | ------------------------- |
| Application with sign-in     | http://localhost:3021     |
| Direct UI development server | http://localhost:3000     |
| API                          | http://localhost:3020/api |
| PostgreSQL                   | localhost:5432            |

PostgreSQL defaults to database move, user move and password move; POSTGRES_PASSWORD overrides the password. Use port 3021 for browser sessions and port 3000 for direct UI debugging.

Run development tools through the mise tasks inside Docker. Stop with `docker compose --profile app down`; application data is kept. Repository capability and live deployment/replay status are separate.

Archive imports retain the original ZIP forever. PrepareArchive creates a temporary shared extraction, import workers read it through a read-only mount, and CleanupArchive removes it after the provider DAG settles. Both worker roles use /app/import-worker; ARCHIVE_WORKER=true selects preparation/cleanup. See the [ingestion contract](docs/specs/activity-ingestion.md#archive-acquisition-paging-and-recovery).
