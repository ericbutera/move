# Activity map acceptance

The activity-map slice uses the existing matching, matching-summary and climb stages. Matching saves accepted source-window geometry for every run, with separate GPS parts. The existing publishers save whole-layer display availability. A bounded, owner-scoped read returns the base route and both layers from one selected-recording snapshot; it performs no matching or observation projection.

## Native import evidence

An isolated Compose stack imported all 18 committed segment GPXs and the native City Climbing, Lumberjack and chickenleg FIT fixtures through the authenticated upload API and actual Temporal workers. No browser API, geometry or basemap responses were mocked.

| Activity | Saved segment groups | Saved climbs | Base route |
| --- | --- | --- | --- |
| City Climbing 5k | 6, covering 17 runs | 22 | 19,473 vertices in one part |
| Lumberjack 100 | 0 | 17 | 35,794 vertices in three parts |
| chickenleg 5 | 6 | 14 | Saved native route |

The separate RAM-backed SQL suite verifies native City overlay coordinates against each complete accepted source window, grouped run counts, whole-layer point limits, stable reruns and selected-recording identity. Additional cases reject foreign owners and late publication after replacement, and read completed layers while source observation, route-part and effort-point tables are exclusively locked. Unit tests keep mocked API/storage boundaries and small geometry/selection fixtures.

## Browser acceptance

Real Docker Chromium acceptance covers City and Lumberjack activity detail, multiple segment and climb selections, clearing selections, all four basemaps, and preservation of the same canvas and manual zoom. City also passes at 390 by 844 in the dark theme, with a 310 by 384 map, wrapped legends and no horizontal page overflow. Desktop maps are 1,040 by 384. Successful acceptance runs have no browser warnings or errors.

The shared map runtime is also exercised by the fullscreen race viewer: three real FMR attempts, playback, seek-to-pause and rider removal without resetting the selected time or canvas. A retained GPS-free FIT is supplied through an optional read-only upload-volume mount; neither its bytes nor generated artifacts are committed. Its detail page reports no route, empty segment overlays and unavailable climbs.

The standard hooks pass Go formatting/lint/all unit tests, UI audit/peers/lint/types/formatting and 156 Vitest plus seven Node tests, documentation formatting and generated browser-contract freshness. The full separate SQL suite passes against the committed 512 MiB RAM-backed PostgreSQL service.

This closes the activity-map legend and multi-selection interaction slice. It does not close remaining native-lap detail parity, every main-navigation destination, renderer-failure acceptance or full private-archive comparison. Those remain on the ingestion checklist. Earlier complete-DAG and aggregate-barrier evidence is in [live ingestion acceptance](live-ingestion-acceptance.md); the comparison/race workspace record is in [comparison acceptance](comparison-ui-acceptance.md).
