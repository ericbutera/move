# Strava Temporal workflows

- Current scope: workflow wiring only; all provider fetching and saving are disabled.
- Standalone [strava-integration](https://github.com/ericbutera/strava-integration) owns public callbacks, OAuth, tokens and quotas; this package is Move's [gRPC consumer](strava-gateway.md).
- Strava sync, single-activity and webhook paths return `deferred`; they do not claim imported, unchanged or deleted activity data.
- Agree [all intake sources](source-intake.md) before source retention, parsing, activity writes or deletion.

## Routing

- `strava.sync`: validate the requested scope/window and return deferred before listing activities.
- `strava.activity`: preserve the single-activity entry point; delegate to the deferred upsert operation.
- `strava.webhook`: route activity create/update events to internal upsert and delete events to delete.
- `strava.activity.change`: accept typed create/update/upsert/delete operations; return deferred without fetching, saving or deleting.
- Strava sends create/update/delete; upsert is an internal operation, verified against [Strava's webhook contract](https://developers.strava.com/docs/webhooks/).
- Athlete events are ignored here; authorization revocation handling remains a separate requirement.
- Await child results and verify scope/activity/operation identity; propagate failures and cancellation.
- Stable workflow IDs include owner, connection, command and activity/event identity; retries reuse the same command.
- Carry compact IDs, aspect, subscription and event time; exclude update bodies, titles, credentials and recordings from Temporal payloads.
- No HTTP callback or live subscription is enabled in Move. Shared gateway ingress resolves subscription/athlete links and commits receipt/outbox work before acknowledgment; each target receiver validates its own owner binding.

## Deferred boundaries

- SDK/provider operations and generated Move gRPC capture contracts remain prepared code; the no-op worker does not register or construct these I/O dependencies.
- No `activity.import` child or importer stub is started; the retained-source contract remains separate and unimplemented.
- Future capture retains original detail/stream bytes, then passes owner/source/revision references to the shared importer.
- Future import must account for Garmin archives, Strava archives/live events and raw uploads before publishing saved data.
- Source selection, missing/manual streams, duplicate imports, privacy/deletion and stale event ordering need the shared design.
- Quotas, activity-type diagnostics, OAuth refresh, webhook HTTP intake and persistence remain deferred.

## Next PR: webhook intake and connection events

- Keep gateway HTTP thin: validate bounded metadata, atomically save inbox/target-outbox work and return HTTP 200 within two seconds; never wait for provider calls or destination workflows.
- Gateway owns subscription GET verification: validate configured verify token and mode, then return the challenge as JSON within two seconds.
- Gateway delivers independently to each app's authenticated receiver; Move's existing Strava webhook workflow remains its dispatch point. Follow the independent service's delivery contract and [Move consumer boundary](strava-gateway.md).
- Route gateway-normalized athlete deauthorization into deferred Move disconnect handling; token invalidation/refresh remain owned by the standalone gateway. Local unlink must not globally revoke other consumers.
- Preserve only normalized authorization/change flags needed for routing; keep raw update bodies, titles and credentials outside workflow history.
- Handle activity title/type/privacy changes through activity update; preserve access-loss semantics because `activity:read` can turn privacy changes into delete/create events.
- Define how privacy/delete events affect the Strava source association without blindly deleting activity data supplied by Garmin or raw uploads.
- Make event delivery retry-safe with stable receipt/workflow identity; one subscription covers all authorized athletes, with owner-scoped routing.
- Strava documents activity lifecycle and athlete deauthorization events; upsert/sync/backfill are internal operations, with no separate segment/leaderboard/fitness webhook.
- Source: [Strava webhook contract](https://developers.strava.com/docs/webhooks/). Fetching, saving, deletion and credential mutation remain disabled pending the shared intake design.

## Verification

- Synthetic Temporal units cover deferred sync/capture/change, webhook create/update/delete routing, ignored athlete events and identity/failure propagation.
- No Activities are registered in the no-op worker; workflow tests do not register provider/API activities.
- Generated SDK/RPC tests cover prepared client behavior only, not live ingestion or saved rows.

## Runtime

- Entry point: `cmd/strava-worker`; `mise run dev:strava` uses Air inside Docker.
- `dev:strava:up` starts the Move-only Compose profile; `dev:strava:down` stops it.
- Configure `TEMPORAL_ADDRESS`, namespace, task queue and optional Temporal TLS/API key through environment settings.
- The worker requires no Strava token or Move gRPC/OIDC client credentials while fetching/saving are deferred.
- Temporal orchestration uses OpenTelemetry; `build:strava` builds the worker.
- Shared gateway/receiver implementation, Kubernetes deployment and production ingestion remain separate work.
