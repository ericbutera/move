# First activity delivery regression map

The small adapter fixtures are synthetic. On 2026-11-02 the user explicitly authorized committing the eight real rides and 18 segments in `data/rides` and `data/segments` for fixture-based coverage. No database exports or external provider calls are used.

| Producer → saved data → reader | Regression proof |
| --- | --- |
| Source type fields → shared classification → public category | `internal/activity/sport_test.go` checks native/provider bike aliases, generic Ride versus road/MTB, trainer/virtual/assistance flags and unknown values. The normalized sport is persisted in `activities.sport`. |
| GPX → ordered recording + summary | `internal/recording/recording_test.go`: track name, source offset, first sample time instead of document creation, nullable sensors, segment breaks and SI derivation. |
| TCX → recording + summary | Same file and `testdata/ride.tcx`: retained filename stem, recorded 08:00, GPS-free laps/sensors, recorded distance, timer versus elapsed and unknown moving time. |
| FIT → recording + summary | `internal/recording/fit_test.go`: encoded synthetic activity, SI totals, virtual facts, missing sensors, explicit events/laps, CRC/truncation/multisession/chained rejection. |
| RawActivity → completed normalized rows | `internal/storage/recordings/repository_test.go`: independent source/normalized hashes, concurrent retry idempotence, all-or-nothing rollback, nanosecond precision, bounded sample reads, route breaks/duplicates, current-version spatial queries and owner isolation. Original validation stays in `internal/storage/bucket/read_test.go`. |
| Load → Save → ResolveLocation | `workers/ingestion/activities_test.go` and `workflows/activity_test.go`: concrete loaders, one decode/publication, load failure prevents save, save retry does not reload, location failure preserves workflow success. |
| Real ride/segment files → normalized values | `internal/recording/fixtures_test.go`: all eight rides and 18 segments use the production decoders with fixture assertions for complete ordered sample values, source timing, sensors, breaks and summary fields. These are file-backed unit tests; database, worker and API boundaries are tested separately. |
| Coordinates → saved place | `internal/location/geocoder_test.go`: Bike's offline GeoNames city labels; worker tests omit virtual/indoor/GPS-free locations. |
| Save → PostgreSQL → list/detail | `internal/storage/activities/repository_test.go`: fresh baseline, real loader/output/save, retry idempotence, late-version rejection, preserved user edits, stale place rejection, two-owner isolation and nullable-time keyset pages. Requires an explicitly supplied disposable `MOVE_TEST_DATABASE_URL`; otherwise skipped. |
| Authenticated reads → browser contract | `internal/api/activities_test.go`: saved title, no-store responses, authenticated owner, 401/404, invalid cursor and no object-URI exposure. Generated OpenAPI/TypeScript and existing UI type/lint checks cover the thin list/detail components. |

The existing hooks run Go formatting/lint/tests, UI lint/types/format, documentation formatting and generated-contract freshness. Full suites remain CI's default; the workspace check policy counts hook-owned checks once.

## Real fixtures facts and execution

`data/recordings.json` pins file sizes/hashes, source sample counts, sensor presence, first/last samples, session start/end/offset, recorded totals, laps/events and an ordered full-sample digest. Initial facts were inspected directly from FIT protocol messages and GPX/TCX XML, independently of the production normalizer. The sample digest encodes each sample as one JSON line in field order with its derived break flag cleared; pause/track boundaries are checked separately. Review source facts when changing a fixture, rather than accepting the current parser output as its own expected result. The loader rejects fixture files missing from the manifest.

The real fixtures include a 2020 ride with no heart-rate samples, partial HR recordings, a nearly ten-hour ride, the Strava GPX mountain-biking label and untimed segment exports with document creation dates. Power/cadence, virtual/indoor and GPS-free cases remain in synthetic fixtures because these real files do not contain them. The real TCX contains 6,763 samples and declares only Biking; its saved sport stays ride with unknown discipline. The synthetic TCX fixture remains required for GPS-free lap/sensor coverage.

The Go prek hook also selects changes in either fixture directory or its manifest. Normal checks run unit tests with real file fixtures and mocked worker/API seams. The small repository transaction/PostGIS checks are tagged `integration` and run only through `mise run test:integration` with an explicitly supplied disposable `MOVE_TEST_DATABASE_URL` ending in `_test`. They use isolated per-test schemas and preserve application databases. Full upload-to-database/API tests are deferred. The default CI pipeline does not provision a test database or enable the integration tag.

The [storage design](../specs/activity-storage.md) retains the flowchart, size comparisons and implemented typed PostgreSQL/PostGIS layout. The tests cover storage publication and spatial/sample queries; segment matching remains unimplemented.

The [full-history import findings](../reviews/activity-history-import.md) record additional parser, timing, GPS, elevation and archive-metadata gaps found in the owner’s extracted Strava/Garmin history. Those cases are follow-up regression requirements, not tests already covered by this fixture set.
