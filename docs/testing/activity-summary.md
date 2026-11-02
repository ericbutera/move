# Activity delivery regression map

This branch contains step 1 of the [three-PR delivery series](../activity-data-lineage.md#delivery-series). Coverage listed below is present in this branch. Mocked workflow/API/UI coverage arrives in step 3.

The small adapter fixtures are synthetic. The owner explicitly authorized committing the eight rides and 18 segments in `data/rides` and `data/segments`. `data/recordings.json` pins independently inspected source hashes, counts, sensor values, timing, totals and ordered sample digests. Originals remain exact bytes.

| Producer → output | Tests |
| --- | --- |
| Native/provider sport fields → normalized saved value and independent context | `internal/activity/sport_test.go`. |
| GPX/TCX → ordered samples, nullable sensors, breaks and summary fallbacks | `internal/recording/recording_test.go` and synthetic `testdata`. |
| FIT → samples/laps/events, SI units, recorded totals and format validation | `internal/recording/fit_test.go`. |
| Eight real rides and 18 segments → normalized field/order fidelity | `internal/recording/fixtures_test.go`, using shared fixture assertions and the reviewed source manifest. |

All 26 files are decoder unit fixtures. Step 3 adds mocked worker/API checks; full upload-to-database/API integration is deferred. No matching implementation is implied.

The [history findings](../reviews/activity-history-import.md) identify additional unresolved timing, classification and quality cases. They are follow-up regression requirements, not tests already covered by the fixture set.
