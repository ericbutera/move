# Native comparison and race acceptance

PR #107 restores Bike's comparison workspace and full-screen race composition while retaining Move's owner-scoped saved API reads. This record covers local Docker acceptance on 2026-11-04; it is not a production rollout or full private-archive import.

## Saved input and outputs

An isolated Compose stack used the current fresh schema, the normal OIDC session and API at browser origin localhost:3001, real Temporal workers and the pinned map renderer. All 18 files from data/segments were uploaded through the segment API, followed by City Climbing 5k, Lumberjack_100 and chickenleg_5 through the manual activity-upload API. The completed runs produced 3 activities, 28 matched attempts and 3,887 saved segment points. No synthetic API or map responses were used in this browser pass.

The static-route normalizer now saves cumulative distance alongside each segment point. Unit fixtures cover all 18 native curves, endpoint totals and monotonic distances. The separate RAM-backed PostgreSQL suite covers publication, duplicate uploads and the authorized route-reader round trip. Matching and the route endpoint share this saved-point reader.

## Browser behavior

Docker Chromium exercised the three FMR attempts from the real City Climbing recording. Desktop comparison rendered the elevation area, all three elapsed-time lines, moving chart dots, route markers, live order, speed differences and heart rate. Playback advanced and seeking paused it. Unit fixtures separately verify exact endpoints, stationary-leader gaps, finish ordering, cadence, real zero, missing sensors and recorded discontinuities.

The race viewer filled the viewport without main navigation. Its cards retained selection order while the comparison table followed live position. Removing a rider preserved the remaining playback time and map instance. Replay restarted at the beginning. All four basemaps loaded without browser warnings; changing them preserved a manually selected zoom. The initial follow view uses Bike's close camera distance. Mobile acceptance at 390 by 844 and desktop acceptance at 1440 by 1000 covered the restored layouts, including the dark theme selected through the account control.

Visual inspection caught and fixed a blank map caused by MapLibre's positioning stylesheet, a narrow-screen grid overflow, a clipped chart, and an overflowing help tooltip. The external Topo and Street styles needed a null-safe numeric road-reference filter. Browser warnings remained fatal throughout acceptance. The final checks produced no browser warnings, errors or application alerts.

Lumberjack's activity detail rendered all 35,794 display vertices across three route parts, 17 climbs, 1,990 chart points and ready lap/signal outputs. It correctly had no matches against these 18 definitions. City's detail rendered 19,473 route vertices, 22 climbs, 1,949 chart points and ready segment/playback/lap/signal outputs. This isolated account had no configured heart-rate thresholds, so zones were explicitly unavailable.

## Remaining scope

This closes the race/comparison telemetry and saved-progress checkpoint. The broader main-navigation/page comparison, activity-detail parity, map overlay selection, remaining achievement/segment capabilities and private-archive acceptance remain on the ingestion checklist. Earlier end-to-end import evidence, including the 1,000-activity aggregate barrier, is recorded separately in [live ingestion acceptance](live-ingestion-acceptance.md).
