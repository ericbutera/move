# Unfinished activity work

The merged manual-import path is described in the [ingestion contract](specs/activity-ingestion.md). This file contains unfinished work only. The [history findings](reviews/activity-history-import.md) supply source examples; the [ingestion spec](specs/activity-ingestion.md) shows the affected transforms and future consumers.

## Activity list and detail roadmap

Deliver each slice through source -> saved data -> bounded API -> screen. The ingestion spec now defines timing selection, continuity/progress version 2, elevation preservation, source authority/retention and history-shape boundaries. Address the [export validation findings](reviews/activity-normalization-validation.md) below before accepting normalization as ready for historical activity screens. Deliver saved signals and laps next. Follow with list previews, climbs, configured zones and segment matching/analytics as separate slices. Apply the shared delivery requirements below to each producer; these are several PRs, not one card-population PR.

### Normalization adjustments from export validation

- [ ] Calibrate the contextual progress tolerance against independently reviewed motion windows, including coarse/quantized counters, stopped GPS drift and genuine acceleration. Use saved interval provenance and uncertainty; do not rescale corrected progress to a native total or count counter catch-up twice.

- [ ] Define chart time-axis handling for samples just outside native bounds, repeated/reversed timestamps and untimed input. Use the saved progress parts and 120-second progress observation budget; set any stricter sensor/display/traversal intervals explicitly. Map continuity alone does not authorize interpolation or time-in-zone accumulation through long gaps. Keep the approved route thresholds until a separate versioned change is reviewed.
- [ ] Investigate the producer/schema meaning of repeated unsupported speed readings, including 64.536 m/s. Version 2 preserves them but excludes speeds above 45 m/s from corrected progress and derived peaks; calibrate any later sport/sensor-specific quality model separately.
- [ ] Retain verified provider-original relations independently of native measurement snapshots and define late metadata enrichment. Cover Garmin-first/Strava-first imports, user edits, conflicting context, owner/source foreign keys and late-run/deletion guards; twelve shared native sources require CSV evidence for virtual context.

### Next delivery: saved signals and laps

- [ ] Add a named CreateActivityViews ingestion stage that reads full saved observations and persists bounded display points with elapsed time, SI measurements, source sample numbers and explicit discontinuities. Reuse saved version 2 edge decisions and corrected progress, including source indexes, gaps and estimated flags and choose display tolerances and point/byte budgets with measurements. Preserve full observations for matching/training.
- [ ] Replace the empty chart/lap portions of ActivityAnalysis with owner-authorized repository reads for the selected recording and completed projection version. GET must read saved projections without parsing originals, generating output or repairing missing data.
- [ ] Extend the typed lap schema, native decoders and write/read mappings to retain native titles/indexes where present, timing/distance and average speed/heart-rate/max-heart-rate fields. Preserve native values; define deterministic display labels and supported fallback rollups with provenance. Do not invent explicit laps for sources without them.
- [ ] Define the lap duration_seconds contract and average-speed denominator explicitly. Keep elapsed, timer and moving duration distinct; TCX TotalTimeSeconds is timer duration.
- [ ] Add a bounded selected-recording lap reader with deterministic ordering, SQL-level limits/cursors and the shared numbered pagination controls. Do not load every lap and trim in Go or the browser.
- [ ] Keep chart Peak/Top speed labels consistent with saved authoritative summaries. Do not recalculate those advertised values from reduced display points; define extrema-preserving display reduction if required for the chart.
- [ ] Connect ride-signal controls and lap cards to the saved outputs, preserving untimed, no-route, sparse-sensor and no-lap outcomes. Include the slice's invalidation, backfill and native-backed verification below.

### Activity list previews and units

- [ ] Add CreatePreviewImage using the saved route display projection, bounds and style/renderer version. Persist a cached map-renderer image/reference and serve it through owner-authorized reads; do not render or repair previews on list GET.
- [ ] Replace each list card's full route-geometry request and browser SVG reduction with the saved preview. Preserve disconnected parts, valid no-route outcomes and distinct unavailable/error states; measure response and image budgets.
- [ ] Define bounded detail-map geometry/window and selected-overlay reads with source-sample correspondence. Keep full observations available to ingestion and matching without sending whole recordings to the browser.
- [ ] Connect rider unit preferences consistently across list metrics, detail cards, charts and tooltips while keeping persisted/API measurements in SI units.

### Climbs

- [ ] Approve climb grade/category and minimum-size rules using saved continuity/progress version 2 and the spec's elevation-preservation policy; validate any later elevation correction separately. Derive climbs from full supported observations during ingestion.
- [ ] Persist stable climb IDs, activity-wide sequence numbers, source-sample windows and metrics with input/algorithm versions. Serve bounded summaries and selected-climb overlay geometry, retaining window boundaries in the contract; do not calculate climbs in the detail page.
- [ ] Connect shared numbered pagination and climb selections to route overlays. Preserve stable numbering across pages and valid completed-with-no-climbs outcomes.

### Heart-rate zone distribution

- [ ] Add athlete heart-rate zone configuration with effective/profile versions and record the applied zone snapshot and provenance for each result.
- [ ] Calculate time in zones during ingestion from full timed sensors using explicit gap, interval and zone-boundary policies. Define the share denominator and handling of unclassified/missing intervals; persist durations, shares and ranges.
- [ ] Return no zone rows when thresholds or usable timed heart rate are missing. Do not infer physiology or replace missing measurements with zero. Define when profile changes rebuild historical results and connect the card to completed saved outputs.

