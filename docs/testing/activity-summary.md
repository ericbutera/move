# Activity ingestion test map

Normal checks use unit tests, file fixtures and mocked worker/API boundaries. The two repository transaction/PostGIS test files are tagged `integration`. Local unit checks exclude them unless the RAM-backed test database is configured; default CI uses fixture unit tests and mocked repositories without a database server. Full upload → database → API tests are deferred. This map describes coverage in source, not a claim about production acceptance or a new test run.

## Normal unit coverage

| Producer or decision → result | Test source and scope |
| --- | --- |
| Declared native/provider type → normalized sport/context | [sport_test.go](../../internal/activity/sport_test.go): shared aliases, generic versus specific bike discipline, trainer/virtual/assistance flags and unknown values. Storage reads use the saved activity sport. |
| GPX → ordered samples/summary | [recording_test.go](../../internal/recording/recording_test.go): track name, source offset, sample timing instead of document creation, nullable sensors, breaks and SI derivation. |
| TCX → laps, sensor-only samples and summary | Same unit file and synthetic [TCX](../../internal/recording/testdata/ride.tcx): retained filename, recorded time, GPS-free sensors/laps, distance, timer versus elapsed and missing moving time. |
| FIT → samples/laps/events and validation | [fit_test.go](../../internal/recording/fit_test.go): synthetic binary input, units, recorded totals, virtual fields, missing sensors, boundaries, CRC/truncation/chained/multisession rejection. Known history gaps still need their own fixes/regressions. |
| Real files → normalized field/order fidelity | [fixtures_test.go](../../internal/recording/fixtures_test.go): all eight rides and 18 segments use production decoders and shared fixture assertions. No database, Temporal server or provider is required. |
| Retained original → validated read | [read_test.go](../../internal/storage/bucket/read_test.go): local file-backed bucket, owner/reference/hash/size validation. |
| Load → publication/save/location boundaries | [activities_test.go](../../workers/ingestion/activities_test.go): mocked objects/repositories/geocoder; concrete decoding, one read/publication per attempt, non-retryable invalid content, place skipping and dataset provenance. |
| Named workflow ordering and failures | [activity_test.go](../../workers/ingestion/workflows/activity_test.go): Temporal test environment with mocked Activities; load failure prevents save, save retry does not reload, place failure preserves success. |
| Coordinate → nearest-city label | [geocoder_test.go](../../internal/location/geocoder_test.go): embedded offline GeoNames lookup, without HTTP/provider calls. |
| Owner → list/detail API response | [activities_test.go](../../internal/api/activities_test.go): in-process API with mocked auth/reader, owner forwarding, saved fields, no-store, error/cursor handling and no original URI in summary responses. |
| Saved summary → browser presentation | [activitySummary.test.mjs](../../ui/lib/activitySummary.test.mjs): missing time, supplied offset, zero versus missing metrics and readable normalized labels. Generated contracts/types cover the thin UI's API shape. |

Archive-specific unit tests use tiny generated ZIP/gzip/FIT fixtures and the existing temporary object-store helper:

- Provider fixtures live in [Strava archive tests](../../internal/integrations/strava/archive/extract_test.go) and [Garmin archive tests](../../internal/integrations/garmin/archive/extract_test.go): explicit relations/units, multiline CSV-record cursors, nested-part resume, bounded health-file skips and the optional FIT session counter. [Shared archive tests](../../internal/archive/extract_test.go) cover safe paths, repeatable prepared-file batches, canceled reads and permanent linked reports.
- [Workspace tests](../../internal/archive/workspace_test.go) exercise preparation reuse, publication only after a complete extraction, independent per-execution cleanup, preserved permanent originals, cancellation and unsafe/oversized input rejection. [Lifecycle workflow tests](../../workers/ingestion/workflows/archive_lifecycle_test.go) verify prepare → provider DAG → cleanup on success/failure, cancellation ordering and cleanup retries.
- [Cursor tests](../../internal/archive/cursor_test.go) enforce encoded-byte bounds before the entry-count limit, leave the overflowing entry unread and reject invalid cursors or oversized individual descriptors. [Worker archive tests](../../workers/ingestion/archive_test.go) exercise the same bounded batch contract for both providers through the SDK Activity environment, without heartbeat recovery state.
- [metadata_test.go](../../internal/recording/metadata_test.go): provider names/types, preserved native totals and untimed routes.
- [identity_test.go](../../internal/storage/recordings/identity_test.go): renamed/overlapping publication identity, newer versions and legacy schema identity.
- [stream_test.go](../../internal/storage/bucket/stream_test.go): completed publication, size bounds, failure cleanup and owner/hash validation.
- [archive_test.go](../../workers/ingestion/workflows/archive_test.go): settled cursor/count/report-only continuations, skip-only batches without reports, report failures preventing continuation, encoded-byte/progress guards and individual failures with the exactly-2% threshold. Existing named ActivityImport tests cover the shared per-recording output stages.
- [upload/status tests](../../internal/uploads/archive_test.go): retention before enqueue, duplicate starts, owner isolation completed/expired Temporal status and explicit full replay after a completed execution. [API streaming](../../internal/api/archives_test.go) verifies shared authentication/owner middleware for native tus routes. [Resumable upload unit tests](../../internal/uploads/resumable_test.go) cover interrupted PATCH data, API-instance replacement, saved byte offsets, conflicting offsets, owner isolation, incomplete completion, completion retries and staging cleanup. Browser identity tests cover owner/provider/file fingerprints and upload URL boundaries.

