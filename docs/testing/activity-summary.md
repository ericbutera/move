# Activity ingestion test map

Normal checks use unit tests, file fixtures and mocked worker/API boundaries. PostgreSQL/PostGIS tests live under `tests/integration` with the `integration` build tag and always remain outside normal unit hooks, including when a database URL is set. The [live DAG acceptance record](../reviews/live-ingestion-acceptance.md) separately records actual upload, Temporal, saved-output and API evidence; it does not establish full-history or UI parity.

## Normal unit coverage

| Producer or decision → result | Test source and scope |
| --- | --- |
| Declared native/provider type → normalized sport/context | [sport_test.go](../../internal/activity/sport_test.go): shared aliases, generic versus specific bike discipline, trainer/virtual/assistance flags and unknown values. Storage reads use the saved activity sport. |
| GPX → ordered samples/summary | [recording_test.go](../../internal/recording/recording_test.go): track name, source offset, sample timing instead of document creation, nullable sensors, breaks and SI derivation. |
| TCX → laps, sensor-only samples and summary | Same unit file and synthetic [TCX](../../internal/recording/testdata/ride.tcx): retained filename, recorded time, GPS-free sensors/laps, distance, timer versus elapsed and missing moving time. |
| FIT → samples/laps/events and validation | [fit_test.go](../../internal/recording/fit_test.go): synthetic binary input, units, recorded totals, virtual fields, missing sensors, boundaries, CRC/truncation/chained/multisession rejection. [fit_timing_test.go](../../internal/recording/fit_timing_test.go) covers summary-first/last ordering, declared millisecond intervals, retained message-write timestamps, outside observations, zero/missing durations and untimed input. |
| Real files → normalized field/order fidelity | [fixtures_test.go](../../internal/recording/fixtures_test.go): all ten rides and 18 segments use production decoders and shared fixture assertions. No database, Temporal server or provider is required. |
| Owner Strava effort tables → historical acceptance references | [Reference corpus and unit foundation](segment-effort-references.md): 246 required positive rows across five segments, preserved repeated attempts/ties/null sensors, seven checksum-pinned native windows and one already-supported critical F-BOMB OUT matcher regression. This does not establish full-corpus matcher conformance. |
| Retained original → validated read | [read_test.go](../../internal/storage/bucket/read_test.go): local file-backed bucket, owner/reference/hash/size validation. |
| Load → publication/save/location boundaries | [activities_test.go](../../workers/ingestion/activities_test.go): mocked objects/repositories/geocoder; concrete decoding, one read/publication per attempt, non-retryable invalid content, place skipping and dataset provenance. |
| Named workflow ordering and failures | [activity_test.go](../../workers/ingestion/workflows/activity_test.go): Temporal test environment with mocked Activities; sample-stage failure prevents selection, output stages retry independently, selection retry does not repeat outputs and place failure preserves success. |
| Coordinate → nearest-city label | [geocoder_test.go](../../internal/location/geocoder_test.go): embedded offline GeoNames lookup, without HTTP/provider calls. |
| Owner → list/detail API response | [activities_test.go](../../internal/api/activities_test.go): in-process API with mocked auth/reader, owner forwarding, saved fields, no-store, error/pagination handling and no original URI in summary responses. |
| Saved summary → browser presentation | [activitySummary.test.mjs](../../ui/lib/activitySummary.test.mjs): missing time, supplied offset, zero versus missing metrics and readable normalized labels. Generated contracts/types cover the thin UI's API shape. |

Archive-specific unit tests use tiny generated ZIP/gzip/FIT fixtures and the existing temporary object-store helper:

