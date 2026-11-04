# Move feature completion

This is the delivery checklist for Bike's activity, segment, comparison, race, leaderboard, achievement, map and heatmap capabilities in Move. Reuse Bike's components and interaction rules, split them to satisfy Move's strict lint rules, and keep generated browser contracts authoritative. Completion requires saved producer output, owner-authorized bounded reads, usable screens and verification. Deployment and historical backfill remain distinct from implementation.

- [x] MOVE-F01 Activity list: saved metrics, sport filtering, infinite scroll, cached map previews and saved achievement highlights.
- [x] MOVE-F02 Activity detail: summaries, editing/deletion, map, native signals and laps, matched efforts, selected effort overlays.
- [x] MOVE-F03 Segment list and detail: import/search/filter/manage definitions, route map, metrics, numbered effort pages and links from activities.
- [x] MOVE-F04 Comparison workspace: bounded selected-effort reads, stable ordered selections, progress-aligned signal/gap charts, route markers and shareable URL.
- [x] MOVE-F05 Race viewer: selected-effort playback, seek/play/pause, Bike's speed multipliers, stable rider cards, live gaps and manual zoom that survives following.
- [x] MOVE-F06 Leaderboards: saved timed standings, explicit ties and populations, numbered pages, date filters and owner isolation; never expose another owner's private activity through a segment.
- [x] MOVE-F07 Personal achievements: saved first/best/improved effort awards, chronological history and activity-list/detail highlights independent of current rank.
- [x] MOVE-F08 Map renderer: dedicated internal Pulumi renderer service, immutable image and secret, ingestion-time cached snapshots, authorized image reads and browser previews using the same light/dark styles as Bike.
- [x] MOVE-F09 Heatmap: dedicated contribution activity, stored eligible routes, bounded metadata and authenticated tiles, sport/date filters, Bike map controls/colors, and edit/delete/replacement invalidation.
- [x] MOVE-F10 Delivery: explicit rebuilds, compact workflow references, one task per Temporal activity, fixture-backed unit tests, generated contracts, strict prek checks and published Move/Pulumi draft PRs.

Local acceptance: Go formatting/lint and all Go tests passed with the disposable PostGIS database, including a native FIT through typed comparison publication. The TypeScript hook passed audit, peer checks, strict lint, types, formatting and unit tests. Generated contracts, Compose and the production UI build passed. Docker Playwright acceptance covered the activity list/detail, segment detail, comparison, race, private leaderboards, achievements and heatmap with zero browser warnings/errors. Browser API/basemap/image responses were explicit synthetic fixtures; the screenshot worker was mocked in repository tests. No production import, renderer activation or historical backfill is claimed.

