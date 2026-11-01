# Move TODO

- Goal: ActivityFile -> ParsedActivity -> Activity -> working personal screens.
- Current import slice: [manual activities](imports.md) -> Temporal -> saved title/time/locality/type. [Intake design](specs/source-intake.md) accounts for archive/live paths and ignored-duplicate notices.
- Strava intake: the opt-in receiver imports readable activity deliveries through the shared importer; [activity intake](specs/source-intake.md) owns Move's boundary.
- [Specs](specs/README.md) · [Delivery](specs/delivery.md) · [Merged PR #1](https://github.com/ericbutera/move/pull/1).

- PR review: consolidate Strava implementation, fixtures and mocked boundaries under integration namespaces.

- [x] Add typed activity-delivery tests for supported provider operations, optional update values, source states/kinds and deferred routing.
- [x] Remove transport/server, health/configuration and generated Strava client tests; retain mocked business decisions and critical delivery mappings.
- [x] Share scenario setup, fixtures and mocks; keep one named happy-path outcome per unit and omit happy-path error assertions.

## Huma conversion

- [x] Choose DTO-first Huma over Echo v5 for browser REST contracts; persistence remains Ent/Goose and internal service APIs remain protobuf/gRPC.
- [x] Pin a released Huma version compatible with Move's Echo v5 and Go versions.
- [x] Inventory implemented system, identity, upload, import submission/status and activity-list routes; account for authorization changes when they land.
- [x] Define named request/response DTOs outside handlers; map service results explicitly and reuse shared enums and pagination shapes.
- [x] Declare path/query/header/body inputs, required/optional/null semantics, bounds, formats, examples and descriptions on DTOs.
- [x] Use Huma's schema validation and resolvers for HTTP input constraints; keep authorization and business rules in services.
- [x] Register stable operation IDs, methods, paths, response statuses/content types, error schemas and bearer security for implemented routes.
- [x] Preserve token-derived ownership, authentication enforcement, bodyless identity synchronization, nullable current-profile responses and private cache headers.
- [x] Preserve tus streaming, offsets, headers and user isolation through its existing protocol handler; document its operations explicitly.
- [x] Standardize validation, authentication, domain and unexpected errors as RFC 9457 Problem Details; define status mappings and omit sensitive/internal details.
- [x] Update the shared UI error parser for `application/problem+json` and field errors while preserving useful user-facing messages.
- [x] Migrate named handlers to typed Huma inputs/outputs; retire redundant extractors and error/binding code after their consumers move.
- [x] Export deterministic `contracts/openapi/openapi.json` from the same registrations used at runtime, without database, OIDC or Temporal connections; serve the document at `/api/openapi.json`.
- [x] Generate frontend API types/client from the committed contract; reuse the existing credentials, trace-context, error and query-cache plumbing.
- [x] Add mise generation/freshness tasks and hook/Woodpecker enforcement for the OpenAPI document and generated frontend contracts.
- [x] Verify request mapping and response DTOs with mocked services; cover pagination/null semantics and security or data-integrity regressions without testing framework internals.
- [x] Update architecture/API guidance to make Huma the shared pattern for future REST slices; keep planned endpoints out of the generated contract until implemented.

- [x] Extract shared cursor/numbered pagination and tests; activities use cursors, data grids use `page`/`per_page` and `{data, metadata}`.
- [x] Compose typed filters with pagination; filter activities by canonical activity type before applying the cursor/limit.

## Account and Strava authorization

- [x] Add OIDC account screen and disabled-by-default Strava authorization with browser/user/state/proof checks before strava-integration confirmation.
- [x] Name pending browser attempts `strava_user_authorizations`; expose account REST through Huma and generated frontend contracts.
- [x] Pin the connection contract to strava-integration PR #16 at d024d927e71e9cbf740918400f73976d5c7bfc69; persist confirmed user/link/athlete/generation mappings.
- [x] Deploy the SEC01 strava-integration, register the Move return URL and provision mutual TLS; real-account Strava consent remains user acceptance.
- Uncertain remote confirmation fails closed; a fresh authorization is required if its response or local commit is lost. No polling-based activation or inferred mapping.
- [x] Add connected-only Strava disconnect; commit local deactivation before strava-integration cleanup and preserve a retryable fence on failure.
- Details: [account authorization](specs/account.md), [merged PR #9](https://github.com/ericbutera/move/pull/9). Activity importing is a separate slice.

## Current slice

- [x] Replace inactive Strava orchestration with one activity-change import workflow.
- [x] Keep provider acquisition in strava-integration; Move reads authenticated retained activity files.
- [x] Document Garmin archives, Strava archives/live events and raw uploads before activity persistence.
- [x] Keep incoming activity deliveries separate from shared publication; remove inactive direct-provider acquisition and credential/capture RPC scaffolding.
- [x] Define central Move activity types and verified provider mappings; retain only enum values from private archive inspection.
- [x] Require readable activity data and a confirmed user connection before importing an activity delivery.
- [x] Agree retained originals/intake metadata, offline city/state resolution, duplicate detection and ignored outcomes.
- [x] Verify and publish the manual activity -> Activity API foundation.
- [x] Separate observed archive types from activity-format contracts; centralize seeded activity/import fixtures and Testify setup.
- [x] Name duplicate limits and separate indexed source-hash lookup from SQL-filtered UTC overlap candidates.
- [x] Verify activity-review fixtures and the history-filtering regression before handoff.
- [x] Keep typed import requests and user authorization at the API boundary.
- [x] Keep reusable extractors in their API package, compose typed inputs beside handlers, and share import parameter binding across submission/status.
- [x] Consolidate repeated API/upload/parser setup with explicit ready-server construction and mocked activity-list reads.
- [x] Replace standalone test inventories with behavior-specific test names and focused comments.
- [x] Keep HTTP tests at the injected service boundary and business decisions independent of persistence; remove database-backed query/locking tests and their setup from CI.
- [x] Keep READMEs minimal, task help in mise descriptions and the REST upload flow in a flowchart.
- [x] Replace hardcoded test package/name lists with full Go/UI discovery and native test flags.
- [x] Verify activity overlap-window terminology and named Ent duplicate queries.
- [x] Scope XML metadata to activity paths/namespaces and require independent TCX lap starts; preserve canonical intake intent and implemented/target flowcharts.
- [x] Restore the first activity screen using saved metadata, sport filters and pagination.
- [x] Add single activity uploads, server-owned processing, status/retries and ignored-duplicate notices.
- [ ] Implement Garmin/Strava archive detection/adapters.
- [x] Bind authenticated strava-integration connections and import retained activity data for new live activity deliveries.
- [ ] Add bounded historical backfill through strava-integration; keep it separate from live sync.
- [ ] Implement Strava source deletion and disconnect fences independently of other imports.
- [x] Retain manual activity originals and publish metadata through the shared native importer.
- [ ] Extend source retention/import to archives; strava-integration owns public webhook HTTP intake.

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
- [x] Discuss intake identity/source selection before importer code.
- [ ] Extend the saved metadata/list slice to the activity-detail producer and API before restoring detail screens.

## Activity-type ingestion diagnostics

- [ ] Wire canonical mappings into archive normalization; preserve raw provider types.
- [x] Document shared importer metrics, unknown-type alerts and user-scoped inspection requirements.
- [ ] Persist deduplicated classification outcomes and expose activity-type ingestion metrics across uploads, archives and live integrations.
- [ ] Alert on unknown types with links to affected records; deduplicate repeat notifications.
- [ ] Add authenticated inspection with raw type, mapping outcome, retained source and activity/workflow/trace links.
- Details: [planned ingestion diagnostics](specs/activity-types.md#planned-ingestion-diagnostics); implementation follows with importer/API work.

## Browser API queries

- [x] Reuse Bike’s typed OpenAPI React Query hooks for identity, activities, Strava connections and uploads; share contract-derived cache keys and preserve account isolation.
- [x] Centralize request/action errors and validation details in the site’s shared toast display; retain local recovery controls and saved activity import results.
- [x] Group personal routes behind shared authentication and cache boundaries; keep Home/login/logout public and remove feature-level auth checks and user-based keys.
- [x] Enforce page access in the UI router and API access in API middleware; keep the auth gateway limited to OIDC sessions and token forwarding.

## Completed base work

- [x] Separate UI layout, theme, auth controls, HTTP errors and user-cache responsibilities.
- [x] Enforce complexity/function/file/nesting limits across UI source and tests.
- [x] Enable the complete SonarJS recommended preset alongside the existing UI limits.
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
- M3 — archive/upload/live Strava identity, activity selection and retries.
- M4 — personal/global standings, comparison, race, analysis and progress.
- M5 — saved fitness/freshness and XC/DH outputs.
- M6 — saved heatmaps, exclusions and rebuild accounting.
- M7 — reconcile private history; production rebuild requires authorization.

## Navigation and account access

- [x] Reuse Bike's responsive navigation with Home and Account initially enabled; retain disabled destinations and the Account theme/sign-out controls.
- [x] Link Home and navigation to the profile/Strava account page; keep profile details owned by sign-in.
- [x] Publish and verify the navigation slice; real account sign-in/Strava consent remains user acceptance.

## Bike activity presentation

- [x] Copy Bike's activity cards, sport filter/icons and upload page presentation onto Move's saved metadata and activity-upload flow.
- [x] Enable Activities and its upload shortcut; retain explicit unavailable metrics/routes and current-attempt processing status until their saved-data slices exist.

## Automatic deployment

- [x] Main checks publish all three immutable image digests and deploy through the infrastructure repository with managed credentials and registry-independent, source-keyed Pulumi executable reuse.

## Pre-release database reset

- [x] Release the fresh [database baseline](database.md), reset the dedicated Move databases and verify account availability. Keep confirmed Strava connections, browser authorization attempts and delivery receipts as separate provider-specific records.

- [x] Use the infrastructure-built Pulumi runner image for deployment, retaining exact application digest inputs and main-only runtime credentials.

- [x] Separate activity services, upload services, worker processing and domain-named storage.

## Manual upload release, then bulk imports

- [ ] Release the import-worker executable with the API image and wire shared persistent uploads, Temporal and the worker in the external deployment repository; verify one authenticated manual upload through the saved activity list.
- [ ] Implement the [bulk import contract](specs/source-intake.md#planned-bulk-imports) in its own PR: supported Garmin/Strava exports only, retained originals, resumable per-activity decisions, stop above 2% unprocessable activities while keeping successful imports, and failure metrics/logs.
- Quality selection/replacement is out of scope; preserve the original activity and existing duplicate policy.

## Activity uploads

- [x] PR #24: single-file upload under 50 MB and conflict-safe processing retries.
- [x] PR #37: one saved import attempt for status/history, direct shared importer submission and one processing detail screen.
- [x] PR #39: store new originals by user/hash-prefix/hash, reuse saved file references and parse only in the worker.
- [x] PR #38: consolidate history/detail/status under one import API and simplify the single-file form.
- Bulk ingestion is deferred and must have its own entrypoint and processing path, independent of the single-upload service. Strava workflows and their worker runtime belong to the integration namespace in their own PR.
