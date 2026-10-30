# Move TODO

- Goal: source activity -> saved data -> working personal screens.
- Current: disabled-by-default [typed gateway receiver](specs/strava-gateway.md) with immutable receipts and durable handoff into deferred Temporal workflows; typed contract pinned to gateway [PR #13](https://github.com/ericbutera/strava-integration/pull/13).
- Fetching, saving and deletion remain no-ops until [all intake sources](specs/source-intake.md) are accounted for.
- [Specs](specs/README.md) · [Delivery](specs/delivery.md) · [Merged PR #1](https://github.com/ericbutera/move/pull/1).

- PR review: explicit gRPC delivery handler/application service and reusable Testify mocks; focused handler/service tests, receipt-persistence tests and strict Go lint/vet passed inside Docker.

- [x] Add [typed incoming-message examples](tests/messages.md) for supported provider messages, optional update values, source states/kinds and deferred routing.
- Evidence: focused typed receiver/workflow units, PostgreSQL receipt replay/binding checks and unchanged Go/documentation/protobuf hooks passed in Docker. Type-qualified receipt fingerprints distinguish RPCs; attempts preserve input identity.

## Current slice

- [x] Wire deferred sync/single-activity and Strava webhook create/update/upsert/delete operations.
- [x] Disable provider/API dependencies and I/O Activities in the worker; no source fetching, saving or deletion.
- [x] Document Garmin archives, Strava archives/live events and raw uploads before activity persistence.
- [x] Keep generated Move gRPC capture contracts and the separate importer boundary prepared but inactive.
- [x] Define central Move activity types and verified provider mappings; retain only enum values from private archive inspection.
- [x] Verify deferred routing, metadata-only payloads and identity propagation with focused units and owning gates.
- [ ] Agree shared source identity, duplicate/source selection, metadata precedence and delete/update semantics before implementing persistence.
- [ ] After design: implement source retention and shared import/publication; gateway owns public webhook HTTP intake.

## Completed SDK and endpoint inventory

- [x] Generate one Go Strava SDK from pinned local schemas and a typed OAuth/webhook supplement.
- [x] Add centralized synthetic provider fixtures, contract tests and generation freshness hooks/CI.
- [x] Document Temporal integration -> Move API -> separate activity-import handoff.
- [x] Verify twelve SDK contracts, generation freshness and strict Go lint/vet.
- [x] Merge foundation/SDK, OIDC configuration and public-source cleanup PRs.
- [x] Configure the OIDC hub, API trust, gateway scopes and public login label without vendor adapters.
- [x] Keep multiple sign-in methods at the configured hub.
- [x] Verify generic/configured sign-in and owning UI/Compose/documentation gates.

- [x] Inventory API endpoints by screen, with required saved outputs and personal/global boundaries.
- [ ] Discuss intake identity/source selection before importer code.
- [ ] Prove one recording -> Ent tables -> activity list/detail API; restore those screens afterward.

## Strava integration/client TODO

- [ ] Add Strava API request, status, latency and rate-limit metrics.
- [ ] Enforce shared overall/daily and 15-minute provider quotas.
- [ ] Limit backfill to the past month; allocate a separate budget and reserve capacity for regular activity updates within shared provider limits.
- [x] Define canonical Move types, typed Strava/Garmin constants and the central mapping registry.
- [ ] Wire [activity-type mappings](specs/activity-types.md) into import normalization; preserve raw provider types.
- Details: [integration/client requirements](specs/strava.md#integrationclient-todo).

## Next PR: consume standalone Strava integration

- [x] Agree standalone strava-integration owns OAuth, tokens, subscription and shared quotas; registered apps use gRPC and Pulumi-managed configuration.
- [x] Move canonical gateway design to its own repository; retain only Move's consumer boundary here.
- [x] Coordinate Move's delivery/authentication requirements on [gateway issue #3](https://github.com/ericbutera/strava-integration/issues/3#issuecomment-6503711615); no substitute protocol.
- [x] Vendor the exact gateway-owned delivery proto at `de989e219da27f9bf28b8ea9983e6c6a5343723a`; generate bindings with existing Buf tasks.
- [x] Implement TLS 1.3, verified gateway URI principal, configured recipient app and established owner/link/athlete/connection-generation checks.
- [x] Persist original delivery bytes/hash, event identity, complete updates/timestamps and stable workflow identity before submission; save a terminal `DEFERRED` receipt after durable Temporal start.
- [x] Reuse saved receipts after unlink and resume pending submissions on gateway retry; retain original response timestamps and reject content collisions.
- [x] Route accepted deliveries into the existing deferred webhook workflow without waiting for processing.
- [x] Trust the gateway-normalized operation for gateway dispatch; remove duplicated provider event classification rules and unshipped direct-input compatibility from Move.
- [x] Document the gateway HTTP endpoint -> handler -> parser -> classifier path and missing outbox-to-Move dispatcher.
- [x] Verify normalized-operation dispatch with focused receiver/workflow units and owning Go/documentation hooks.
- [ ] Implement authenticated gateway connection/link provisioning; external configuration supplies app registration, service identities and certificates before activation.
- [x] Route athlete deauthorization to a deferred disconnect child; keep provider tokens, links and activity data untouched.
- [x] Preserve changed-field names and normalized authorization in compact workflow metadata; retain existing activity create/update/delete dispatch.
- [x] Add central synthetic lifecycle, redelivery, uncertain handoff, timestamp/unknown-field, binding and TLS-principal tests; add migration-backed receipt persistence proof.
- [x] Pass focused receiver/dispatcher units, synthetic mTLS/app authorization, PostgreSQL receipt replay/binding fences and owning hooks in Docker.
- [ ] Keep `STRAVA_GATEWAY_ENABLED=false` until gateway dispatch/connection implementations, established mappings, external certificates/registration and deployment authorization are ready.
- [ ] Revise inactive direct-provider/GetCredentials contracts and SDK ownership before activating any capture.
- Gateway implementation/cutover progress belongs to [strava-integration](https://github.com/ericbutera/strava-integration); Move source saving still requires the shared intake design.

## Activity-type ingestion diagnostics

- [x] Document shared importer metrics, unknown-type alerts and owner-scoped inspection requirements.
- [ ] Persist deduplicated classification outcomes and expose activity-type ingestion metrics across uploads, archives and live integrations.
- [ ] Alert on unknown types with links to affected records; deduplicate repeat notifications.
- [ ] Add authenticated inspection with raw type, mapping outcome, retained source and activity/workflow/trace links.
- Details: [planned ingestion diagnostics](specs/activity-types.md#planned-ingestion-diagnostics); implementation follows with importer/API work.

## Completed base work

- [x] Separate UI layout, theme, auth controls, HTTP errors and owner-cache responsibilities.
- [x] Enforce complexity/function/file/nesting limits across UI source and tests.
- [x] Verify UI refactor with focused units, owning gates and a production build.

- [x] Centralize UI fixtures with typed Fishery builders and reusable test helpers.
- [x] Verify fixture consumers with focused UI units and UI lint/type/format gates.

- [x] Replace remaining fatal setup error branches with local lo.Must/lo.Must0.
- [x] Use mo.Result for shared profile validation and mo.Option for nullable responses.
- [x] Verify Go cleanup with owning lint/format gates and focused auth/config units.

- [x] Document the gateway cookie/token flow and supported branding options.

- [x] Remove unsupported UI routes and their orphaned feature code, fixtures, assets and dependencies.
- [x] Verify retained UI shell and repair the reported control-stack fixture failure.

- [x] Separate named API endpoints; seeded fixtures and Testify assertions.
- [x] Remove entry-point, observability and framework CRUD tests.
- [x] Remove shell wrappers and custom database-test environment flags.
- [x] Extract account cards, hooks, constants, parsing and formatting.
- [x] Configure account complexity/component-size lint rules.
- [x] Define Compose hot reload and API/UI runtime images.
- [x] Define isolated Kubernetes test/production configuration in Pulumi.
- [x] Verify focused account/API units and owning lint/type/format gates.
- [x] Verify container startup and hot reload.
- [x] Activate Woodpecker, publish release images and configure stack secrets.
- [x] Clear Bike build storage; preserve unpublished source in host Git recovery refs.
- [x] Move-owned containers, caches and fresh PostgreSQL database.
- [x] Authentik permits Eric and move-test; separate Move database created.
- [x] Replace API browser sessions with gateway-owned cookies and validated access tokens.
- [x] Consolidate bootstrap into the current users/OIDC schema; remove both obsolete session migrations.
- [x] Deploy and verify the configured UI before any importer work.
- [x] Remove deployment-specific hosts and infrastructure repository identities from public source and docs in [PR #5](https://github.com/ericbutera/move/pull/5).

## Milestones

- M0 — Go/UI skeleton and delivery: deployed; foundation PR #1 merged.
- M1 — separate auth gateway and token APIs: login verified; private activity slices remain future work.
- M2 — one FIT/GPX -> Temporal -> saved activity list/detail.
- M3 — archive/upload/live Strava identity, recording selection and retries.
- M4 — personal/global standings, comparison, race, analysis and progress.
- M5 — saved fitness/freshness and XC/DH outputs.
- M6 — saved heatmaps, exclusions and rebuild accounting.
- M7 — reconcile private history; production rebuild requires authorization.

## Evidence

- Review correction: Move has one gateway input format and an explicit operation switch. Direct-input compatibility is removed; focused receiver/dispatch/client units and Go format/lint/vet/documentation hooks passed in Docker.

- Gateway contract supplied by its owning thread: PR #4 at `de989e219da27f9bf28b8ea9983e6c6a5343723a`. Exact delivery proto is vendored with provenance; gateway main now includes the merged contract, OAuth and gated source-capture/read code. Live gateway rollout was not checked in this task.
- Exact vendored proto SHA-256 matches gateway revision `de989e2`; generated binding freshness, strict Go format/lint/vet, Compose, Woodpecker, UI audit/lint/types and docs hooks passed in Docker.
- Synthetic receiver/dispatcher units passed; real PostgreSQL/Goose proved persisted original payload bytes, nanosecond acknowledgment replay after unlink, owner rejection and stale-generation fences.
- Temporal submission is mocked in focused acceptance tests; no live gateway/Temporal delivery, provider fetch, source read/import, activity mutation, credential transfer, deployment or cutover was performed.
- Durable `DEFERRED` acknowledges saved input and Temporal handoff only; it does not assert imported or published activity data.
- Standalone gateway/registered-app design references historical inbox/outbox and current native Bike routes; no credentials, subscriptions or production routing were changed.
- Current Strava workflows stop before provider/API I/O; ingestion metrics, alerts, inspection and persistence remain deferred.

- Prepared provider/gRPC clients were fixture-verified previously; active no-op workflows do not fetch sources or call the importer.
- Deferred routing: focused workflow/client units, strict Go lint/vet/format, Compose configuration and documentation formatting passed inside Docker.
- Garmin: enum-only fixture matches all eleven observed archive types; nine focused mapping tests and strict Go lint/vet/format passed.
- Garmin enum values come from direct archive-summary inspection; no archive import, provider authorization or live gRPC server/storage was performed.
- API server/storage, importer, live provider authorization and database publication remain unimplemented; no-op completion is not ingestion success.

- Strava SDK: twelve synthetic HTTP contracts and generation freshness passed; strict Go lint/vet passed.
- SDK contracts preserve raw source bytes, sport/sensor availability, stream order, form/query encoding and rate-limit headers.

- API plan: checklist traced to Bike registered routes/UI queries; six existing base endpoints verified against Move source.

- Docker: Go lint/vet, UI lint/types/format, focused API/auth/config and account tests passed.
- Kubernetes: fresh Goose migrations; API/UI/gateway ready; independent readiness/liveness/startup probes.
- Live: Eric and move-test authenticated; test-account reload/logout and Secure HttpOnly cookie verified.
- Direct API: cookie-only request rejected with 401; browser-session table removed.
- Local: Air rebuild/restart and Next.js hot reload observed; disposable services removed.
- Open: strict public-browser acceptance reports DNS failures for Cloudflare-injected static.cloudflareinsights.com; core login assertions passed.
- Public-source cleanup: Compose/documentation checks passed; updated branch heads contain none of the requested private identifiers.
- Activity screens/imports remain deferred; private archives never entered Git.

- UI cleanup: Next route types contain only home/login/logout and health/ready; nine focused tests and UI audit/lint/types/format passed.
- PR repair: eight existing BuildKit deployment tests pass after supplying explicit control-stack configuration.

- Go cleanup: no manual fatal branches in authored code; lint/vet/format and eight focused auth/config tests passed.

- UI fixtures: typed Fishery defaults/overrides and per-test sequence resets; shared mocks/render helpers; nine existing tests and audit/lint/types/format passed.

- UI quality: complexity <= 10, functions <= 40 lines, files <= 150 lines, nesting <= 3, <= 3 parameters; one production component per file.
- UI refactor: twelve focused tests, audit/lint/types/format and production build passed; provider tests hydrate server markup with no console diagnostics.

- Bootstrap consolidation: fresh Goose apply/status passed on disposable PostgreSQL; users/OIDC columns and unique index present, sessions absent; embedded API/migration build passed.

- OIDC configuration: three focused sign-in units, UI audit/lint/types/format, Compose configuration and documentation formatting passed inside Docker.
- Multiple upstream sign-in methods are configured at the hub; no new external provider registration or live login verification was performed.
