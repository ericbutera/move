# Activity data lineage and ingestion direction

This is a design proposal and source review, dated 2026-11-01. It explains how the requested screens get their data and recommends the next Move slices. It does not implement parsing or change storage. The [ingestion specification in PR 44](https://github.com/ericbutera/move/blob/f0d18a5cacaeae681fbf485f80e7aa20a226cf9b/docs/specs/activity-ingestion.md) owns the workflow vocabulary; this document extends it with downstream data requirements.

Reviewed Move [PR 44](https://github.com/ericbutera/move/pull/44) at `f0d18a5` and Bike main at `7b871c0`. Links below pin those revisions. Bike is a product and implementation reference, not Move's database contract. These are code observations, not claims about deployed behavior or measured performance.

## PR 44 review

**The direction is right for a wiring scaffold. It is not yet a working ETL importer.** The request saves the original, calls Temporal immediately afterward, and returns 202. ManualUpload awaits the shared ActivityImport workflow. That workflow selects one loader and calls SaveActivity once after it succeeds. Bytes stay outside workflow history; file I/O belongs in Temporal Activities. This is the simple shape to keep.

### Finding: preserve the original filename separately from the object key

**P2 — source metadata is lost at intake.** [UploadActivity](https://github.com/ericbutera/move/blob/f0d18a5cacaeae681fbf485f80e7aa20a226cf9b/internal/uploads/service.go#L32) reduces the name to an extension; [WriteRawActivity](https://github.com/ericbutera/move/blob/f0d18a5cacaeae681fbf485f80e7aa20a226cf9b/internal/storage/bucket/raw_activity.go#L15) receives no original name and saves no filename metadata. The Import payload and Activity schema also omit it. After the request, `Saturday hill repeats.tcx` is indistinguishable from any other name for those bytes. If the recording has no embedded title, the worker cannot recover the filename for a sensible title or original download name.

Keep the existing user/hash/extension key. Retain the filename as inert source metadata, either in the source descriptor or object metadata, never as a filesystem path. A focused fixture should demonstrate a nameless TCX retaining its filename and producing the expected title fallback. This is a metadata loss in the current intake path, even though the title feature itself is deferred.

### Boundaries and unfinished work

| Requirement | Evidence at the reviewed head | Assessment |
| --- | --- | --- |
| Upload calls workflow ASAP | [UploadActivity / Enqueue](https://github.com/ericbutera/move/blob/f0d18a5cacaeae681fbf485f80e7aa20a226cf9b/internal/uploads/service.go) writes RawActivity then executes upload.manual; no parsing or enrichment in HTTP. | Aligned. Durable bytes must exist before a worker can read them. |
| Discrete ETL steps | [ActivityImport](https://github.com/ericbutera/move/blob/f0d18a5cacaeae681fbf485f80e7aa20a226cf9b/workers/ingestion/workflows/activity.go) explicitly dispatches LoadFIT/LoadGPX/LoadTCX/Strava LoadJSON, then SaveActivity. | Aligned scaffold. Each loader currently returns a non-retryable unimplemented error, so SaveActivity is never reached by a successful real import. |
| Title, location and time in DB | [Schema](https://github.com/ericbutera/move/blob/f0d18a5cacaeae681fbf485f80e7aa20a226cf9b/internal/storage/ent/schema/activity.go) contains id, user_pid, sha256, location, created_at. | Missing by design. Here location means **bucket URI**, and created_at means **row creation**, not place or activity start. Use distinct source/normalized URI, location_name and started_at fields. |
| Re-enqueue the retained source | Each call starts a workflow; unique DB key is user_pid + sha256. | SaveActivity must upsert the same activity and replace derived outputs safely. The unique constraint alone does not make a retry successful. |
| Reprocess with a newer parser | [SaveActivity contract](https://github.com/ericbutera/move/blob/f0d18a5cacaeae681fbf485f80e7aa20a226cf9b/workers/ingestion/activities.go#L33) proposes indexing the returned Activity URI alongside the raw hash; location is immutable in Ent. | Clarify before implementing: raw identity/hash stay immutable; the current normalized artifact reference must be replaceable/versioned. Do not claim the raw SHA verifies transformed bytes. |
| Unit evidence | New tests cover extension handling and raw byte retention. | They do not demonstrate workflow ordering, load failure preventing save, or retry-safe publication. Add focused Temporal workflow tests with mocked Activities when implementing the steps. |

No additional confirmed runtime defect is asserted from this static review. The all-failing loader placeholders are explicitly declared scope, not an accidental regression. Browser success currently means “uploaded and enqueued,” not “activity available.” The auth-proxy renaming, check-task consolidation and disabling of the TODO-comment lint rule are additional scope in PR 44; they are not needed for the ETL design.

## Manual uploads: extension, MIME type and actual bytes

Use **extension to route, content to validate, MIME as a hint**.

1. In HTTP, authenticate, enforce the existing nonempty/size limits and FIT/GPX/TCX suffix allowlist, retain unchanged bytes plus source metadata, and enqueue. Do not try every parser in the request. PR 44's browser explicitly sends application/octet-stream, so MIME cannot choose the activity parser.
2. In the selected loader, open the retained object, inspect its structure, then decode it with the format adapter. FIT has a binary header with a .FIT signature; GPX and TCX are XML and must be distinguished by root element and supported namespace/version, not by generic “XML” MIME.
3. Reject a content/extension mismatch as a clear non-retryable invalid-file result. Do not silently import TCX renamed as GPX. Keep the original for correction or reprocessing. A future content-sniffing path for extensionless files can be added explicitly; it is not needed for the first manual slice.
4. Validate the decoded recording, not just its signature. A FIT course/workout is not automatically a recorded activity. Bound XML depth/size and sample counts; disable external entity/DTD resolution. Preserve GPX track-segment boundaries and FIT pause/session boundaries.
5. Default to rejecting corrupt/truncated files in the first implementation, while retaining their bytes. Partial recovery should be an explicit later policy with visible incompleteness. Garmin documents both CRC validation and recovery of partial activity files; do not assume every CRC failure means every sample is unusable or add a second full read without need. [Garmin decoding guidance](https://developer.garmin.com/fit/articles/cookbook/isfit_checkintegrity_read.html).

Use one shared typed output contract across format adapters, not a general handler registry. Choose a maintained Go FIT decoder against small representative fixtures; use Go's XML decoder for the known GPX/TCX structures and extensions. The choice of a FIT package needs its own compatibility check, rather than copying Bike's Rust library choice. [GPX's schema](https://www.topografix.com/GPX/1/1/) makes point time and elevation optional and distinguishes tracks from routes.

Retain three different things:

| Layer | Contents | Purpose |
| --- | --- | --- |
| Original source | Exact FIT/GPX/TCX bytes; owner, SHA-256, original filename, size, upload time, source kind, claimed format/MIME. | Recovery, provenance, original download and future parsers. Save before enqueue; never overwrite with normalized data. |
| Normalized recording | Versioned typed metadata, explicit laps/events and full ordered samples: sample index, time/elapsed, distance, nullable coordinates/elevation/HR/cadence/power, plus discontinuities and recording context. | Parse once per processing version; all downstream stages read this shared representation. Retain full precision and samples without GPS. |
| Screen-serving data | Activity summaries, bounded map/chart representations, efforts and their windows, heatmap chunks, training and segment aggregates. | Small owner-scoped queries; rebuilding these does not require each screen to parse files. |

A source hash identifies bytes, not a real-world ride. A FIT and TCX export of the same ride have different hashes. Keep the first selected source; do not introduce automatic “best quality” replacement. For the first single-upload slice, reject files containing multiple independent activities/sessions explicitly rather than silently dropping all but the first or changing one file into several database activities. Supporting that later requires an activity/session identity in addition to the source hash.

## First delivery: file → title, place and start time

The smallest useful next slice is successful FIT/GPX/TCX loading, a saved activity summary, and an owner-scoped list/basic detail read. Keep the existing concrete loader switch. Each Load step decodes once and saves a normalized recording plus compact summary metadata. SaveActivity reads that result and persists the summary. A separate ResolveLocation Activity can enrich its place label without making a geocoder outage invalidate the saved activity.

| Saved field | Source and fallback policy |
| --- | --- |
| title | Explicit user edit wins; otherwise embedded activity/track name when present, then retained filename stem, then a sport/date label. FIT/TCX do not guarantee a user-facing name. |
| started_at / ended_at | Recorded session/activity start and end, otherwise first/last valid sample times. Store UTC instants and retain a supplied offset/timezone separately. Never substitute upload time or GPX document creation time for a ride's start. |
| Missing recorded time | Preserve null and indicate unavailable timing in the basic detail view; do not make a route-only GPX into a timed effort. Decide separately whether a dedicated route-import UI is wanted. |
| location_name | Explicit user edit, then meaningful source place metadata, otherwise reverse-geocode the first valid outdoor coordinate in a worker. Save the label and provenance; GPS-free/unknown place stays null. Coordinates do not contain a city name. |
| sport / recording context | Decode sport/subsport and independent indoor/virtual/outdoor evidence. Unknown stays unknown. A virtual ride's coordinates do not prove outdoor travel. |
| Summary metrics | Preserve recorded session totals where valid. Derive missing distance/time/elevation under a versioned rule, preserving SI units, missing values and elapsed versus moving time. |
| Source/output references | Immutable original reference and hash; normalized reference, its own hash and schema/parser version; stable activity ID and owner. Keep these separate from place and ride dates. |

For example, a TCX with no title, a recorded start of 08:00 and an upload at 17:00 should display its retained filename-derived title and the recorded 08:00 time. Resolve its place from valid GPS; if GPS is absent, the activity still has time, laps and sensor data.

The following names after SaveActivity are proposed future stages, not additions already present in PR 44. Start sequentially; parallelize independent branches only when measured latency warrants it.

```mermaid
flowchart TD
    A["Upload API: retain original + source metadata"] --> B["Start ManualUpload"]
    B --> C["ActivityImport: LoadFIT / LoadGPX / LoadTCX"]
    C --> N[("Normalized recording + summary in object storage")]
    N --> S["SaveActivity: stable ID + summary in PostgreSQL"]
    S --> L["ResolveLocation: save place label"]
    S --> M["BuildActivityViews: map/chart/lap projections"]
    S --> H["PrepareHeatmap: eligible geometry chunks"]
    S --> E["MatchSegments: ordered effort windows"]
    E --> P["BuildEffortViews: selected-effort samples and splits"]
    E --> G["RebuildSegmentAnalytics: ranks and progress"]
    E --> T["AnalyzeTraining: XC metrics and DH context"]
    S --> T
    T --> F["RebuildFitness: affected daily history"]
    M --> R["Authorized read APIs and screens"]
    L --> R
    H --> R
    P --> R
    G --> R
    F --> R
```

Every derivation receives an activity ID and normalized reference/version, not sample arrays. BuildActivityViews may omit absent GPS or sensors; empty output is a valid result. A missing route should not make matching retry forever. Segment-derived training context follows matching; purely activity-derived XC metrics can later be separated if useful.

Use native Temporal Activity retries for transient storage/database failures and explicit non-retryable errors for invalid content. Publish a completed output object before committing its database reference. Retry upserts by stable activity/effort keys; a retry after a DB commit must not duplicate rows. A newer reprocessing version must not be overwritten by a late older run. Keep this as small domain-specific version checks and transactions, not a second orchestration framework. [Temporal error handling](https://docs.temporal.io/develop/go/best-practices/error-handling).

Reprocessing runs the same named stages from the retained source. Delete/reclassification must remove or rebuild the affected efforts, heatmap contributions and aggregate history. Preserve user edits separately from parsed values. No generic ledger, user-wide lock, polling coordinator, or read-triggered repair is required.

## Bike lineage by screen

The common Bike path is retained artifact → [activity_reprocessing::reprocess](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/bike-core/src/activity_reprocessing.rs#L79) → [format parser](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/bike-core/src/activity_parser.rs) → [summary/derived persistence](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/bike-core/src/entities/activities/parsed.rs). It saves scalar columns and derived_data_json on activities. The [Temporal derived stages](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/bike-temporal/src/workflows/steps/derived.rs) then match segments, rebuild segment analytics and achievements, prepare heatmaps, and update training/fitness.

At this revision Bike's application reads still use these JSON fields. Historical migrations and previous storage designs are not evidence that current consumers use a different path.

### Activity list and activity map

**Bike:** Original coordinates → activity_details route_points → activities.derived_data_json → GET /activities or /activities/{id} → [ActivityStreamCard](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-ui/components/activity-stream/ActivityStreamCard.tsx) and ActivityRouteMap. The [response mapper](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/api/src/controllers/activities.rs#L210) reduces list routes to at most 24 points, but it first deserializes the stored derived data. List scalar metrics come from activities; highlights come from activity_analytics.

Static previews have another path: saved route → [MapImageService](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/bike-core/src/activity_maps/service.rs) → Go snapshot renderer → cached PNG → activity preview. The cache key includes route and display options. This does not re-open the original file, but even a cache request first obtains the activity/route. Interactive map geometry and cached PNGs serve different purposes.

**Move:** Save route bounds and a small list preview during BuildActivityViews. Keep higher-resolution display geometry separately. List queries select scalar summaries plus preview/image references, not full recordings. Timing is not required to draw a line, but ordered points and explicit breaks are required to avoid connecting unrelated sections. Fewer than two valid points means no route map; the activity summary remains usable.

**Additional inputs:** Basemap/style/zoom and, for overlays, matched segment or climb windows. Geographic labels come from a place dataset. They are not present in latitude/longitude alone.

### Segment matching

**Bike:** Normalized route points plus the independently saved segment route → [segment matcher](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/bike-core/src/segment_support.rs) → [segment_efforts](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/bike-core/src/entities/segment_efforts.rs) → segment/detail/comparison APIs. Matching checks ordered start/end proximity, direction, relative distance and sampled shape, using strict then fallback profiles. After a match, searching continues after the accepted end so repeated traversals remain separate.

The saved effort includes activity ID, segment ID, effort_index, inclusive route start/end indices, start/end elapsed seconds, duration and distance. For timed efforts, duration is end elapsed minus start elapsed. Coordinates alone can establish a route correspondence; they cannot establish speed or a leaderboard time.

**Move:** Match against full normalized route samples, not the 24-point preview or chart downsample. Save stable effort identity and traversal order, the source recording version and exact window. Keep fastest-first rank separate from attempt order. Query candidate segments by owner and bounds before loading geometry. A spatial intersection is only a candidate filter; it cannot prove a directional traversal.

Bike's [product specification](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/docs/specs/segment-processing.md) says personal segments, but the activity-side matcher currently calls matching_routes_page without an owner argument. Treat that as a Bike code/spec discrepancy, not authorization to make Move segments global.

### Heatmap

**Bike:** Saved route and recording context → [prepare_activity / prepare_route](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/bike-core/src/heatmaps/preparation.rs) → simplified geometry for zoom bands → heatmap_projections, heatmap_chunks and heatmap_user_states → [heatmap API service](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/bike-core/src/heatmaps/service.rs) → transparent raster tiles → [HeatmapMap](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-ui/components/HeatmapMap.tsx). The API draws requested tiles from prepared chunks; it does not load every original recording into the browser.

[Policy v5](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/docs/specs/heatmaps.md) excludes known indoor/virtual and non-cycling activity, while unknown recording provenance can still contribute. GPS preparation breaks invalid connections, long gaps and impossible-speed spikes. One distinct activity contributes once at a location: ten laps in one file do not count as ten rides.

**Move:** Prepare eligible chunks in a worker; read owner/date/sport-filtered spatial chunks and cache tiles by dataset revision. Route geometry, activity identity, date and outdoor eligibility all matter. Reclassification/deletion invalidates old contributions. Keep route display eligibility separate: a virtual route can be visible on its activity page while excluded from the geographic heatmap.

### Activity details

**Bike:** Recorded session totals, laps and point telemetry → [activity summary](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/bike-core/src/activity_summary.rs) and [detail parser](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/bike-core/src/activity_details.rs) → scalar columns plus derived_data_json containing laps, chart_points, route_points and metadata → [GET /activities/{id}](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/api/src/controllers/activities.rs#L684) → [ActivityDetailPanel](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-ui/components/ActivityDetailPanel.tsx). HR zones use rider profile inputs; segment efforts and training analysis join the response.

There are important reference limitations: the detail parser caps charts at 180 points; GPX currently gets a synthesized full-activity lap. [Location fallback](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/api/src/activity_location.rs) reverse-geocodes a route point during reads. [ActivityRouteDetails](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-ui/components/activity-detail/ActivityRouteDetails.tsx) detects climbs in the browser from route points. Those are actual computations, not already-saved climb/location rows.

**Move:** Save summary, place, explicit laps, chart representations and detected climb windows in their owning stages. Distinguish recorded laps from any summary row; do not invent explicit laps. Compute training from full samples before display downsampling. Preserve null sensor gaps and GPS-free samples. Detail reads can combine saved data; toggling a chart or opening a page must not parse the upload or recompute training.

Coordinates can help derive distance and elevation profiles, but HR/cadence/power come from sensors, calorie totals may be recorded estimates, and user descriptions/gear/notes come from source metadata or edits.

### XC and DHI training

Here “DHI” maps to Bike's **DH** screen and explicit segment mode `dh`.

**XC in Bike:** Saved timed route/chart samples, HR zone settings, activity totals and DH effort context → [build_activity_training_analysis](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/bike-core/src/activity_training_analysis.rs) → activity_training_analyses. It calculates Zone 2 time/distance/speed, climbing time/gain, ride focus, comparison buckets and aerobic decoupling. [analytics.rs](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/bike-core/src/analytics.rs) also saves fitness_freshness_daily from dated training load. Saved event goals/preferences and these records → [TrainingGoalsService](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/bike-core/src/services/training_goals.rs#L468) → /training/xc-progress → [XcGoalsProgressPanel](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-ui/components/XcGoalsProgressPanel.tsx).

**DH in Bike:** Explicit dh segments + dated segment efforts + activity/session grouping + fitness/fatigue/form → the same service's dh_goal_progress → /training/dh-progress → [DhGoalsProgressPanel](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-ui/components/DhGoalsProgressPanel.tsx). It builds PR/recent-best/top-three comparisons and session repeat fade. Marking a route DH is a user decision, not an inference from downhill coordinates.

**Move:** Save per-activity physiological measures and per-session DH facts, then query bounded date ranges to assemble progress against current goals. Z2 requires time and HR plus zone definitions; aerobic decoupling requires comparable timed workload/HR data; climbing needs elevation, distance and time. Missing sensors mean unavailable metrics, not zero training. Recompute profile-dependent outputs when the relevant profile changes, and recompute affected daily fitness history after edits/deletions. Bike assembles substantial XC/DH rollups at read time; do not describe all of its readiness/progress response as already materialized.

### Segment progress, analytics and leaderboards

**Bike:** segment_efforts → [rebuild_segment_analytics_cache](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/bike-core/src/analytics.rs#L336) → overall/user effort ranks, segment_summaries and segment_user_summaries. This supports segment cards and personal-best context. The [segment controller](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/api/src/controllers/segments.rs#L831) computes yearly bests from saved timed efforts and activity dates. Its effort-analysis path loads activity derived JSON, slices each effort's route, interpolates split crossings and calculates section deltas and theoretical-best time for the response. [SegmentEffortAnalysisSection](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-ui/components/segment-detail/SegmentEffortAnalysisSection.tsx) displays those comparisons.

**Move:** Persist stable efforts and compact rank/period summaries. Build split facts from full effort samples in a named stage for supported split layouts; a changed reference effort can subtract saved split times cheaply. A theoretical best is the sum of fastest compatible sections and must remain labelled theoretical, not a completed ride. Invalidate after segment-route edits or effort removal. Stable tie-breaking, date boundaries and traversal order matter.

A leaderboard needs valid effort duration, segment identity, rider identity and an explicit visibility policy. Keep Move personal/owner-scoped until cross-user competition is requested. Coordinates do not establish consent or public ranking scope.

### Race viewer

**Bike:** GET /segments/{id}/comparison → [load_effort_responses](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/api/src/controllers/segments.rs#L1577) → effort rows + parent activities' derived_data_json → inclusive effort route slices with relative time/distance → [SegmentRaceViewer](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-ui/components/segment-detail/SegmentRaceViewer.tsx). [segmentDetail helpers](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-ui/lib/segmentDetail.ts) interpolate position/progress and calculate live gaps as playback advances.

**Move:** Serve only selected effort IDs and their bounded sample windows, with stable selection order. Rebase each effort's time and distance to zero for comparison; retain the original window reference. Playback is a cheap client interpolation over saved samples, not an ETL workflow per frame. A plain polyline without timestamps cannot reproduce race pacing. A leaderboard response should not include every effort's geometry.

## Storage and query recommendation

**Keep PostgreSQL for ownership, summaries and relationships; keep originals and large normalized recordings in object storage.** That already gives Move a useful alternative to putting all telemetry in Postgres, without introducing another database service. Go CDK already provides the storage boundary. A streaming writer is suitable for later large archives; check its Close error before enqueueing. [Go CDK blob documentation](https://gocloud.dev/howto/blob/).

| Data/access pattern | First choice for Move | When to consider something else |
| --- | --- | --- |
| Users, source index, activity titles/times/places, edits, segments, efforts, rank/training summaries | PostgreSQL typed columns, foreign keys and appropriate owner/date or segment/time indexes. | No demonstrated reason to replace the transactional database. |
| Exact original and full normalized sample recording | Immutable objects plus a small versioned manifest/reference in PostgreSQL. Compressed typed JSON is the simplest initial normalized encoding. | Parquet if repeated column/range scans across many recordings become a measured workload. It is a file format, not a serving database. |
| Activity detail/race reads | Bounded display objects or sample-window chunks, indexed by activity/effort and version. Small laps/split facts can be relational. | Avoid reading/decompressing one huge recording for every selected effort; introduce indexed chunks only when the detail/race slice needs them. |
| Heatmap/candidate spatial queries | Prepared chunks/bounds and PostgreSQL spatial indexes. | PostGIS for richer indexed spatial filtering, while preserving the domain matcher. It is an extension to PostgreSQL, not a replacement. |
| Offline multi-activity analysis/backfills | Worker reads normalized objects and writes compact results. | DuckDB over Parquet for exploratory or batch SQL. |
| High-volume concurrent telemetry analytics | Keep current serving aggregates until profiling identifies a shortfall. | ClickHouse as a separate analytical store if concurrent cross-recording scans justify ingestion, deduplication and deletion synchronization. |

DuckDB supports Parquet column and filter pushdown, so a query can avoid decoding unrelated columns/row groups; the benefit depends on file layout, ordering and row-group statistics. It is not automatically faster for a single small route fetch. [DuckDB Parquet documentation](https://duckdb.org/docs/2.0/data/parquet/overview). PostGIS's GiST index plus index-aware predicates can prune spatial candidates. It still cannot replace ordered direction/time matching. [PostGIS spatial index guidance](https://postgis.net/documentation/faq/spatial-indexes/). ClickHouse is built for analytical time-series workloads, but adopting it here is conditional on measurement. [ClickHouse guide](https://clickhouse.com/docs/guides/use-cases/real-time-analytics/time-series).

The immediate efficiency opportunities are data-access changes:

- Parse the source once per version and reuse full normalized samples across producers. Retain originals for reparse; never use a 180-point display chart as the analytical source.
- Select narrow list columns with owner + started_at + ID keyset pagination. Bike currently [fetches full activity models](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/bike-core/src/entities/activities.rs#L80) and only reduces route data afterward.
- Load each required recording once per worker stage, not once per repeated effort. Save small effort windows/views when the race and analysis screens need them.
- Keep heatmap geometry prepared and spatially bounded. Avoid a global per-point table merely to draw personal tiles.
- Use batch reads for summaries and selected effort IDs. Save location and expensive per-activity calculations once; assemble simple request-specific comparisons from those facts.
- Publish objects first, then atomically commit current references in PostgreSQL. A failed DB write may leave an unreferenced object; it must not leave a visible row pointing at an incomplete object. Keep deletion/retention ownership explicit across both stores.

No storage benchmark was run for this proposal. Compare representative short, long, GPS-free and sensor-rich files using object bytes, DB bytes/indexes, write amplification, peak worker memory, replay cost and cold/warm endpoint latency. Measure bounded list/detail/selected-effort reads separately from all-history analysis before choosing Parquet or another engine.

## Suggested delivery order and proof

Each slice should add its own small fixtures and mocked external boundaries, followed by a focused saved-data/API check where persistence is the behavior under test. These are future acceptance cases, not results claimed by this documentation PR.

| Slice | Producer → saved data → consumer → regression proof |
| --- | --- |
| 1. Manual metadata | Each format loader → original + normalized recording + title/start/place summary → list/basic detail → one happy-path fixture per format, nameless file, missing GPS/time, retry after save and two-owner isolation. |
| 2. Map/detail | BuildActivityViews → bounded routes/charts and explicit laps → activity map/detail → sample order, breaks, sensor nulls and full-source fidelity despite display downsampling. |
| 3. Segments/race | MatchSegments + BuildEffortViews → stable efforts, exact windows and splits → comparisons/race → two same-segment passes retain their order; reverse/nearby route does not match; timing agrees with the source window. |
| 4. Heatmap | PrepareHeatmap → eligible geometry/revision → tiles → indoor/virtual excluded, laps count once, filter/owner isolation, delete/reclassification removes contribution. |
| 5. Training/progress | AnalyzeTraining + RebuildFitness + RebuildSegmentAnalytics → activity/session/daily/period facts → XC/DH/progress → absent HR remains unavailable, explicit DH mode only, date/tie rules, edit/reprocess/delete updates dependent results. |

Complete slice 1 before building the downstream screens. Preserve this named-stage approach as each new consumer is added.
