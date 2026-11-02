# Activity delivery regression map

This branch contains step 2 of the [three-PR delivery series](../activity-data-lineage.md#delivery-series). Coverage listed below is present in this branch. Mocked workflow/API/UI coverage arrives in step 3.

The small adapter fixtures are synthetic. The owner explicitly authorized committing the eight rides and 18 segments in `data/rides` and `data/segments`. `data/recordings.json` pins independently inspected source hashes, counts, sensor values, timing, totals and ordered sample digests. Originals remain exact bytes.

| Producer → output | Tests |
| --- | --- |
| Native/provider sport fields → normalized saved value and independent context | `internal/activity/sport_test.go`. |
| GPX/TCX → ordered samples, nullable sensors, breaks and summary fallbacks | `internal/recording/recording_test.go` and synthetic `testdata`. |
| FIT → samples/laps/events, SI units, recorded totals and format validation | `internal/recording/fit_test.go`. |
| Eight real rides and 18 segments → normalized field/order fidelity | `internal/recording/fixtures_test.go`, using shared fixture assertions and the reviewed source manifest. |
| Retained original → owner/hash/size-validated read | `internal/storage/bucket/read_test.go`. |
| Typed recording → atomic SQL publication and ordered/spatial queries | `internal/storage/recordings/repository_test.go`: retry, concurrency, rollback, precision, GPS-free data, breaks, current-version selection and owner isolation. |
| Completed header → stable activity selection and summary reads | `internal/storage/activities/repository_test.go`: repository-only save/retry, preserved edits, late-version rejection, stale place guard and nullable-time pagination. |

All 26 files are decoder unit fixtures. Step 3 adds mocked worker/API checks; full upload-to-database/API integration is deferred. No matching implementation is implied.

The small repository tests are tagged `integration` and run only through `mise run test:integration` with an explicit disposable `MOVE_TEST_DATABASE_URL` ending in `_test`. Normal checks and default CI remain unit-only. Per-test schemas isolate transactions and are removed afterward; no application database or external provider is used.

The [history findings](../reviews/activity-history-import.md) identify additional unresolved timing, classification and quality cases. They are follow-up regression requirements, not tests already covered by the fixture set.
