# Ingestion repair checklist

This is the ordered completion checklist for the 2026-11-04 ingestion/calculation and Bike parity review. The surface-delivery record below describes earlier implementation and synthetic presentation acceptance; it does **not** establish end-to-end data completeness. The [ingestion contract](specs/activity-ingestion.md) remains the architecture authority. Each unchecked item needs its producer, invalidation, bounded reads and exact fixture evidence before closure. Deployment and historical repair are separate operations.

The operating model is one-time bulk/archive or Strava backfill imports, plus individual manual uploads and Strava updates. Retained originals, source SHA-256, stable activity IDs and saved recording IDs already identify the work. Fix those relationships directly. Do not add capture versions, reconciliation jobs, repair ledgers or another coordination workflow.

## 1. Publication ownership and data safety

- [x] ING-01 Move aggregate publication to the enclosing import. Manual/live imports, explicit analysis rebuilds and native reprocessing finalize once; archive and first-connect Strava parents finalize once after their paged children settle, including partial failure. One shared ActivityImport writes load/matching facts without publishing owner history. Optional charts/maps do not delay the aggregate barrier. Unit fixtures cover a 1,000-activity Strava backfill over 40 logical pages, continuation arguments, failure and stage ordering; this is SDK evidence, not a live Temporal replay.
- [x] ING-02 Remove per-activity standings/award rebuilds from segment matching and per-history-row publication from segment-definition rebuilding. Publish once after matching pages settle, including partial rebuild failure. Reuse the existing domain workflows; add no generic coordinator, ledger or manual pipeline counters.
- [x] ING-03 Enforce the agreed source-selection contract: duplicate SHA protection and row locking preserve explicit reprocessing, user edits and tombstones. Distinct provider captures deliberately follow delivery order under the one-time batch/single-update model; the SQL fixture pins that behavior and retained originals. SHA is content identity, not chronology. Arbitrarily out-of-order distinct captures remain unsupported; no capture-version or reconciliation model is added.
- [x] ING-04 Accept sport edits and deletion in their entry workflows before database invalidation. Retry the owned mutation on database failure, durably start the existing analysis/finalization child, and publish both fitness and segment aggregates once per operation. Concurrent mutations return a retryable conflict; cosmetic edits stay direct. An owned existing tombstone succeeds on deletion retry. Mocked API/client/worker/workflow cases cover enqueue failure, lost database responses and one downstream handoff; the separate SQL fixture verifies tombstone retry and owner isolation. This is not live Temporal restart acceptance.
- [x] ING-05 Clear only the changed recording's outputs through existing indexed recording/activity links and foreign-key cascades. Do not lock segment definitions or delete other activities' ranks/awards during per-activity cleanup. Retain sources and hashes; preserve other saved history until the enclosing finalizer refreshes it once. Fixtures cover sport edits, replacement, deletion, surviving-history refresh, and deletion while another transaction holds segment/other-effort locks. This is lock-isolation evidence, not an import throughput benchmark.
- [x] ING-06 Explain failed/cancelled batch outcomes and explicit retained-source reruns in the archive UI and [recovery guide](operations/import-recovery.md). Preserve saved counts/report details when finalization or cleanup fails, and show the failure explanation. Cancellation stops remaining entries and skips finalization; stopped/expired runs do not invent complete counts. Existing source reruns, per-activity rebuild/reprocess and one owner finalizer cover recovery without new coordination. Mocked workflow/API/presentation fixtures cover these outcomes. Live cancellation/restart acceptance remains ING-25.

## 2. Shared observations and calculation correctness

