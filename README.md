# Move

Move is a Go and Next.js application with OIDC accounts and Temporal activity-import workflows. Manual FIT/GPX/TCX uploads retain their originals, decode into typed PostgreSQL/PostGIS recordings and expose saved owner-scoped summaries through list/basic detail screens.

Full-resolution observations are retained. Garmin/Strava ZIP history imports feed the same pipeline. GPS/elevation quality rules and map/chart/segment/heatmap/training outputs remain unfinished; see the [next work](docs/TODO.md).

## Documentation

| Question | Source of truth |
| --- | --- |
| What works, and where are policy decisions made? | [Activity ingestion contract](docs/specs/activity-ingestion.md) |
| Which functions transform inputs, and how do counts change? | [Activity data lineage](docs/activity-data-lineage.md) |
| Which tables/keys hold each granularity, and what repeats? | [PostgreSQL/PostGIS storage](docs/database.md) |
| What should happen next? | [Unfinished work](docs/TODO.md) |
| What is covered by unit tests and optional database checks? | [Activity test map](docs/testing/activity-summary.md) |
| What did the historical exports reveal? | [Dated history inspection](docs/reviews/activity-history-import.md) |
| How does session proxying work? | [Authentication proxy](services/auth-proxy/README.md) |

## Quickstart

Configure the OIDC issuer, audience and auth-proxy credentials, then start the local stack:

```sh
docker volume create move-build-storage
docker compose run --rm --no-deps devtools mise run dev:prepare
docker compose --profile app up -d
```

Open http://localhost:3021. Run development tools through the mise tasks inside Docker. Stop with `docker compose --profile app down`; application data is kept. Repository capability and live deployment/replay status are separate.