Run the existing `mise run check` entrypoint inside the owning Docker environment for changed files. Count hook-owned formatting, lint, unit tests and contract checks once; do not separately repeat checks already covered. This map does not add another runner or a second check sequence.

## What data/recordings.json is

The owner authorized committing the eight rides and 18 segments under [data](../../data/recordings.json) on 2026-11-02. `data/recordings.json` is a **test expectation manifest**, not runtime activity storage, a database export or another normalized recording store.

It pins each file's exact bytes/hash, counts, source timing/offset/totals, sensor presence, first/last sample values and full ordered sample digest. [Files/Read](../../internal/testutil/fixtures/files.go) load the manifest, reject unlisted fixture additions and verify source bytes; [AssertRecording](../../internal/testutil/fixtures/assertions.go) compares production output with the reviewed facts. `samples_sha256` hashes the ordered supported sample values with derived break flags cleared; boundaries are checked separately.

Initial facts were inspected from raw FIT messages and GPX/TCX XML independently of the production normalizer. Review expected values from the source when adding/changing a fixture. Do not accept the normalizer's current output as its own expected answer. Bulk account archives remain outside the committed fixture selection.

The real selection includes an old ride without HR, partial HR, a nearly ten-hour ride, a GPX MTB label and untimed segment exports with document creation dates. Its TCX has 6,763 samples and only declares Biking, so discipline remains unknown. Sensor-rich, GPS-free and virtual/indoor cases also need the synthetic fixtures; the real files do not replace those cases.

## Optional database checks

| Boundary | Tagged source |
| --- | --- |
| Recording → atomic publication and bounded/spatial reads | [recordings/repository_test.go](../../internal/storage/recordings/repository_test.go): source/output hashes, retry/concurrency, rollback, timestamp precision, windows, route breaks/duplicates, owner isolation and selected-version spatial eligibility. |
| Completed header → activity selection/read | [activities/repository_test.go](../../internal/storage/activities/repository_test.go): repository-only save/retry, late-version protection, preserved edits, stale place guard and nullable-time/owner pagination. It does not call the worker. |

For local database-specific checks, start the committed `test-postgres` service using the same Compose project as the checks container. Its entire PostgreSQL data directory is a bounded 512 MiB tmpfs; it has no data volume or published port. Then run **inside that project's checks container**:

```sh
mise run test:integration
```

The task enables the integration tag for the full Go suite. Helpers use isolated per-test schemas and remove them afterward; ordinary application databases are refused. Default CI does not set `MOVE_TEST_DATABASE_URL`, start a database, or enable the integration tag. Do not add a disk-backed database service to work around the pinned Woodpecker schema's rejection of tmpfs definitions. Database-backed CI needs an explicitly supported RAM-backed runner before it is enabled. Remove the local test service after use; stopping it discards the RAM-backed database. Application PostgreSQL and uploads retain their existing persistent storage. Fixture unit tests and mocked stage tests do not establish full upload/database/API acceptance.

The Go test task has a 90-second task deadline and 60-second per-package test timeout; `ci:check` has a two-minute deadline. These limits fail a slow run instead of silently extending it. Dependency setup, image publication and deployment are outside that check-task deadline; end-to-end CI/CD time still requires measurement on the actual runner. Shared pinned tool/package/compiler caches remain enabled.

## Coverage still needed

[TODO](../TODO.md#next-code-slice) owns the next timing and quality-rule unit cases. Bulk unit tests cover unavailable FIT session counters and filename-independent version identity. The dated [history findings](../reviews/activity-history-import.md) identify GPS/elevation discontinuities, archive metadata/units, overlap and unsupported shapes. Those examples are not already regression coverage or approved correction rules.

Output-stage workflow tests cover sample/detail/summary/route order, summary retry without another decode, and legacy command compatibility. Worker unit fixtures verify that sample loading leaves derived totals absent until the summary stage. Provider archive fixtures live beside each integration. Optional repository tests cover stage ordering, incomplete-selection rejection, repeated stages and exact observation preservation. Archive payload fixtures check encoded bytes, including JSON escaping, against the 128 KiB activity/continuation budget. Browser transfer-options fixtures verify the filename/provider metadata required by tusd.