- Provider fixtures live in [Strava archive tests](../../internal/integrations/strava/archive/extract_test.go) and [Garmin archive tests](../../internal/integrations/garmin/archive/extract_test.go): explicit relations/units, multiline CSV-record cursors, nested-part resume, bounded health-file skips and the optional FIT session counter. [Shared archive tests](../../internal/archive/extract_test.go) cover safe paths, repeatable prepared-file batches, canceled reads and permanent linked reports.
- [Workspace tests](../../internal/archive/workspace_test.go) exercise preparation reuse, publication only after a complete extraction, independent per-execution cleanup, preserved permanent originals, cancellation and unsafe/oversized input rejection. [Lifecycle workflow tests](../../workers/ingestion/workflows/archive_lifecycle_test.go) verify prepare → provider DAG → cleanup on success/failure, cancellation ordering and cleanup retries.
- [Cursor tests](../../internal/archive/cursor_test.go) enforce encoded-byte bounds before the entry-count limit, leave the overflowing entry unread and reject invalid cursors or oversized individual descriptors. [Worker archive tests](../../workers/ingestion/archive_test.go) exercise the same bounded batch contract for both providers through the SDK Activity environment, without heartbeat recovery state.
- [metadata_test.go](../../internal/recording/metadata_test.go): provider names/types, preserved native totals and untimed routes.
- [identity_test.go](../../internal/storage/recordings/identity_test.go): owner/source publication identity across renamed/overlapping imports, content checksums and distinct originals.
- [stream_test.go](../../internal/storage/bucket/stream_test.go): completed publication, size bounds, failure cleanup and owner/hash validation.
- [archive_test.go](../../workers/ingestion/workflows/archive_test.go): settled cursor/count/report-only continuations, skip-only batches without reports, report failures preventing continuation, encoded-byte/progress guards and individual failures with the exactly-2% threshold. Existing named ActivityImport tests cover the shared per-recording output stages.
- [upload/status tests](../../internal/uploads/archive_test.go): retention before enqueue, duplicate starts, owner isolation completed/expired Temporal status and explicit full replay after a completed execution. [API streaming](../../internal/api/archives_test.go) verifies shared authentication/owner middleware for native tus routes. [Resumable upload unit tests](../../internal/uploads/resumable_test.go) cover interrupted PATCH data, API-instance replacement, saved byte offsets, conflicting offsets, owner isolation, incomplete completion, completion retries and staging cleanup. Browser identity tests cover owner/provider/file fingerprints and upload URL boundaries. Manual-workflow tests cover durable completion/failure receipts and rejection of an untracked workflow identity before import begins.

Run the existing `mise run check` entrypoint inside the owning Docker environment for changed files. Count hook-owned formatting, lint, unit tests and contract checks once; do not separately repeat checks already covered. This map does not add another runner or a second check sequence.

## What data/recordings.json is

The owner authorized committing the native rides and 18 segments under [data](../../data/recordings.json) on 2026-11-02. `data/recordings.json` is a **test expectation manifest**, not runtime activity storage, a database export or another normalized recording store.

It pins each file's exact bytes/hash, counts, source timing/offset/totals, sensor presence, first/last sample values and full ordered sample digest. [Files/Read](../../internal/testutil/fixtures/files.go) load the manifest, reject unlisted fixture additions and verify source bytes; [AssertRecording](../../internal/testutil/fixtures/assertions.go) compares production output with the reviewed facts. `samples_sha256` hashes the ordered supported sample values with derived break flags cleared; boundaries are checked separately.

Initial facts were inspected from raw FIT messages and GPX/TCX XML independently of the production normalizer. Review expected values from the source when adding/changing a fixture. Do not accept the normalizer's current output as its own expected answer. Bulk account archives remain outside the committed fixture selection.

The real selection includes an old ride without HR, partial HR, a nearly ten-hour ride, a GPX MTB label and untimed segment exports with document creation dates. Its TCX has 6,763 samples and only declares Biking, so discipline remains unknown. Sensor-rich, GPS-free and virtual/indoor cases also need the synthetic fixtures; the real files do not replace those cases.

[Continuity boundary tests](../../internal/recording/continuity_test.go) pin Bike's exact GPS thresholds. [Summary fixtures](../../internal/recording/continuity_summary_test.go) verify rejected edges, preserved source/native values, sensor-only/untimed input, time reversal and antimeridian splits. [Saved-summary unit tests](../../internal/recording/saved_summary_test.go) verify that published edge decisions take precedence over current classification, native totals remain authoritative, and misaligned decisions fail before changing metrics. Continuity decisions are saved separately from source observations.

## Separate database integration suite