- [x] ING-07 Use the shared timestamp-extrema helper for missing GPX/TCX/FIT bounds without sorting observations or overwriting native declarations. Exact GPX/TCX fixtures cover ordered, reversed, interior extrema, duplicate, sparse, single and untimed observations; native elapsed/timer/moving and route-only behavior remain distinct.
- [x] ING-08 Retain TCX lap HR, calories (stored as joules), speed, cadence and power declarations plus provenance. The existing summary stage rolls up complete lap totals/maxima and timer-weighted averages. Lap speed preserves a native average, otherwise uses positive timer duration or elapsed only when timer is absent. Saved lap reads/API/UI expose elapsed and timer separately, with sensor metrics and calories. Small native fixtures cover pauses, missing declarations, zeros and extension values; a separate SQL case verifies stage/checksum round trips and the saved API model. Existing recordings still require explicit retained-source reprocessing.
- [x] ING-09 Build effort telemetry from the shared same-instant observation frames and saved quality/continuity decisions. Merge supplemental sensor-only rows, preserve real zero versus missing, and exclude unsupported raw speeds consistently with activity charts.
- [x] ING-10 Replace raw sample-index modulo effort reduction with reduction over eligible ordered points. Preserve endpoints, interior movement, breaks and source correspondence. Cover alternating GPS/sensor rows where the old stride retained only endpoints; full observations remain matching/training inputs.
- [x] ING-11 Interpolate each supported comparison/race sensor field correctly, including exact endpoints and nullable values. Cover heart rate, cadence, power, speed and elevation with numerical assertions. Shared unit fixtures cover endpoint-frame sensors, zero/missing values, supported speed, alternating rows, source indexes, breaks and irregular nanosecond timing. Separate SQL fixtures cover saved points, replacement retries, stale selection/checksum rejection and unrelated-history locks. Existing projections require an explicit effort-view rebuild.
- [x] ING-12 Make large-route bounds explicit. The existing route stage retains full geometry and saves a separate simplified display for routes over 100,000 points with at most 1,000 parts. Reads enforce both bounds and distinguish ready, empty and unavailable geometry, with explicit point/part-limit reasons in the map and preview. Saved display reduction preserves each part and its endpoints; full observations, measurements, matching and heatmap geometry remain unchanged. Synthetic SQL fixtures cover a 100,002-point multipart route, excess parts, oversized saved/legacy geometry and retry stability. A native Lumberjack FIT regression covers the retained source hash, all 35,797 observations, native summary metrics, all 35,794 vertices across three route parts and repeat publication. The three timer-boundary singleton observations remain stored, as specified by the ingestion contract. Route reads explicitly order parts in the outer query. Existing oversized routes require explicit retained-source reprocessing to gain the display geometry; reads never repair them.
- [x] ING-13 Expose independent pending/ready/empty/unavailable/failed states for signals, matches, effort playback, laps, climbs and heart-rate zones. Poll while any output is pending; matching completion cannot stop chart/playback polling. Read states from existing completion rows and failures against the selected recording/checksum and current owner-owned definitions. Playback links require saved points. Unsupported climb/zone producers are explicitly unavailable until their own slices supply concrete inputs. Unit fixtures cover state precedence and polling; separate SQL fixtures cover stage ordering, failed/retried outputs, completed empty charts and stale checksums.
- [x] ING-14 Replace permissive segment-fixture counts with all 180 owner-approved ride/definition pairs and 53 exact source windows. Ordered bounded alignment fixes cumulative-GPS-distance drift without changing geometric tolerances; closest valid endpoints preserve timing and adjacent laps may share a boundary. The native City Climbing SQL/API fixture verifies all 17 windows and stable retries. The [matcher review](reviews/segment-matcher-matrix.md) explains restored Bike pairs and deliberate endpoint, detour and estimated-progress rejections. Existing matches require explicit segment rebuilding.

## 3. Complete saved producers and Bike parity

- [ ] ING-15 Activity list/detail: saved profile unit preferences now feed shared metric/imperial/mixed formatters across activity metrics, laps, chart readings and segment distances. Native lap cards use the saved total count and independent processing state. Owner-scoped mocked API/presentation cases and separate SQL profile/identity-sync cases cover the preference. Finish reliable earned-highlight/count summaries and remaining native-lap parity through source -> saved rows -> generated API -> screen; achievement semantics remain ING-18.
- [ ] ING-16 The separate saved climb producer now uses full observations, explicit continuity and Bike minimum-size rules, stable source windows, bounded paged reads and selected route overlays. Complete configured heart-rate-zone production with athlete/profile identity, effective configuration, interval rules and missing-data policy.
- [ ] ING-17 Segments: ascent and net grade now persist from full saved height predecessors for each matched source window, including same-instant sensors. Incomplete elevation coverage remains unavailable; recorded heights are not corrected. Activity and segment tables read the same saved metrics. Finish effort counts, personal-best summaries and processing state. Add the missing segment-builder/export, yearly-best/split and theoretical-best capabilities as separately bounded outputs and reads.
- [ ] ING-18 Personal achievements: document earned historical awards versus current-rank medals; implement the agreed private equivalents of Bike's PR/podium/top-rank displays without exposing another owner's private history. Verify chronological ties, replacement and deletion.
- [ ] ING-19 Race/comparison: complete cadence and speed-delta telemetry and confirm progress alignment, interpolation, gaps and ranking against saved fixture outputs. Preserve the already implemented playback choices, stable rider order and manual zoom.
- [ ] ING-20 Map/heatmap: verify actual normalized multipart/long-route outputs through cached light/dark previews and the interactive renderer, including failed rendering, no-GPS input and replacement. Multipart snapshot rendering was implemented separately in #79; do not reopen it as an absent producer.

## 4. Input coverage and historical repair

- [ ] ING-21 Add a Strava-owned archive app-upload JSON adapter and deliberate metadata-only activity publication. Keep these distinct from the already implemented integration activity/streams bundle; unsupported originals must remain visible per-item outcomes.
- [ ] ING-22 Associate Garmin summaries only through verified original/provider identities, preserving units and conflicting evidence. Cover Garmin-first, Strava-first and late metadata without guessed joins or automatic precision-based replacement.
- [ ] ING-23 Implement the explicit multisession parent/session model and format fixtures. Keep new input formats as adapters into the common DAG, rather than provider-specific calculation paths.
- [ ] ING-24 Repair existing data using targeted projection rebuilds when saved observations suffice and retained-original reprocessing only when decoding changes. Include stale-selection guards, retries, exact before/after metrics and aggregate finalization per repair batch. Authorize deployment/backfill separately; never repair on GET.
- [ ] ING-25 Close acceptance with exact source -> saved data -> API -> UI fixture evidence for all six priority surfaces, plus authorized live import/replay. Track logical publication counts and actual database work for a 1,000-activity import; SDK mocks alone do not establish production recovery or performance.

