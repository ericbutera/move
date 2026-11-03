# Unfinished activity work

The merged manual-import path is described in the [ingestion contract](specs/activity-ingestion.md). This file contains unfinished work only. The [history findings](reviews/activity-history-import.md) supply source examples; the [ingestion spec](specs/activity-ingestion.md) shows the affected transforms and future consumers.

## Next code slice

- Validate supplied FIT start/end fields against the recorded session/sample context. Handle impossible equal start/end values with a narrow, documented fallback and provenance; retain elapsed/timer/moving distinctions and untimed input. Add focused unit cases before changing stored timing.

## Decisions before more derived data

- Agree on shared GPS continuity and time-gap rules for route geometry and fallback metrics. Account for recorded speed/cumulative-distance conflicts; retain source observations and avoid inventing paths through gaps. The audit thresholds are screens, not approved filters.
- Agree on elevation initialization/outlier/noise rules and recorded-versus-derived total presentation. Preserve source height and recorded totals separately from any correction.
- Consolidate repeated source/selection metadata without weakening owner/source foreign keys or late-run guards. Choose the authoritative source descriptor and define retention of superseded/unselected recordings. See [duplication and retention](specs/activity-ingestion.md#identity-reprocessing-and-repeated-storage).
- Decide original/provider/user precedence, explicit original-to-provider-ID relations and same-activity overlap handling. Include export-specific units, virtual/indoor context and metadata-only activities. Decide multisession identity, legacy FIT compatibility and the Strava app-upload JSON shape before claiming full-history support.

## Next capabilities

- Exercise retained archive imports during an authorized rollout before expanding list/detail screens. Garmin summary-to-original association remains unresolved; native values are imported without guessed edits. Strava JSON and metadata-only activities are reported as unsupported. Persistent archive import history/progress beyond Temporal retention remains unfinished. Apply the companion archive-worker/workspace mounts during the authorized rollout. Verify preparation, read-only batches and cleanup on success/failure/cancellation while retaining the original ZIP forever. Define operator/sweeper handling for forced termination and abandoned workspaces; no sweeper exists. Add retention cleanup for abandoned tus transfers and completed staging whose browser cleanup was interrupted.
- Add bounded activity chart/lap reads and a cached map-renderer image using the saved recording. Choose display tolerances/budgets with measurements; keep matching/training on full supported observations. Do not add interchangeable full-recording copies.
- Add owner-scoped segment definitions, ordered matching, stable repeated-effort windows, selected-effort views and segment analytics. Define direction, timing, tie and route-version behavior before ranks or race playback.
- Add eligible heatmap chunks/tiles, then activity/session training and affected daily fitness history, with explicit context/profile/input versions. Unknown context needs a policy; empty GPS/sensors are valid outcomes.
- Implement public reprocessing and dependent effort/heatmap/aggregate cleanup when those projections exist. Edit/delete and sport/training/race classification are supported; connect their future invalidation before serving derived results.
- Complete Strava JSON loading, provider acquisition and account operations through the existing integration boundary. Keep provider credentials/quotas outside Move's activity readers.
- Confirm compatible PostGIS, migrations and API/import-worker versions for an authorized rollout/replay. Verify the actual environment; do not treat the earlier PRs' database-reset or paused-writer notes as current state.

Prefer fixture-based unit tests and mocked worker/API seams. Keep database-specific checks opt-in and defer full upload-to-database/API tests unless a concrete change needs them. The [test map](testing/activity-summary.md) owns existing coverage and commands.

## Bike activity presentation

- Connect enhanced map-renderer basemaps, chart/lap reads and unit preferences. Reprocess existing recordings explicitly for the new summaries.

## Next PR: populate the activity-detail cards

- Replace the empty ActivityAnalysis service response with owner-authorized repository reads keyed by the selected recording and projection version. Keep all response fields typed, and preserve null sensors and non-null empty arrays. Add SQL-level limits/cursors for lap, segment and climb lists and connect the shared numbered controls; never fetch whole histories and trim them in Go or the browser.
- Ride signals: add a named CreateActivityViews ingestion stage and persist bounded display points with elapsed time, SI measurements, source sample numbers and explicit discontinuities. Agree on continuity and display reduction rules and budgets with measurements. Preserve full observations for matching/training; GET must read saved projections without parsing or generating them.
- Laps: persist and expose native lap titles/indexes, elapsed/distance and average speed/heart-rate/max-heart-rate fields. The current recording_laps storage only has timing/distance/elevation totals; extend its typed schema and decoder/write/read mapping. Define any supported fallback rollups with provenance, then add a bounded selected-recording lap reader.
- Segments: add owner-scoped definitions and versioned ordered matching. Persist stable effort IDs and repeated traversals with source-sample bounds, duration/distance/ascent/grade and rank fields. Add bounded readers and connect selections to route overlays; segment pages/building, comparison and achievement producers remain separate capabilities.
- Climbs: port and approve Bike's climb rules for continuity, elevation noise, grade/category and minimum size. Persist stable climb windows and metrics from full observations during ingestion, then serve bounded summaries and overlay geometry; do not calculate climbs in the detail page.
- Zone distribution: add athlete heart-rate zone configuration with effective/profile versions, record the applied zone snapshot, and calculate time in zones during ingestion using explicit timed-sensor and gap policies. Persist durations/shares/ranges with provenance. Missing thresholds or heart rate must produce no zone rows, not inferred physiology or zero measurements.
- Wire the new producers into the Temporal DAG with compact references and stale-version/deletion fencing. Connect sport/training-race edits and delete to affected effort/climb/zone/chart/fitness/heatmap invalidation once those outputs exist. Plan explicit backfill/reprocessing of retained recordings and expose only completed matching projection versions.
- Replace the empty-data fixtures with native fixture-backed populated cases across source -> saved projection -> bounded API -> card, while retaining no-route, untimed, sparse-sensor and no-lap outcomes. Verify the detail page against those saved outputs before claiming the new pipeline works.
