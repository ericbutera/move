# Unfinished activity work

The merged manual-import path is described in the [ingestion contract](specs/activity-ingestion.md). This file contains unfinished work only. The [history findings](reviews/activity-history-import.md) supply source examples; the [lineage](activity-data-lineage.md) shows the affected transforms and future consumers.

## Next code slice

- Fix valid single-session FIT rejection when the optional Activity.NumSessions counter is absent. Preserve rejection of actual multiple sessions or a conflicting supplied count; add a small unit fixture reproducing the sentinel.
- Validate supplied FIT start/end fields against the recorded session/sample context. Handle impossible equal start/end values with a narrow, documented fallback and provenance; retain elapsed/timer/moving distinctions and untimed input. Add focused unit cases before changing stored timing.
- Make filename-only reuploads reuse the source's intended publication/selection instead of creating another unselected full recording. Cover retries, renames, parser upgrades and preserved user edits with unit tests where possible; keep transaction-specific proof optional.

## Decisions before more derived data

- Agree on shared GPS continuity and time-gap rules for route geometry and fallback metrics. Account for recorded speed/cumulative-distance conflicts; retain source observations and avoid inventing paths through gaps. The audit thresholds are screens, not approved filters.
- Agree on elevation initialization/outlier/noise rules and recorded-versus-derived total presentation. Preserve source height and recorded totals separately from any correction.
- Consolidate repeated source/selection metadata without weakening owner/source foreign keys or late-run guards. Choose the authoritative source descriptor and define retention of superseded/unselected recordings. See [duplication and retention](database.md#duplication-and-retention).
- Decide original/provider/user precedence, explicit original-to-provider-ID relations and same-activity overlap handling. Include export-specific units, virtual/indoor context and metadata-only activities. Decide multisession identity, legacy FIT compatibility and the Strava app-upload JSON shape before claiming full-history support.

## Next capabilities

- Implement streaming Garmin/Strava archive entrypoints/extraction and metadata attachment using those decisions. Select actual activity files; do not import monitoring/settings files as rides or buffer a whole archive in memory.
- Add bounded activity route/chart/lap reads and a cached map-renderer image using the saved recording. Choose display tolerances/budgets with measurements; keep matching/training on full supported observations. Do not add interchangeable full-recording copies.
- Add owner-scoped segment definitions, ordered matching, stable repeated-effort windows, selected-effort views and segment analytics. Define direction, timing, tie and route-version behavior before ranks or race playback.
- Add eligible heatmap chunks/tiles, then activity/session training and affected daily fitness history, with explicit context/profile/input versions. Unknown context needs a policy; empty GPS/sensors are valid outcomes.
- Implement public edit/delete/reclassification/reprocess operations and the dependent effort/heatmap/aggregate cleanup. Existing edit columns and preservation rules do not provide those endpoints or screens.
- Complete Strava JSON loading, provider acquisition and account operations through the existing integration boundary. Keep provider credentials/quotas outside Move's activity readers.
- Confirm compatible PostGIS, migrations and API/import-worker versions for an authorized rollout/replay. Verify the actual environment; do not treat the earlier PRs' database-reset or paused-writer notes as current state.

Prefer fixture-based unit tests and mocked worker/API seams. Keep database-specific checks opt-in and defer full upload-to-database/API tests unless a concrete change needs them. The [test map](testing/activity-summary.md) owns existing coverage and commands.
