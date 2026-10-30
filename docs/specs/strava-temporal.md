# Strava Temporal workflows

- Current scope: workflow wiring only; all provider fetching and saving are disabled.
- Standalone [strava-integration](https://github.com/ericbutera/strava-integration) owns public callbacks, OAuth, tokens and quotas; this package is Move's [gRPC consumer](strava-gateway.md).
- Strava sync, single-activity and webhook paths return `deferred`; they do not claim imported, unchanged or deleted activity data.
- Agree [all intake sources](source-intake.md) before source retention, parsing, activity writes or deletion.

- See the [HTTP-to-gRPC route map](strava-gateway.md#webhook-entry-points) for the gateway callback, parser, classifier and the missing delivery dispatcher.

## Routing

- `strava.sync`: validate the requested scope/window and return deferred before listing activities.
- `strava.activity`: preserve the single-activity entry point; delegate to the deferred upsert operation.
- `strava.webhook`: accept one normalized gateway input and switch explicitly to deferred upsert/delete/disconnect handlers.
- `strava.activity.change`: accept typed create/update/upsert/delete operations; return deferred without fetching, saving or deleting.
- Gateway owns provider event classification and supplies the normalized operation; Move adapts supported operation enums to its existing deferred handlers.
- `strava.connection.disconnect`: validate owner/connection command and athlete identity, then return deferred without credential, link or activity writes.
- Await child results and verify scope/activity/operation identity; propagate failures and cancellation.
- Stable workflow IDs include owner, connection, command and activity/event identity; retries reuse the same command.
- Carry compact IDs, aspect, subscription, provider event time, sorted changed-field names and normalized authorization revocation; exclude update values, titles, credentials and recordings from Temporal payloads.
- No HTTP callback or live subscription is enabled in Move. The disabled-by-default [gateway receiver](strava-gateway.md) commits receipt bytes, validates established owner/link/generation binding and durably submits this dispatcher before returning `DEFERRED`.

## Deferred boundaries

- SDK/provider operations and generated Move gRPC capture contracts remain prepared code; the no-op worker does not register or construct these I/O dependencies.
- No `activity.import` child or importer stub is started; the retained-source contract remains separate and unimplemented.
- Future capture retains original detail/stream bytes, then passes owner/source/revision references to the shared importer.
- Future import must account for Garmin archives, Strava archives/live events and raw uploads before publishing saved data.
- Source selection, missing/manual streams, duplicate imports, privacy/deletion and stale event ordering need the shared design.
- Provider I/O, quotas, OAuth and public webhook intake stay gateway-owned; activity/source persistence, import and activity-type diagnostics remain deferred.

## Next PR: webhook intake and connection events

- Keep gateway HTTP thin: validate bounded metadata, atomically save inbox/target-outbox work and return HTTP 200 within two seconds; never wait for provider calls or destination workflows.
- Gateway owns subscription GET verification: validate configured verify token and mode, then return the challenge as JSON within two seconds.
- Gateway delivers independently to each app's authenticated receiver; Move's existing Strava webhook workflow remains its dispatch point. Follow the independent service's delivery contract and [Move consumer boundary](strava-gateway.md).
- Deferred athlete deauthorization dispatch and the pinned gateway receiver adapter are implemented; deployed gateway delivery and connection provisioning remain prerequisites for activation. Token invalidation/refresh stay gateway-owned; local unlink must not globally revoke other consumers.
- Preserve sorted changed-field names and normalized authorization revocation for routing; complete update values remain in the immutable durable receipt outside workflow history.
- Handle activity title/type/privacy changes through activity update; preserve access-loss semantics because `activity:read` can turn privacy changes into delete/create events.
- Define how privacy/delete events affect the Strava source association without blindly deleting activity data supplied by Garmin or raw uploads.
- Make event delivery retry-safe with stable receipt/workflow identity; one subscription covers all authorized athletes, with owner-scoped routing.
- Strava documents activity lifecycle and athlete deauthorization events; upsert/sync/backfill are internal operations, with no separate segment/leaderboard/fitness webhook.
- Source: [Strava webhook contract](https://developers.strava.com/docs/webhooks/). Fetching, saving, deletion and credential mutation remain disabled pending the shared intake design.

## Verification

- Synthetic Temporal units cover deferred sync/capture/change/disconnect, normalized webhook operation dispatch and child identity/failure propagation.
- No Activities are registered in the no-op worker; workflow tests do not register provider/API activities.
- Generated SDK/RPC tests cover prepared client behavior only, not live ingestion or saved rows.

## Runtime

- Entry point: `cmd/strava-worker`; `mise run dev:strava` uses Air inside Docker.
- `dev:strava:up` starts the Move-only Compose profile; `dev:strava:down` stops it.
- Configure `TEMPORAL_ADDRESS`, namespace, task queue and optional Temporal TLS/API key through environment settings.
- The worker requires no Strava token or Move gRPC/OIDC client credentials while fetching/saving are deferred.
- Temporal orchestration uses OpenTelemetry; `build:strava` builds the worker.
- Receiver durable acceptance and mutual TLS/app-auth wiring consume [gateway PR #4](https://github.com/ericbutera/strava-integration/pull/4) at `de989e2`; receiver stays disabled. Kubernetes deployment, gateway activation and production ingestion remain separate work.