### Segment definitions and matching

- [ ] Add owner-scoped segment definitions and a usable input path. Keep full segment pages/building and comparison as separate deliveries; fixture definitions can support the initial matching slice.
- [ ] Add versioned ordered matching against full observations, with direction, saved continuity/progress, timing and route-version rules. Do not use estimated or gapped progress as verified effort/rank/achievement evidence. Persist stable effort IDs and distinct repeated traversals with source-sample bounds, duration/distance/ascent/grade and a stable traversal index.
- [ ] Add bounded owner-authorized effort readers, SQL-level limits/cursors and shared numbered controls. Connect effort selections to bounded route overlays without copying full recordings.
- [ ] Handle segment definition/route changes and deletion by invalidating affected efforts and their dependent outputs, including matches on previously imported activities.

### Segment analytics and achievements

- [ ] Define comparison populations, timing/tie rules and the meaning of personal and overall rank before implementing ranking. Owner-scoped definitions do not authorize cross-user visibility.
- [ ] Add separate CreateEffortViews / SegmentAnalytics producers for saved ranks and period summaries. Keep rank fields null until their producer exists; matching alone must not claim ranking results.
- [ ] Add achievement producers and connect saved highlights to activity-list cards. Keep segment comparison/race playback as a separate capability with explicit input/version dependencies.

### Shared delivery requirements

- [ ] Extend the typed serving contracts with per-list page envelopes/cursors or separate paged endpoints, projection versions and per-capability completion/availability states. Distinguish completed-with-no-results from not processed, pending or failed. Preserve null sensors and non-null empty arrays.
- [ ] Resolve ownership and the selected recording/version consistently across summary, route and analysis reads. Bind cursors to their activity, recording, projection version and ordering/filter context so pagination cannot mix outputs during reprocessing.
- [ ] Wire each producer into the existing Temporal DAG using compact references, idempotent output writes, explicit stage dependencies and stale-version/deletion fencing. Publish only completed matching output versions. Define failure behavior so an unavailable optional analysis does not unnecessarily hide a valid saved activity.
- [ ] Include backend invalidation with the first populated output. Map sport/training-race edits, recording replacement, profile changes and deletion to the outputs that actually depend on them; extend the dependency map as effort/climb/zone/chart/fitness/heatmap producers arrive.
- [ ] Extend generated React Query invalidation to /activities/{id}/analysis and any new paged/overlay/preview reads. Clear or refetch affected cached pages and selections after edits, deletion and completed reprocessing.
- [ ] Implement an explicit bounded backfill/reprocessing path for each slice, with target versions, retry/idempotency and deletion guards. Rebuild projection-only changes from saved observations; reprocess retained originals for newly decoded lap fields. Do not rely on GET or fabricate recovered history.
- [ ] Add native fixture-backed populated coverage alongside existing empty-data and synthetic presentation cases. Verify exact values, order, gaps, pagination, ownership and retries across source -> saved projection -> bounded API -> card, retaining no-route, untimed, sparse-sensor and no-lap cases.
- [ ] Verify the detail cards against actual saved fixture outputs before claiming the new pipeline works. Distinguish fixture evidence, authorized live import/backfill and deployment; populated synthetic cards alone do not prove ingestion.

## Follow-up ingestion implementations

- [ ] Calibrate and validate a separate elevation initialization/outlier/noise correction model against representative native fixtures. Preserve source heights, native totals and uncorrected fallback provenance; publish corrected results separately with explicit versions.
- [ ] Implement the spec's multisession parent/session model, targeted legacy FIT compatibility, vendor-owned app-upload JSON decoder and metadata-only provider publication before claiming full-history support.
- [ ] Implement an explicit validated Garmin original-to-provider identity relation before applying summary metadata; preserve export-specific units and conflicting original/provider evidence.

## Other capabilities and rollout

- [ ] Exercise retained archive imports during an authorized rollout before expanding list/detail screens. Garmin summary-to-original association remains unimplemented; native values are imported without guessed edits. Strava JSON and metadata-only activities are reported as unsupported. Persistent archive import history/progress beyond Temporal retention remains unfinished. Apply the companion archive-worker/workspace mounts during the authorized rollout. Verify preparation, read-only batches and cleanup on success/failure/cancellation while retaining the original ZIP forever. Define operator/sweeper handling for forced termination and abandoned workspaces; no sweeper exists. Add retention cleanup for abandoned tus transfers and completed staging whose browser cleanup was interrupted.
- [ ] Add eligible heatmap chunks/tiles, then activity/session training and affected daily fitness history, with explicit context/profile/input versions. Unknown context needs a policy; empty GPS/sensors are valid outcomes.
- [ ] Complete Strava JSON loading, provider acquisition and account operations through the existing integration boundary. Keep provider credentials/quotas outside Move's activity readers.
- [ ] Confirm compatible PostGIS, migrations and API/import-worker versions for an authorized rollout/replay. Verify the actual environment; do not treat the earlier PRs' database-reset or paused-writer notes as current state.
- [ ] Reprocess existing recordings explicitly for newly introduced summary fields.

Prefer fixture-based unit tests and mocked worker/API seams. Keep database-specific checks opt-in and defer full upload-to-database/API tests unless a concrete change needs them. The [test map](testing/activity-summary.md) owns existing coverage and commands.