Final acceptance inputs are the owner-approved `data/rides` and `data/segments` fixtures, plus the complete sibling `2026 strava export_35999641` and `2026-10-29 Garmin export` directories. Exercise matching, saved leaderboards/ranks, chronological awards, replacement and stable reruns through the importer, database, API and screens. Run archive acceptance in isolated validation stacks, preserving the originals and existing application data. Compare Move and Bike using retained SHA-256 identity and verified provider relations; report native versus derived metrics, units, intentional differences, unsupported items and publication/database-work counts. A decoder-only scan or synthetic browser fixture does not close this acceptance. Keep full archives and private comparison artifacts out of Git. Archive validation accepts explicit external ZIP paths; archives are optional runtime inputs, never repository fixtures or prerequisites for normal checks. Use read-only mounts without copying archives into a checkout. Missing explicitly requested inputs fail clearly rather than count as successful validation; ordinary CI uses synthetic archive fixtures. The local extracted directories above identify available source material, not hard-coded defaults.

Deliver in this order: ING-01/02 foundation; ING-03/04/05 safety; ING-07 through ING-14 calculations and readiness; producer/input slices; targeted historical repair. Historical repair stays an explicit operation; it is not an unattended reconciliation service. Reuse the detailed follow-up items below rather than creating another backlog.

# Surface-delivery record

This is the earlier surface-delivery checklist for Bike's activity, segment, comparison, race, leaderboard, achievement, map and heatmap capabilities in Move. Reuse Bike's components and interaction rules, split them to satisfy Move's strict lint rules, and keep generated browser contracts authoritative. Completion requires saved producer output, owner-authorized bounded reads, usable screens and verification. Deployment and historical backfill remain distinct from implementation.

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
- [x] Connect rider unit preferences consistently across list metrics, detail cards, charts and tooltips while keeping persisted/API measurements in SI units.

### Climbs

- [x] Use Bike's 20 m net gain, 300 m and 90-second minimums with 5 m summit confirmation over full saved height/progress frames. Stop at gaps; retain uncorrected heights and separate cumulative ascent from net grade. No unsupported category is invented.
- [x] Persist stable climb IDs, activity-wide sequence numbers, source-sample windows and metrics with concrete recording/checksum identity. Serve bounded summaries and selected-climb overlay geometry without calculations on GET.
- [x] Connect shared numbered pagination and climb selections to saved route overlays. Keep independent pending/failed/ready/empty/unavailable states, stable numbering and zero-climb completion.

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
- Validate fitness backfill, one final update after activity facts, one update per archive or Strava backfill, and the single daily UTC parent across tracked owners against actual saved activities before claiming production history. Athlete threshold/profile configuration and configured heart-rate zones remain unfinished; the initial load model is explicitly estimated.
- Keep Strava acquisition/account work with its integration owner. New provider inputs continue to use the shared source-publication DAG.

## Strava rollout acceptance

- Deploy the companion integration-service acquisition/verification contract and compatible Move migrations/API/import worker only after authorization. Provision the typed app registration, mTLS principals and HTTPS return URL externally. Verify real browser consent, first-connect 30-day import, create/update, provider-confirmed activity deletion, deauthorization, local disconnect/reconnect and restart recovery. Imported activities stay visible after disconnect; originals remain retained. Source and fixture checks are not runtime acceptance. See [the integration contract](strava-integration.md).

## Multipart snapshot follow-up

- [x] Render multipart list previews with Bike's detailed light/dark basemaps. Move owns the worker, preserves disconnected paths, uses Bike's wide card framing and starts the renderer with Compose's app profile.

Acceptance (2026-11-04): strict Go and TypeScript hooks, Compose, documentation and generated contracts passed. [Move #79](https://github.com/ericbutera/move/pull/79) and [Pulumi #149](https://github.com/ericbutera/pulumi-iac/pull/149) are merged; [release 545](https://ci.nibelheim.dev/repos/10/pipeline/545/2) completed checks, publication of all four images and deployment without warning/error diagnostics. The local rebuild preserved all three activities and generated four saved images for the two routed activities (light/dark, 2000 by 600 pixels). A real authenticated Docker browser verified both themes, CSS loading and client navigation at localhost:3001 with zero browser warnings/errors. The activity without GPS keeps its no-route state. These local records are not production history acceptance. The responsive image/first-preview loading correction is in [Move #78](https://github.com/ericbutera/move/pull/78).