Review: [Move #75](https://github.com/ericbutera/move/pull/75) and [Pulumi #146](https://github.com/ericbutera/pulumi-iac/pull/146). The renderer requires its immutable image/token configuration during an authorized rollout.

# Unfinished activity work

The merged manual-import path is described in the [ingestion contract](specs/activity-ingestion.md). The remainder tracks unfinished ingestion work; the completed feature checklist above is retained as the local acceptance record. The [history findings](reviews/activity-history-import.md) supply source examples; the [ingestion spec](specs/activity-ingestion.md) shows the affected transforms and future consumers.

## Activity list and detail roadmap

Deliver each slice through source -> saved data -> bounded API -> screen. The ingestion spec now defines timing selection, saved continuity/progress, elevation preservation, source authority/retention and history-shape boundaries. Address the [export validation findings](reviews/activity-normalization-validation.md) below before accepting normalization as ready for historical activity screens. Saved signals, native lap reads and segment matching now have producers; validate their rollout and reprocess retained originals explicitly. List previews, private segment analytics and heatmaps are implemented above. Climbs, configured zones and the normalization refinements below remain separate work. Apply the shared delivery requirements below to each producer; these are several PRs, not one card-population PR.

### Normalization adjustments from export validation

- [ ] Calibrate the contextual progress tolerance against independently reviewed motion windows, including coarse/quantized counters, stopped GPS drift and genuine acceleration. Use saved interval provenance and uncertainty; do not rescale corrected progress to a native total or count counter catch-up twice.

- [ ] Define chart time-axis handling for samples just outside native bounds, repeated/reversed timestamps and untimed input. Use the saved progress parts and 120-second progress observation budget; set any stricter sensor/display/traversal intervals explicitly. Map continuity alone does not authorize interpolation or time-in-zone accumulation through long gaps. Keep the approved route thresholds until a separate rule change is reviewed.
- [ ] Investigate the producer/schema meaning of repeated unsupported speed readings, including 64.536 m/s. Normalization preserves them but excludes speeds above 45 m/s from corrected progress and derived peaks; calibrate any later sport/sensor-specific quality model separately.
- [ ] Retain verified provider-original relations independently of native measurement snapshots and define late metadata enrichment. Cover Garmin-first/Strava-first imports, user edits, conflicting context, owner/source foreign keys and late-run/deletion guards; twelve shared native sources require CSV evidence for virtual context.

### Further saved signal and lap improvements

- [ ] Extend the typed lap schema, native decoders and write/read mappings to retain native titles/indexes where present, timing/distance and any additional native lap declarations. Current average speed/heart-rate/max-heart-rate fields are already retained. Preserve native values; define deterministic display labels and supported fallback rollups with provenance. Do not invent explicit laps for sources without them.
- [ ] Consider extrema-preserving display reduction after measurement. Current chart labels explicitly describe shown peaks; authoritative activity summaries remain separate.
- [ ] Connect ride-signal controls and lap cards to the saved outputs, preserving untimed, no-route, sparse-sensor and no-lap outcomes. Include the slice's invalidation, backfill and native-backed verification below.

### Activity list previews and units

- [ ] Measure saved-preview response/image budgets and extend the renderer contract to multipart snapshots. Disconnected routes currently retain their separate-part sketch; never draw invented bridges.
- [ ] Define bounded detail-map geometry/window and selected-overlay reads with source-sample correspondence. Keep full observations available to ingestion and matching without sending whole recordings to the browser.
- [ ] Connect rider unit preferences consistently across list metrics, detail cards, charts and tooltips while keeping persisted/API measurements in SI units.

### Climbs

- [ ] Approve climb grade/category and minimum-size rules using saved saved continuity/progress and the spec's elevation-preservation policy; validate any later elevation correction separately. Derive climbs from full supported observations during ingestion.
- [ ] Persist stable climb IDs, activity-wide sequence numbers, source-sample windows and metrics with concrete input identity and provenance. Serve bounded summaries and selected-climb overlay geometry, retaining window boundaries in the contract; do not calculate climbs in the detail page.
- [ ] Connect shared numbered pagination and climb selections to route overlays. Preserve stable numbering across pages and valid completed-with-no-climbs outcomes.

### Heart-rate zone distribution

- [ ] Add athlete heart-rate zone configuration with effective dates and saved configuration snapshots and record the applied zone snapshot and provenance for each result.
- [ ] Calculate time in zones during ingestion from full timed sensors using explicit gap, interval and zone-boundary policies. Define the share denominator and handling of unclassified/missing intervals; persist durations, shares and ranges.
- [ ] Return no zone rows when thresholds or usable timed heart rate are missing. Do not infer physiology or replace missing measurements with zero. Define when profile changes rebuild historical results and connect the card to completed saved outputs.

### Segment definitions and matching

- [ ] Add ordered matching against full observations, with direction, saved continuity/progress, timing and fixed-route rules. Do not use estimated or gapped progress as verified effort/rank/achievement evidence. Persist stable effort IDs and distinct repeated traversals with source-sample bounds, duration/distance/ascent/grade and a stable traversal index.
- [ ] Handle segment definition/route changes and deletion by invalidating affected efforts and their dependent outputs, including matches on previously imported activities.

### Segment analytics and achievements

The initial owner-private standings, chronological earned awards and playback are implemented by the feature-surface work above. Future public sharing and additional analytics populations require their own privacy and timing contracts.

- [ ] Define explicit public sharing/consent before any cross-owner segment population. Current standings and comparisons are private to the authenticated owner.
- [ ] Extend saved all-time standings to additional period populations only with explicit rules; date filters currently select attempts while ranks remain all-time.

### Shared delivery requirements

- [ ] Extend the typed serving contracts with per-list page envelopes/cursors or separate paged endpoints, concrete input identities and per-capability completion/availability states. Distinguish completed-with-no-results from not processed, pending or failed. Preserve null sensors and non-null empty arrays.
- [ ] Resolve ownership and the selected recording consistently across summary, route and analysis reads. Bind cursors to their activity, recording and ordering/filter context so pagination cannot mix outputs during reprocessing.
- [ ] Wire each producer into the existing Temporal DAG using compact references, idempotent output writes, explicit stage dependencies and recording/checksum and deletion guards. Publish only completed matching outputs. Define failure behavior so an unavailable optional analysis does not unnecessarily hide a valid saved activity.
- [ ] Include backend invalidation with the first populated output. Map sport/training-race edits, recording replacement, profile changes and deletion to the outputs that actually depend on them; extend the dependency map as effort/climb/zone/chart/fitness/heatmap producers arrive.
- [ ] Extend generated React Query invalidation to /activities/{id}/analysis and any new paged/overlay/preview reads. Clear or refetch affected cached pages and selections after edits, deletion and completed reprocessing.
- [ ] Implement an explicit bounded backfill/reprocessing path for each slice, with explicit targets, retry/idempotency and deletion guards. Rebuild projection-only changes from saved observations; reprocess retained originals for newly decoded lap fields. Do not rely on GET or fabricate recovered history.
- [ ] Add native fixture-backed populated coverage alongside existing empty-data and synthetic presentation cases. Verify exact values, order, gaps, pagination, ownership and retries across source -> saved projection -> bounded API -> card, retaining no-route, untimed, sparse-sensor and no-lap cases.
- [ ] Verify the detail cards against actual saved fixture outputs before claiming the new pipeline works. Distinguish fixture evidence, authorized live import/backfill and deployment; populated synthetic cards alone do not prove ingestion.

## Follow-up ingestion implementations

- [ ] Calibrate and validate a separate elevation initialization/outlier/noise correction model against representative native fixtures. Preserve source heights, native totals and uncorrected fallback provenance; publish corrected results separately with concrete source and input references.
- [ ] Implement the spec's multisession parent/session model, vendor-owned app-upload JSON decoder and metadata-only provider publication before claiming full-history support.
- [ ] Implement an explicit validated Garmin original-to-provider identity relation before applying summary metadata; preserve export-specific units and conflicting original/provider evidence.

## Other capabilities and rollout

- [ ] Exercise retained archive imports during an authorized rollout before expanding list/detail screens. Garmin summary-to-original association remains unimplemented; native values are imported without guessed edits. Strava JSON and metadata-only activities are reported as unsupported. Persistent archive import history/progress beyond Temporal retention remains unfinished. Apply the companion archive-worker/workspace mounts during the authorized rollout. Verify preparation, read-only batches and cleanup on success/failure/cancellation while retaining the original ZIP forever. Define operator/sweeper handling for forced termination and abandoned workspaces; no sweeper exists. Add retention cleanup for abandoned tus transfers and completed staging whose browser cleanup was interrupted.
- [ ] Add configured training/profile models and validate their authorized rollout/backfill. The initial estimated cycling load and daily history remain distinct from configured physiology. Owner-private heatmaps follow Bike's current unknown-context policy.
- [ ] Complete Strava JSON loading, provider acquisition and account operations through the existing integration boundary. Keep provider credentials/quotas outside Move's activity readers.
- [ ] Confirm compatible PostGIS, migrations and API/import-worker versions for an authorized rollout/replay. Verify the actual environment; do not treat the earlier PRs' database-reset or paused-writer notes as current state.
- [ ] Reprocess existing recordings explicitly for newly introduced summary fields.

Prefer fixture-based unit tests and mocked worker/API seams. Keep database-specific checks opt-in and defer full upload-to-database/API tests unless a concrete change needs them. The [test map](testing/activity-summary.md) owns existing coverage and commands.

## Follow-up after activity rebuilding and fitness

- Validate the explicit replacement and independent analysis workflows in an authorized rollout; reprocess retained originals deliberately. Permanent live reprocessing progress and a history-wide native-reprocessing UI remain separate work.
- Validate fitness backfill, one post-ride update before segments, one update per archive, and the single daily UTC parent across tracked owners against actual saved activities before claiming production history. Athlete threshold/profile configuration and configured heart-rate zones remain unfinished; the initial load model is explicitly estimated.
- Keep Strava acquisition/account work with its integration owner. New provider inputs continue to use the shared source-publication DAG.

## Strava rollout acceptance

- Deploy the companion integration-service acquisition/verification contract and compatible Move migrations/API/import worker only after authorization. Provision the typed app registration, mTLS principals and HTTPS return URL externally. Verify real browser consent, first-connect 30-day import, create/update, provider-confirmed activity deletion, deauthorization, local disconnect/reconnect and restart recovery. Imported activities stay visible after disconnect; originals remain retained. Source and fixture checks are not runtime acceptance. See [the integration contract](strava-integration.md).

## Multipart snapshot follow-up

- [x] Render multipart list previews with Bike's detailed light/dark basemaps. Move owns the worker, preserves disconnected paths, uses Bike's wide card framing and starts the renderer with Compose's app profile.

Acceptance (2026-11-04): strict Go and TypeScript hooks, Compose, documentation and generated contracts passed. [Move #79](https://github.com/ericbutera/move/pull/79) and [Pulumi #149](https://github.com/ericbutera/pulumi-iac/pull/149) are merged; [release 545](https://ci.nibelheim.dev/repos/10/pipeline/545/2) completed checks, publication of all four images and deployment without warning/error diagnostics. The local rebuild preserved all three activities and generated four saved images for the two routed activities (light/dark, 2000 by 600 pixels). A real authenticated Docker browser verified both themes, CSS loading and client navigation at localhost:3001 with zero browser warnings/errors. The activity without GPS keeps its no-route state. These local records are not production history acceptance. The responsive image/first-preview loading correction is in [Move #78](https://github.com/ericbutera/move/pull/78).