| Boundary | Tagged source |
| --- | --- |
| Recording → atomic publication and bounded/spatial reads | [recordings/repository_test.go](../../tests/integration/recordings/repository_test.go): source/output hashes, absence of manual pipeline-version columns, retry/concurrency, rollback, timestamp precision, windows, route breaks/duplicates, owner isolation and selected-recording spatial eligibility. [integrity_test.go](../../tests/integration/recordings/integrity_test.go) covers saved timing/continuity round trips, rejected endpoints retained outside route geometry, summary consumption of committed decisions. |
| Completed header → activity selection/read | [activities/repository_test.go](../../tests/integration/activities/repository_test.go): repository-only save/retry, duplicate-import protection, preserved edits, stale place guard and nullable-time/owner pagination. [source_test.go](../../tests/integration/activities/source_test.go) verifies canonical selected descriptors, recording/checksum guards and the unchanged owner/source foreign key. It does not call the worker. |

For local database-specific checks, start the committed `test-postgres` service using the same Compose project as the checks container. Its entire PostgreSQL data directory is a bounded 512 MiB tmpfs; it has no data volume or published port. Then run **inside that project's checks container**:

```sh
mise run test:integration
```

The task runs only `tests/integration/...` with the explicit integration tag and disables the Go test-result cache for this database run. `test:go`, normal hooks and default CI always run unit tests; setting `MOVE_TEST_DATABASE_URL` does not add SQL tests. Database helpers live under `tests/integration/internal/storage`, so Go prevents ordinary unit packages from importing them. A depguard rule rejects direct database/Ent connection imports from unit tests and their shared helpers. Helpers use isolated per-test schemas and remove them afterward. The SQL task runs one package at a time with at most two concurrent tests to bound RAM usage. The shared helper serializes schema migration to avoid Goose's advisory-lock retry delay while test bodies overlap; ordinary application databases are refused. Default CI does not set `MOVE_TEST_DATABASE_URL`, start a database, or enable the integration tag. Do not add a disk-backed database service to work around the pinned Woodpecker schema's rejection of tmpfs definitions. Database-backed CI needs an explicitly supported RAM-backed runner before it is enabled. Remove the local test service after use; stopping it discards the RAM-backed database. Application PostgreSQL and uploads retain their existing persistent storage. Fixture unit tests and mocked stage tests do not establish full upload/database/API acceptance.

The Go test task has a 90-second task deadline and 60-second per-package test timeout; `ci:check` has a two-minute deadline. These limits fail a slow run instead of silently extending it. Dependency setup, image publication and deployment are outside that check-task deadline; end-to-end CI/CD time still requires measurement on the actual runner. Shared pinned tool/package/compiler caches remain enabled.

## Partial rows and corrected progress

[Frame/progress unit cases](../../internal/recording/frames_test.go) cover both partial-row orders, missing/unknown instants, source breaks inside an instant, multiple GPS fixes, saved predecessors, counter jumps/resets, bracketing-speed estimates, uncertainty propagation, exact tolerance boundaries, subsecond timing, gaps, untimed distance and preserved native fields. [Synthetic FIT](../../internal/recording/partial_fit_test.go) exercises separate native Record messages through the decoder. No private export was added to the fixtures.

[Repository cases](../../tests/integration/recordings/progress_test.go) cover a partial group across SQL batch boundaries, geometry, exact source preservation, saved corrected progress, native totals, selected/deleted/other-owner guards and SQL-limited windows. The shared implementation is internal/recording.ProjectSamples; segment consumers must reuse its saved output rather than invent new cleaning.

## Private export validation

The dated [parser/schema 6 validation](../reviews/activity-normalization-validation.md) records a separate owner-requested corpus audit and ten direct saved-output cases using a disposable RAM-backed database. The complete private exports are not committed fixtures. Passing preservation/geometry invariants did not establish product correctness: partial sensor/GPS rows caused twelve sources to lose their routes, and deferred elevation/sensor quality remains visible. The report and TODO identify the required synthetic cases; they are not already unit coverage or an authorized production replay.

## Coverage still needed

