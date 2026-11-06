# Move

Move is a Go and Next.js application with OIDC accounts and Temporal activity-import workflows. Manual FIT/GPX/TCX uploads retain their originals, decode into typed PostgreSQL/PostGIS recordings and expose saved owner-scoped summaries through list/basic detail screens.

Full-resolution observations are retained. Garmin/Strava ZIP history imports feed the same pipeline. Saved chart/lap/segment views feed the activity screens. Segment detail, comparison, race playback, owner-private leaderboards, earned achievements, cached previews and private heatmap tiles are described in the [surface contract](docs/specs/feature-surfaces.md). The [next work](docs/TODO.md) keeps implementation and rollout status distinct.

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
docker compose run --rm --no-deps devtools mise run maps:prepare
docker compose --profile app up -d
```

Open http://localhost:3001, choose sign in and submit any username. The local test issuer signs you in as Local Developer (developer@move.local). See [local sign-in](services/local-oidc/README.md) for issuer networking and optional external-provider settings.

Local services bind only to loopback:

| Service                  | Local address             |
| ------------------------ | ------------------------- |
| Application with sign-in | http://localhost:3001     |
| API                      | http://localhost:3020/api |
| PostgreSQL               | localhost:5432            |

PostgreSQL defaults to database move, user move and password move; POSTGRES_PASSWORD overrides the password. Open the UI on port 3001. Its API requests and sign-in use the same origin through the session proxy; the Next.js server is internal to Compose.

Run development tools through the mise tasks inside Docker. Stop with `docker compose --profile app down`; application data is kept. Repository capability and live deployment/replay status are separate.

The API, import worker and archive worker share the Air source watcher. Both worker roles rebuild and restart when Go sources change, using separate executable directories so concurrent rebuilds cannot overwrite a running worker. Compose command or environment changes still require recreating the affected services.

The initial database schema is maintained in place before launch. Pulling a changed schema does not upgrade an existing database, even when the migration command succeeds. Follow the [local database reset](docs/operations/local-development.md) before using that revision; retained uploads and archives stay on their persistent volumes.

Archive imports retain the original ZIP forever. PrepareArchive creates a temporary shared extraction, import workers read it through a read-only mount, and CleanupArchive removes it after the provider DAG settles. Both worker roles use /app/import-worker; ARCHIVE_WORKER=true selects preparation/cleanup. See the [ingestion contract](docs/specs/activity-ingestion.md#archive-acquisition-paging-and-recovery).

## Snapshot worker

The app profile includes Move's snapshot worker. Prepare its image using the Quickstart commands above. It uses Bike's pinned Chromium/styles and accepts explicit disconnected route parts, preserving gaps while showing all parts over the same detailed basemap. The import worker generates light/dark previews and the API serves saved images. Use the Heatmap page's rebuild after upgrading to generate previews for existing activities. `MAP_RENDERER_IMAGE`, `MAP_RENDERER_GRPC_ADDRESS` and `MAP_SERVICE_TOKEN` allow explicit compatible overrides. See the [worker contract](services/map-renderer/README.md); production configuration belongs to the companion Pulumi Move stack.

## Worker resource reporting

The ingestion, archive and preview workers share Temporal worker options that enable CPU and memory reporting through the SDK's sysinfo provider. Temporal Worker Resource Utilization uses these reports; an idle worker can report zero CPU, while “Missing Dependency” means reporting is unavailable. On Linux, the provider respects container cgroup limits. Preview and ingestion workers in the same process report the same container resources.

Reports travel with the SDK's default worker heartbeat, normally every 60 seconds. Deploy the updated worker image before checking the shared Temporal UI; a source change alone does not update Brevard's running workers. See [Temporal's host resource reporting documentation](https://docs.temporal.io/cloud/worker-health#enable-host-resource-reporting).