[TODO](../TODO.md#follow-up-ingestion-implementations) owns later elevation correction and unsupported-history adapters. Bulk unit tests cover unavailable FIT session counters and filename-independent source identity. Archive IDs contain only the provider and retained SHA-256; a counter suffix is rejected. The dated [history findings](../reviews/activity-history-import.md) identify GPS/elevation discontinuities, archive metadata/units, overlap and unsupported shapes. Those examples are not already regression coverage or approved correction rules.

Output-stage workflow tests cover sample/detail/summary/route order, summary retry without another decode, and direct execution of the current DAG without compatibility branches. Worker unit fixtures verify that sample loading leaves derived totals absent until the summary stage. Provider archive fixtures live beside each integration. Optional repository tests cover stage ordering, incomplete-selection rejection, repeated stages and exact observation preservation. Archive payload fixtures check encoded bytes, including JSON escaping, against the 128 KiB activity/continuation budget. Browser transfer-options fixtures verify the filename/provider metadata required by tusd.

The combined ride/segment critical path is covered by native normalized matching fixtures, saved-edge and interval-estimation tests, display reduction/partial-sensor tests, DAG failure/retry tests and unique migration versions. The opt-in repository case TestNativeRidePublishesSavedViewsAndMatchesSegmentsInEitherImportOrder runs the actual output activities and API readers against the RAM-backed PostGIS fixture; it checks stable retries, late segment imports, ownership and deletion. Run `mise run test:integration` separately on the RAM-backed SQL runner; normal hooks never include these cases. These are fixture results, not a production import or historical backfill claim.

## Activity rebuilding and fitness

The current source-import workflow stops at source publication and durable analysis-child start. Its tests distinguish source failure from optional downstream failure. Reprocessing tests verify replacement output ordering; recording-identity tests verify opaque replacement IDs without changing original identity or content checksum. Separate tests/integration/activities/reprocess_test.go repository cases exercise actual atomic selection, preserved edits, retry, ownership, stale replacement and deletion fences.

Fitness model unit fixtures cover exact load estimates, missing sensors/duration/time, cycling populations, daily decay and seeded continuation. Workflow mocks cover load-before-publication and targeted segment rebuilding. The HTTP fixture covers authenticated owner propagation and saved response data. Separate tests/integration/fitness/repository_test.go cases use the existing RAM-backed PostGIS fixture for persistence and invalidation. No test starts a real production schedule or claims recovered user history.

Fitness scheduling regressions live in `internal/scheduler/fitness_test.go`, `workers/fitness/workflows/{daily,update}_test.go`, and `workers/ingestion/workflows/{finalization,archive_lifecycle}_test.go`. They cover the global schedule, owner isolation after failure, bounded continuation without intermediate publication, a fact-completion barrier independent of optional presentation, no publication inside activity matching, and one finalization after archive success or partial failure. Repository fixtures cover missing-fact discovery and idempotent late load writes.

## Strava integration units

- OAuth units cover browser-bound confirmation and account unlink. Queued-capture units fetch and retain sources with no current connection client available.
- Receipt units cover durable enqueue and retry identity. Source-reader, decoder and workflow SDK units cover retained bytes, normal source fields and shared ActivityImport handoff.
- Disconnect preserves activities and accepted workflows. There is no publication-ID, hidden-state or timestamp-ordering policy. Live consent, migrations and rollout acceptance remain separate.

The Strava draft passed the Docker prek hooks, including full Go units, TypeScript/UI checks and generated contract freshness after rebasing onto activity rebuilding and fitness. These checks do not exercise real consent, database migrations or live provider imports.

## Saved feature surfaces

- `internal/heatmap/raster_test.go`: distinct-activity coverage, original opacity bands, casing below crossing paths and buffered tile edges.
- `internal/api/models/segment_views_test.go`: bounded ordered selections, dates, pagination and tile bounds.
- `internal/api/maps_test.go`: authenticated raw PNG delivery without JSON/base64 envelopes.
- `tests/integration/segmentviews/repository_test.go`: optional disposable PostGIS pipeline for matching, saved comparison points, ties, chronological earned awards, ownership, image/heatmap selection and invalidation. The snapshot renderer is a fake; this does not establish Chromium or deployment correctness.
- `ui/lib/segmentDetail.test.ts`: irregular recorded timing, stable selection/card order and finish gaps.
- Existing Temporal workflow fixtures cover the independent view, standings, achievement and map activities. The repository's normal Docker prek pass selects the owning commands; no separate hand-picked suite is required.

- Local acceptance for the feature checklist passed the normal hooks with the disposable PostGIS fixture database. The existing City Climbing FIT fixture now continues through the typed comparison point writer and reader with exact window duration/endpoints and bounded ordered samples.
- Additional Docker-only acceptance used the production UI behind an isolated auth proxy and the pinned Bike Playwright image. Explicit synthetic API, basemap and PNG responses exercised cached previews without list geometry requests, paged selections, race controls/stable order/manual zoom, mobile navigation, palette selection, heatmap tile requests and map rebuilding. It reported zero browser warnings/errors. This is frontend acceptance, not production ingestion or Chromium snapshot-worker proof.

Strava backfill workflow fixtures exercise 1,000 mocked captures across 40 serialized logical page continuations and assert one finalizer, including partial failure. The test harness follows Continue-As-New arguments without a Temporal server; this establishes orchestration counts, not live replay or database throughput. Segment workflow fixtures verify fact-only matching pages and a single terminal publication for a definition.

Source-invalidation repository fixtures cover duplicate provider SHA publication after explicit reprocessing, changed-source publication preserving edits and retained originals, tombstones, and recording-scoped deletion after sport edits/replacement/deletion. Other activities retain saved ranks/awards until the shared publisher refreshes history. A separate transaction holds the segment definition and another effort's rank/award row locks while deletion succeeds; the deleted recording's match/effort rows are gone and the other effort is unchanged. These use the existing disposable PostGIS fixture and real foreign-key cascades, with no provider calls or private uploads. They establish this lock boundary, not bulk-import throughput.

Mutation handoff cases in internal/api/services/activity_jobs_test.go, internal/workflowclient/mutations_test.go and workers/ingestion/{mutations_test.go,workflows/mutations_test.go} mock persistence and Temporal. They cover enqueue failure before database access, concurrent request conflicts, owned missing-activity errors, database-response retries and exactly one durable analysis/finalizer start without waiting for optional work. Existing finalization cases verify both aggregate branches. tests/integration/activities/mutations_test.go separately verifies an owned tombstone retry preserves its deletion time and still rejects foreign/missing IDs against RAM-backed PostgreSQL. No live Temporal crash/restart is claimed.

Timestamp-extrema cases in internal/recording/xml_timing_test.go cover GPX/TCX source order, reversed clocks, interior extrema, duplicates, sparse/single/untimed samples, native timing preservation and untimed route summaries. TCX lap cases in internal/recording/tcx_laps_test.go use a synthetic two-lap fixture with pauses, distinct timer/elapsed spans, native speed override, weighted HR/cadence/power, calories, zeros, incomplete declarations and running extensions. The two-lap summary is 250 m, 70 s elapsed, 40 s timer, 125,520 J, 150 bpm, 95 rpm and 175 W; average speed is 5.875 m/s from the declared lap averages. Tests/integration/recordings/tcx_test.go separately exercises actual saved stages/checksums and the lap API model on RAM-backed PostgreSQL. The lap UI fixture checks explicit timer/elapsed columns, missing elapsed and zero power. These synthetic cases do not establish private archive replay or historical repair.

## Admin account reprocessing

The user reprocessing HTTP fixtures cover administrator-only reads/writes, disabled accounts, forged role headers and separation of the actor from the requested target user. Service and workflow-client units cover invalid/unknown targets, fixed scope and active-run reuse. Temporal workflow fixtures cover partial failure, progress queries, owner rejection, page continuation, one final publication and waiting for presentation failures. Worker fixtures cover changed selection and owner fences. UI fixtures cover the server admin guard, navigation visibility, generated requests, explicit refresh and honest retained-result states.

The separate tests/integration/tenancy/user_reprocess_test.go case checks owner/deletion/creation-cutoff predicates before a 25-row page and excludes another populated account. Existing source-replacement cases retain the original/edit/selection/deletion guarantees. These fixtures do not claim a live production full-account repair or Temporal restart acceptance.
