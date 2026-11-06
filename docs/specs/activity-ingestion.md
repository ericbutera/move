# Activity ingestion

This is the current pipeline contract and data lineage. It describes repository behavior, not a claim about deployment or historical replay. [TODO](../TODO.md) owns unfinished work; the [test map](../testing/activity-summary.md) owns fixtures and verification commands. The dated [history findings](../reviews/activity-history-import.md) remain evidence of known source-data problems. The [normalization validation](../reviews/activity-normalization-validation.md) audits parser/schema 6 against both complete export sets and records required adjustments.

## One shared import path

Every producer retains its original bytes and passes an `activity.Import` descriptor into the same ActivityImport workflow. The descriptor contains the authenticated Move owner, original URI/SHA-256, inert original filename and optional metadata reference. File bytes, recordings and sample arrays never enter workflow/activity inputs, results or heartbeat details.

| Input | Producer-specific work | Shared handoff and current state |
| --- | --- | --- |
| Manual FIT / GPX / TCX | Validate the supported suffix and bounded upload; retain the original | ManualUpload awaits ActivityImport. Implemented. |
| Garmin account ZIP or UploadedFiles part | Select native activities from the export; inspect FIT FileId to skip health/settings files | Each retained native original enters ActivityImport. Implemented; Garmin summary edits are not associated by guessed IDs/times. |
| Strava account ZIP | Match activities.csv Filename exactly, unwrap gzip and retain explicitly linked scalar metadata | Each retained native original enters ActivityImport. Implemented; missing/unsupported originals are per-activity failures. |
| strava-integration | Fetch/retain the provider JSON, then return the same Import descriptor | Confirmed connections backfill 30 days; typed deliveries retain exact provider bytes and call ActivityImport through the Strava JSON adapter. See the [integration contract](../strava-integration.md). Provider tokens and quotas stay in the separate service. |

```mermaid
flowchart TD
    MAN["Manual upload: retain native original"] --> IMPORT["ActivityImport"]
    GAR["Garmin archive: select and retain native originals"] --> IMPORT
    STR["Strava archive: retain original + linked metadata"] --> IMPORT
    GATE["strava-integration: retained activity + streams"] --> IMPORT
    IMPORT --> SAMPLES["CreateActivitySamples<br/>Decode once; SI units and UTC; FIT timing<br/>Save source-time groups, edge decisions and plausible progress"]
    SAMPLES --> DETAIL["CreateActivityDetail<br/>Apply linked metadata and sport/context mapping"]
    DETAIL --> SUMMARY["CreateActivitySummary<br/>Read saved observations and edge decisions<br/>Fill missing totals; preserve recorded values"]
    SUMMARY --> ROUTE["CreateActivityRoute<br/>Build geometry from saved accepted GPS and parts"]
    ROUTE --> SELECT["SaveActivity: select completed recording"]
    SELECT --> ENRICH["Durably start activity.enrich"]
    ENRICH --> VIEWS["CreateActivityViews"]
    ENRICH --> CLIMBS["CreateClimbs"]
    ENRICH --> ZONES["CreateHeartRateZones"]
    SELECT --> MATCH["SegmentMatches: MatchSegment + CreateEffortViews"]
    SELECT --> LOAD["CreateActivityLoad"]
    MATCH --> SETTLED["ActivityImport returns after fact outcomes settle"]
    LOAD --> SETTLED
    SETTLED --> PARENT["Enclosing manual/live/rebuild or whole archive/backfill"]
    PARENT --> FINAL["FinalizeImport: once per operation"]
    FINAL --> FITNESS["FitnessUpdate: pending loads, then daily history"]
    FINAL --> SEGMENTS["RefreshSegments: once per definition"]
    ENRICH --> PLACE["ResolveLocation: optional place enrichment"]
    SELECT --> READ["Saved list/detail/route APIs"]
```

Normalization is the work inside these named output stages, not another Temporal node or provider-specific pipeline. Timing/unit normalization and shared continuity/progress projection happen in CreateActivitySamples; later stages consume the saved outputs.

The [workflow](../../workers/ingestion/workflows/activity.go) owns this concrete sequence. [Output activities](../../workers/ingestion/activity_outputs.go) do I/O through the shared decoder/storage functions. Add future named outputs to this DAG; no provider needs a second normalization, publication or serving pipeline.

## Retained-source identity and invalidation

Bulk archives and Strava backfills are ordinary one-time multi-activity operations. Manual uploads and live Strava updates use the same per-activity stages. The retained original and its SHA-256 identify the input indefinitely; the normalized checksum identifies its saved parsed output. Existing activity/recording IDs and foreign keys identify which derived rows belong to that input. No capture sequence, manual pipeline version or reconciliation system is introduced.

Provider publication locks the stable activity row before reading its selection or user edits. Re-delivering the same source SHA is a selection no-op, including after explicit native reprocessing selected a replacement recording for those bytes. A changed source SHA selects its completed recording and invalidates the previous recording's activity-dependent outputs in the same transaction. Old recordings and originals remain retained. Source SHA is content identity, not a clock: different provider captures still follow delivery order, and arbitrary out-of-order distinct captures are not resolved by inventing a version model.

Per-activity invalidation deletes match results by the old recording ID. The composite primary key starts with recording_id; existing foreign keys cascade only to that recording's efforts, views, points, standings and awards. Preview/heatmap rows already have indexed activity IDs and are deleted with both activity and recording IDs. The load fact uses its activity ID. No segment-definition lock or shared rank/award deletion is taken by this cleanup, and no duplicate activity link is needed on the effort projections. Native observations, laps, routes and retained source bytes remain intact.

Sport edits and deletion enter activity.update and activity.delete before changing the database. The API waits for the owned mutation and durable child start, then returns the current detail or deletion acknowledgment; analysis runs independently. The edit entry reuses activity.rebuild-analysis, and deletion starts import.finalize, so both fitness and segment history publish once per operation. Database failures retry inside the accepted workflow; an existing owned tombstone is a successful deletion retry. Missing/foreign activities remain not found. One in-flight mutation per owner/activity is accepted; overlapping requests receive HTTP 409 and may retry after completion. Request cancellation stops waiting without cancelling accepted work. Cosmetic-only edits remain direct database updates. No mutation ledger, reconciliation job or manual version is introduced.

Other activities retain their last published ranks and earned awards, even when they share a segment with the changed activity. Those values can temporarily reflect the preceding history until the enclosing operation's existing finalizer completes one publication pass. Only that publisher updates shared standings and awards, using its existing definition lock. A failed finalizer leaves that refresh outstanding; per-activity imports do not compensate by rebuilding or clearing everyone's results. Existing producers rebuild from the retained source or saved recording appropriate to the changed stage.

## Current output stages and persisted data

| Stage | Actual work | Persisted output and activity result |
| --- | --- | --- |
| CreateActivitySamples | Read and verify the retained original; choose one decoder by suffix; validate actual content; decode once. Retain native header/totals and every supported ordered sample, lap and event. Native title/time fallbacks and saved continuity decisions are prepared here; sample-derived aggregate metrics are deferred. | One unselected recording header, native observation rows and saved GPS/metric edge decisions, committed atomically. Return only the recording UUID. |
| CreateActivityDetail | Read metadata from the canonical retained source and apply title/type/context/provider enrichment through the shared mapping. | Typed detail columns on that recording; no sample result. |
| CreateActivitySummary | Read saved observations and metric-continuity decisions, then fill missing distance/time/elevation totals, preserving native totals and metric provenance. No GPS reclassification. | Typed metric/provenance columns and updated normalized checksum; no sample result. |
| CreateActivityRoute | Build ordered PostGIS route parts in SQL from saved accepted GPS points and part numbers. Singleton GPS observations remain in samples. | Route rows and a completed recording. The worker does not hydrate samples for this stage. |
| SaveActivity | Verify ownership/source/checksum and completeness; select the recording for the stable activity. | Current activity selection plus indexed sport/start copies. Preserve user edits; no observation copies. |
| ResolveLocation | Skip an existing place, known indoor/virtual context and GPS-free input; read at most one coordinate and use the offline GeoNames snapshot. | Optional place/provenance on the exact selected recording. Failure after three 30-second attempts leaves the saved activity available. |

CreateActivitySamples is the only source-decoding path for live imports. Before launch there is one current DAG, with no Temporal version gates, retired loader activities or retired registrations. Manual uploads always use durable receipt tracking and reject a workflow ID that cannot identify its receipt. Pure decoder facades used by offline fixture/export callers also reuse the same native decoder and Summarize function.

The sample stage commits native rows in one transaction. Detail and summary transactions lock one recording, verify its saved checksum and advance once. The route transaction creates geometry and marks completion together. Repeating an already completed stage does nothing; an earlier stage cannot overwrite a later output. Incomplete rows remain available for recovery but cannot pass Summary or activity selection. This is one recording's publication invariant, not a user-wide lock or a generic workflow ledger.

## Code ownership

| Location | Responsibility |
| --- | --- |
| [internal/activity](../../internal/activity) | Shared source/reference/output contracts, canonical sport/context mapping and native file suffixes/limits. |
| [internal/recording](../../internal/recording) | Common value/time/coordinate validation, native FIT/GPX/TCX adapters, detail fallbacks and aggregate derivation. TCX is a file format even though its XML namespace is Garmin's. |
| [internal/archive](../../internal/archive) | Shared ZIP/gzip access, safe paths, bounded original retention, temporary extraction lifecycle, read-only file trees, logical cursors and permanent batch reports. Provider layout rules do not live here. |
| [integrations/garmin/archive](../../internal/integrations/garmin/archive) | Garmin export parts and activity-file selection. |
| [integrations/strava/archive](../../internal/integrations/strava/archive) | Strava CSV columns/units, explicit original relation and metadata extraction. |
| [integrations/strava/recording](../../internal/integrations/strava/recording) | Strava-owned activity/streams bundle adapter used by the shared sample stage. |
| [integrations/strava](../../internal/integrations/strava) | Gateway acquisition/account seams and provider entry workflows/registration. |
| [workers/ingestion](../../workers/ingestion) | Output activities, runtime dependencies and current workflow/activity registration. Its workflows directory contains DAGs and their direct tests. |
| [internal/uploads](../../internal/uploads) | Retain originals and enqueue workflows; resumable transfer/status/reprocess application services. |
| [internal/storage](../../internal/storage) | Object access, normalized rows, selected activities and owner-scoped serving queries. |

File suffixes and the 50 MiB native-original limit have one shared definition. The manual browser picker contract is generated from that allowlist. Manual originals, extracted originals, archives and compact artifacts use the same bounded content-addressed writer; ZIP size limits differ from native-original limits. Provider adapters call shared archive operations directly, without a handler registry or another orchestration framework.

CreateActivitySummary also saves nullable average/maximum speed, heart rate, cadence and power in typed recording columns with metric provenance. Native FIT session values win. FIT session and lap totals retain metabolic calories as joules through the same conversion used for TCX; mechanical work is not a calorie substitute. Lap and session speed prefer enhanced FIT fields, including zero, then legacy speed. The SDK field factory suppresses only the legacy-to-enhanced speed/altitude expansions already handled by this adapter, so they cannot overwrite native enhanced measurements. Compressed record expansion remains enabled. Native cadence retains its fractional component when a whole value is supplied. Lap distance, elapsed/timer/moving duration, elevation, energy and sensor metrics retain recorded-lap provenance; absent declarations stay null. These native lap metrics are saved in the existing sample stage and read without recalculation. TCX activity totals and sensor rollups consume retained laps in this same summary stage, after detail publication. Missing sensor averages use the arithmetic mean of present supported samples, including zero; maxima use present samples. Fallback average speed is distance divided by positive elapsed seconds, without substituting timer/moving time or inferring motion. Empty sensors stay null. Completed recordings are reused on duplicate imports; changing code does not replace saved measurements automatically.

## Storage and lineage

PostgreSQL/PostGIS is the online normalized store. Object storage retains originals, linked source metadata and permanent import reports. There is no stored normalized JSON recording, JSONB summary, copied sample array in a workflow, or read-triggered repair.

| Store/table | Granularity and purpose |
| --- | --- |
| Original objects | Exact original bytes at owner/hash-prefix/hash.extension. Equal bytes and suffix for an owner resolve to one key. Filename is separate inert metadata, never an object path or recorded start time. Retain originals for reprocessing. |
| Source metadata / import reports | Immutable scalar metadata and permanent per-file outcomes. Each completed batch report links its predecessor; the final result references the last report. No extraction manifests or recovery snapshots. |
| Archive workspace | Temporary extracted files on shared application storage, scoped to one parent workflow execution. PrepareArchive publishes a complete directory; processing mounts it read-only. CleanupArchive removes it after the entire provider DAG settles. The original ZIP remains retained forever. |
| tus staging | Partial transfer bytes and offsets on the persistent upload volume. Remove after retention/enqueue acknowledgement; abandoned-transfer cleanup remains unfinished. |
| recordings | One parsed header per retained source: canonical source and optional metadata reference, normalized checksum, output stage, native declarations, typed detail and metric/provenance columns. Mutable only while required outputs complete, then immutable. |
| activity_samples | One row per ordered supported observation: UTC timestamp/remainder, nullable PostGIS Point, SI elevation/distance/HR/cadence/power/speed/temperature, source break and route-part number. |
| recording_laps / recording_events | Ordered source lap totals/windows and native timer/other events. No copied sample arrays. |
| route_parts | One full-resolution ordered LineString per GPS group with at least two observations. Geometry repeats XY intentionally for spatial queries, not sensor/time arrays. |
| activities | Stable owner/source identity, selected recording/checksum guard, indexed start and normalized public sport, separate user edits and resolved place. |

A 35,797-observation Lumberjack fixture remains 35,797 sample rows. Its spatial output has three route parts and 35,794 vertices because singleton GPS groups cannot form lines; those observations remain in samples. Current reduction of supported observations is zero. The reviewed [fixture manifest](../../data/recordings.json) owns exact original bytes/hashes/counts; JSON byte examples are not PostgreSQL heap/index/WAL measurements.

The owner/start/ID index supports keyset activity pagination. List and basic detail join the selected typed header and return zero samples. The repository's sample-window read allows at most 10,000 observations. Its spatial read uses GiST/ST_Intersects and returns at most 1,000 eligible selected route-part references. These are repository bounds, not completed route/chart/map endpoints or a segment matcher.

UTC timestamps have separate supplied offset/timezone metadata. A 0–999 nanosecond remainder preserves precision below PostgreSQL's microsecond timestamp storage.

### Identity, reprocessing and repeated storage

Activity UUID is stable for owner/original SHA-256. The initial recording UUID derives from that identity and a recording namespace; explicit reprocessing uses a new opaque snapshot ID. There are no manual parser, schema, continuity, matching or projection version counters. The normalized checksum covers the actual typed header and ordered samples/laps/events through transient hashing, never a persisted JSON recording.

Same-byte imports reuse one completed recording, including its canonical source/metadata reference. A duplicate filename, archive or changed caller output cannot replace native observations or user edits. Different original hashes can still describe the same real ride; no automatic best-source replacement or cross-format merge is implemented. Explicit per-activity reprocessing builds a replacement snapshot and uses guarded publication; incrementing a constant does not initiate reprocessing. Exact recording/checksum guards reject mismatched enrichment, and deleted activities cannot be revived by retries.

Some repeated values are deliberate or unresolved:

- Original bytes and typed normalized fields serve recovery versus online queries. Keep both.
- Sample XY and route vertices serve ordered sensor reads versus indexed spatial candidates. Do not add another interchangeable full-route object.
- Public sport/indexed start and selected recording hash copies support serving and stale-run guards. Consolidation must preserve those guarantees.
- The recording owns its source descriptor. Activities keeps owner/source and selected checksum guards; duplicate activity URI/filename columns have been removed. Receipt/object names describe their own retention event.
- All superseded, incomplete and unselected recordings are retained until an explicit reference-checked retirement capability is implemented. No automatic normalized-output garbage collection exists.

Prelaunch workflows execute the current named output stages directly. Removed command sequences are not supported for historical workflow replay; a development import that needs restarting must use its retained original through the current DAG. Retained-source identity, saved checksums, completed stages, ownership and tombstones provide the concrete data guards. File I/O stays in Activities, and stages exchange only compact references. Content diagnostics are capped so malformed originals do not create oversized activity failures.

## Timing selection and provenance

FIT Session and Lap summary intervals are defined by StartTime plus TotalElapsedTime. Their Timestamp is the message-write time, which may be before, equal to or after the represented interval. Both summary-first and summary-last ordering use the same rule. See [Garmin's decoding guide](https://developer.garmin.com/fit/articles/cookbook/decoding_activity_files.html) and [timestamp clarification](https://forums.garmin.com/developer/fit-sdk/b/news-announcements/posts/important-fit-activity-file-message-change).

1. Preserve the native session start and summary Timestamp separately in native_started_at/native_timestamp. Session and lap rows retain the same write timestamp beside their declared start and calculated end.
2. When native StartTime and TotalElapsedTime are supplied, calculate the end using the integer millisecond duration, including zero. Use fit-session-elapsed provenance for the parent end. Never substitute timer or moving duration.
3. If native start is absent, use the earliest timed sample for the parent start. If the declared end cannot be calculated, use the latest timed sample for the parent end. A message-write timestamp cannot supply either missing activity bound. Session/lap declarations stay missing when their own required fields are absent.
4. Preserve every observation in source order, including observations outside the declared interval. Record a bounds conflict instead of stretching the interval to contain them. If sample fallback bounds disagree with a supplied elapsed duration by at least one second, retain that elapsed conflict too.
5. Fully untimed inputs stay untimed. GPX and TCX retain their existing recorded-bound/sample-extrema rules. Neither upload time, filenames, document creation nor provider moving duration supplies an activity instant.

The old equal-bound repair interpreted summary Timestamp as an end and is removed. There is one current interpretation, with no parser counter or compatibility branch. Recorded totals, native Timestamp and selected timing provenance survive the saved-stage/checksum round trip. Existing pre-release snapshots are rebuilt from retained originals when resetting development data.

## GPS continuity thresholds

Move adopts Bike's numerical GPS thresholds below. Every new recording uses the current normalization implementation. There is no old-policy fallback or legacy workflow replay path.

One shared source-order classifier runs during sample publication. It stores gps_accepted, metrics_continuous, continuity_reason and route part_no alongside each unchanged source observation. CreateActivitySummary reads the committed metrics_continuous decisions inside its existing recording transaction; it does not run the classifier again. It requires one source-ordered decision per observation and fails incomplete/misaligned input instead of guessing a replacement. Pure offline/export decoder facades have no saved snapshot and classify locally before using the same aggregation functions. The source break_before flag is retained separately. Distances below use the Haversine distance between valid source coordinates, with Earth radius 6,371,008.8 metres; time differences retain supported timestamp precision. Bike's heatmap implementation uses a map-projection approximation, so adopting its thresholds does not promise bit-identical boundary results.

Apply the following rules in this order:

| Condition | Saved decision and effect |
| --- | --- |
| First observation or first observation after a rejected GPS endpoint | Start a new part; do not bridge from an earlier observation. |
| Explicit source break, including native track/timer boundaries | Start a new part and exclude the incoming edge from fallback metrics. |
| Two supplied timestamps move backward | Start a new part and exclude that edge from fallback metrics. Retain both observations. |
| Either coordinate pair is absent, non-finite or out of bounds | Break GPS geometry. Preserve sensor rows. Valid cumulative-distance/elevation observations may still contribute to sensor-only fallback metrics when source/time continuity is otherwise intact. |
| Both points are timed and displacement / max(interval seconds, 1) is greater than 45 m/s | Reject the current GPS endpoint from geometry, exclude its incoming edge from fallback metrics and reset the path. The following observation starts a new path rather than drawing from the rejected endpoint. Exactly 45 m/s is allowed. |
| Displacement is greater than 5,000 m | Start a new part and exclude the incoming edge. Exactly 5,000 m alone does not trigger this rule. The preceding speed rule still takes priority. |
| Interval is at least 120 seconds and displacement is greater than 200 m | Start a new part and exclude the incoming edge. The time boundary is inclusive; the distance boundary is strict. Exactly 200 m alone does not trigger it. |
| A longitude edge crosses the antimeridian | Split instead of drawing a world-spanning line. Do not synthesize boundary observations or interpolate a replacement path. |
| Otherwise | Continue the part and allow the incoming edge to contribute to fallback metrics. |

Equal timestamps use Bike's one-second minimum denominator only for the GPS plausibility screen; this does not manufacture elapsed time or an instantaneous speed measurement. When either timestamp is missing, do not infer speed or apply the timed-gap condition; the spatial-distance, source-break and coordinate rules still apply. In-range (0,0) coordinates are retained as coordinates; geography alone cannot establish that a recording is corrupt or outdoor.

A suspect GPS endpoint is not a deleted sample. Keep its original coordinates, cumulative distance, recorded speed, height and sensors for provenance/reprocessing. SQL route generation uses only gps_accepted positions within saved parts, and requires at least two accepted positions per LineString. Singleton observations remain in the sample store. Offline place enrichment also uses accepted GPS positions.

For fallback distance, use nondecreasing recorded cumulative-distance increments on an allowed edge. If that counter is absent or resets, use the allowed adjacent GPS distance when available; never connect across a rejected edge to recover a missing total. Recorded instantaneous speed does not override the coordinate screen: a low reported speed does not make a teleport valid. Conversely, a cumulative-distance jump or suspect native activity total is not automatically repaired by dropping a route edge. Native totals continue to win and remain labeled by provenance.

CreateActivityViews, matching and heatmap contributions reuse the saved acceptance/continuity decisions for that recording, rather than inventing another filter. Display reduction may not reconnect parts, interpolate across known discontinuities or replace full observations. GPS-free sensors remain usable without fabricated route travel. Time-in-zone/training sensor-gap policies and display reduction budgets remain separate consumer decisions.

## Shared normalization and progress

The implementation lives in [internal/recording](../../internal/recording): ProjectSamples is the shared pure sample-to-decisions function and SummarizeProjected consumes saved decisions. It has no Temporal, database, HTTP or provider dependency. Segment definition/import can call the same normalizer on supported observations; matching, playback and display generation for saved activities must consume the saved recording's decisions. Do not duplicate the calculations in a worker, segment service or browser.

CreateActivitySamples decodes once, projects the complete source sequence once, then batches unchanged source rows and their decisions into SQL. Grouping therefore crosses SQL batch boundaries. CreateActivitySummary reads the saved typed distance increments/elevation predecessors; CreateActivityRoute reads saved GPS acceptance/parts. The Temporal DAG ordering remains unchanged.

### Partial observations at one instant

Only consecutive rows with equal, supplied timestamps share an observation frame. A source break starts a new frame even if its timestamp equals the previous row. Missing timestamps never establish a frame; timestamps are not sorted or clamped. Preserve every source row, missing field, coordinate and source index.

Within a frame, use the last supplied distance, speed and height for its derived interval calculation. Zero is supplied data, not absence. Keep every valid GPS observation in source order and apply Bike's existing speed, spatial-gap and antimeridian rules to those GPS observations. A sensor-only row in a frame containing GPS is supplemental, not an observed GPS dropout. An entire frame without GPS still breaks route geometry. Multiple GPS fixes at one instant are not averaged or deleted; the last fix is the frame's scalar-distance endpoint. This does not introduce instantaneous progress between fixes.

Save gps_previous_sample for each connected GPS fix, and distance_previous_sample/elevation_previous_sample for the corresponding derived metric edges. Each predecessor is an earlier source index in the same recording, enforced by SQL checks and foreign keys. Routes and later overlays must follow these edges rather than assuming that connected GPS rows are adjacent in the raw row sequence. Elevation deltas use the saved frame height predecessor on an accepted metric edge; no new initialization/noise correction is applied.

### Plausible distance increments

Corrected progress is a separate saved output; it never rewrites raw sample distance, speed or native session totals. It must not be rescaled at the end to match a suspect native total. Native recorded totals remain source evidence and must be labeled separately from corrected/estimated progress.

For an incoming frame interval:

1. An explicit break, backward time, nonpositive timed interval, or timed interval of at least 120 seconds starts a new progress part. This 120-second observation budget applies regardless of displacement; Bike's existing map gap rule remains unchanged. Missing time yields unavailable timed progress, never a zero-time interpolation. Untimed distance can still contribute to the separately labeled summary fallback.
2. A speed is usable for this policy when finite, nonnegative and at most 45 m/s. Keep unsupported source readings; do not reinterpret a repeated numeric value as an undocumented format sentinel.
3. A nondecreasing cumulative-counter difference is the first distance candidate. A connected frame-to-frame GPS distance is the second candidate. Counter decreases/resets never subtract progress. A zero counter difference remains a supplied zero. Quantized counters can hold a value and catch up later; filling those flat intervals from GPS would count the later counter movement twice. Source fields being split across rows does not make their zero values missing.
4. Every timed candidate must be at most 45 * dt metres. When both bracketing speeds are usable, also require it to be at most 2 * max(v_before, v_after) * dt + 5 metres. The factor of two and five-metre allowance are explicit conservative tolerances for speed variation, smoothing and measurement noise, not a physiological acceleration law or a claim about Strava. Changes require corpus review; disagreement identifies unsupported progress, not proof of which instrument is wrong.
5. Use the counter candidate if supported, otherwise the connected GPS candidate if supported. If neither is supported and both bracketing speeds are usable, replace the increment with dt * (v_before + v_after) / 2, labeled speed-estimate. If the evidence is insufficient, save a gap rather than fabricate a distance or path.
6. Accumulate accepted increments within a progress part from zero. Removing a bad counter jump changes the subsequent offset permanently; later absolute counter values must not make playback catch up to the discarded jump. A counter drop uses supported GPS/speed evidence or a gap, never negative progress.
7. Save the increment, its source, the part-local progress and an estimated flag. The flag remains true for the rest of a part after any speed estimate. All partial rows at one instant share the same progress value; the incoming increment is stored only on the frame's last row, preventing double accumulation.

At a gap, zero anchors a new local part; it is not a measured zero-distance interval and must not be joined to the preceding part. Untimed progress is null. Unavailable sensors do not become zero. The distance fallback is the sum of available plausible intervals with plausible-intervals provenance; it can be incomplete. Recorded session distance remains authoritative in its separate native summary field.

A GPS rejection does not authorize inventing coordinates. Valid bracketing speed can support estimated scalar progress while the route stays disconnected. Conversely, route continuity alone does not authorize sensor interpolation through unobserved minutes. This model constrains presentation to plausible increments; it does not recover an exact lost trajectory, solve all sensor disagreements or establish a universal sport-specific correction model.

The sample-derived peak-speed fallback uses only policy-supported source speeds and sample-max-plausible-speed provenance. Supplied native maximum speed and every source reading remain untouched. This prevents an unsupported 64.536 m/s source observation from becoming a newly derived advertised peak without inventing a sentinel interpretation.

### Serving and consumer requirements

The bounded owner/selected-recording Progress repository reader returns saved source sample numbers, time, progress part, distance increment/source, part-local metres, status and estimated flag. It enforces SQL limits and returns non-null empty windows. Reads do not normalize or repair observations. Older outputs without these projections remain unavailable until explicit reprocessing.

CreateActivityViews and future race/segment producers must carry the saved recording identity, part boundaries and quality flags into their persisted outputs and cursors. Interpolate only between ordered timed points within one eligible part, preserving source correspondence. Never draw a world-space line across a rejected GPS edge just because scalar distance has an estimate. Duplicate instants do not create an instantaneous speed, extra update or extra distance. Changes in frame support or reduction must not change an advertised peak or effort duration silently.

A window containing estimated/gapped intervals cannot establish a verified segment traversal, personal best, competitive rank or achievement. Matching must also satisfy its ordered route/time coverage requirements. The cumulative estimated flag describes the part\'s absolute progress; effort-relative qualification must inspect interval provenance in its actual source-index window, rather than disqualifying every later duration because of an earlier offset estimate outside that window. Display may show a labeled estimate; verified competitive outputs need supported coverage for their complete window. Saved chart APIs and matching use these decisions. Separate saved effort views, private standings and earned awards support comparison and race playback; the [surface contract](feature-surfaces.md) owns those consumers.

Policy changes require reviewed code and fixtures. No GET upgrades saved results. Owner/source foreign keys, selected-recording/checksum guards, tombstones and user edits remain enforced through the single Temporal DAG.

## Elevation preservation and later correction

Version 1 deliberately applies no new elevation initialization threshold, vertical-speed cutoff, smoothing, terrain replacement or noise correction. The audit's 100-metre/two-second examples are diagnostic evidence, not approved filters. Keep every supported source height. Native FIT ascent/descent wins over a sample-derived total, including when the raw samples contain a height spike.

When native totals are missing, sum positive/negative height deltas only on saved height predecessors. Preserve frame-positive-deltas / frame-negative-deltas provenance. Missing height contributes no delta and is never interpolated or replaced with zero. This is an uncorrected observation-derived total; route filtering is not an elevation correction. Cards distinguish recorded versus observation-derived values through provenance and must not describe the fallback as corrected.

Segment effort ascent uses those same saved height predecessors over the full matched source window, including both endpoint timestamp frames and excluding the incoming edge from before the window. Every frame and height edge must be present; incomplete coverage leaves ascent and grade null, while complete flat coverage yields zero. Average grade is 100 times net rise (ascent minus descent) divided by the matched route distance. It is not accumulated ascent divided by distance. These uncorrected measurements are persisted with the existing recording/definition/source-window ownership and read by activity analysis, segment history and comparisons. An explicit segment rebuild fills older null measurements; no GET computes or repairs them.

A later correction model must have separate outputs and provenance, retain raw heights/native totals, and be validated on initialization jumps, sustained climbs/descents, plateaus, sensor gaps and real MTB jumps before publication. Corrected totals must not silently overwrite recorded totals or their history. Climbs may not claim corrected elevation until that producer exists.

## Source authority, precedence and overlap

The selected recording's typed source descriptor is authoritative for its owner, original URI/hash, inert native filename and optional metadata object reference. Output stages use that saved descriptor, not a later overlapping import's filename/metadata. Object attributes and upload receipts describe their own transfer/retention event; they do not override an existing completed recording.

Activities retains the stable owner/original-hash identity, selected recording ID and checksum used by publication guards. Its duplicate source_uri/original_filename columns are removed. The composite (recording_id, user_pid, sha256) foreign key remains unchanged, as do owner authorization, tombstones, idempotent selection and exact-recording enrichment guards.

Retain original bytes, linked provider metadata, permanent reports and every completed superseded recording indefinitely under the current policy. Retain incomplete/unselected snapshots for explicit recovery as well. There is no automatic normalized-output garbage collector or hidden age limit. Retirement requires a separately implemented, authorized operation that checks all selected/output/report references, preserves originals and deletion fences, and never removes another owner's data.

| Field or relation | Precedence and identity rule |
| --- | --- |
| Supported user-authored title/sport/place/description/notes/gear/purpose | User edits stay separate and win on reads; reprocessing never resets them. |
| Display title without a user edit | Explicitly linked nonempty provider title, meaningful embedded native title, native filename stem, then sport/date fallback. |
| Sport and context | Explicit linked provider sport declarations pass through the canonical mapper with native subtype/context evidence retained. Missing/generic declarations do not prove outdoor travel or erase positive indoor/virtual/assistance evidence. |
| Native measurements and timing | Native values win. Provider totals remain retained comparison evidence. A linked moving duration may fill a missing activity value; it cannot create timing for an untimed route or replace recorded timer/elapsed. No automatic crop, quality replacement or provider-wins metric merge. |
| Place | User edit, meaningful native place, explicitly linked provider place when native is absent, then offline enrichment on the selected recording. |
| Equal original bytes for one owner | Reuse owner/hash activity identity and one recording per original. First committed canonical descriptor wins. A newly verified archive relation may fill missing metadata through the existing replacement stages and expected-selection guard. The old snapshot remains retained; native measurements and user edits remain protected. Existing linked metadata wins over later conflicting provider evidence, which remains retained in its source object and archive report. Plain duplicate imports reuse the current selection and cannot roll it back. |
| Different original hashes for the same apparent ride | Keep distinct sources/activities until an explicit owner-directed association/replacement capability exists. Do not join by start time, route similarity, filename stem or a guessed best source. |
| Provider activity identity | Provider name plus provider activity ID is its own namespace, not a Move activity ID or native filename. Strava CSV Filename is the exact original relation; metadata records original hash, archive hash and entry path and is verified on read. Garmin start-time matches remain diagnostic only; do not apply its summary until an explicit relation is validated. |

Use each export's own schema and units: supported Strava CSV metrics come from the SI block after Filename, not the duplicate display columns. Inspected Garmin summary distances/heights use centimetres and durations use milliseconds; do not reuse Garmin API units for that archive shape. Unsupported or ambiguous schemas require a format-specific adapter and fixture, not a guessed conversion.

## Saved native sessions

The sample stage retains FIT Session messages in typed recording_sessions rows keyed by recording ID and source-order session number. Each row preserves the optional raw message index, declared first-lap index/count, native sport/subsport, native start and message-write instants plus the declared elapsed end and native SI metrics with their origins. Zero remains distinct from the unavailable FIT sentinel. Parent sample-bound fallbacks, provider enrichment and summary fallbacks do not mutate these declarations.

Each stored session owns disjoint, contiguous ranges of samples, laps and events in the parent arrays. When sessions exist, those ranges must cover every row exactly once; invalid ownership is rejected before any sample transaction. A single native session owns all source rows, including untimed observations. Declared lap indexes/counts remain source evidence independent of the actual owned range. Formats without explicit sessions retain their existing parent-owned data.

Session rows are created atomically with samples, included in the normalized checksum, retained in superseded snapshots and removed only with their owning recording. Retrying the same original reuses the completed snapshot. Lap and session persistence share one typed metric mapping. No session rows or source bytes enter Temporal payloads, and aggregate finalization remains owned by the enclosing import.

Multisession FIT uses strictly increasing declared session starts to partition source-order observations/events. A shared or overlapping boundary belongs to the later session. Untimed rows remain with their preceding source-order session; leading rows stay with the first session, and gaps/trailing rows stay with the preceding session. Each session retains its original elapsed end, and observations outside that declared span flag a saved bounds conflict. Empty sessions remain present. Reversed rows that cross a session boundary, missing native intervals, non-increasing declarations and contradictory declared lap ownership are rejected explicitly. Summary message emission order and write Timestamp never establish ownership. The native first-lap index/count takes precedence; missing lap indexes use lap starts. Lap sample windows stay within their owning session. At most 1,000 session declarations are accepted.

The parent retains one original/hash identity. Its start/end span all declared sessions; elapsed comes from that span, while native Activity timer takes precedence over a complete session timer sum. Complete session totals and timer-weighted sensor averages reuse the shared lap aggregation functions. Missing session totals never become partial native totals; existing observation-derived fallbacks remain separately labeled. Equal normalized sports retain that sport; mixed sports retain a multisport parent and each leg's saved normalized sport/context. Native session metrics are never overwritten by parent fallback calculations.

Every nonempty session starts a continuity break. Segment matching and heatmaps select only physical cycling legs; climbs select supported physical land-travel legs. Training sums cycling-leg estimates once into the existing parent daily fact, without incorporating run/swim durations or creating another finalizer. As with other activities crossing midnight, that fact belongs to the parent's start day. An explicit parent sport edit applies to the whole recording. Charts and activity maps retain all legs with breaks. The analysis API reads saved session count and independently paged declarations (25 per page); activity detail exposes a shared-style session card only when multiple sessions exist.

## Historical shape and compatibility decisions

These decisions define supported boundaries; they do not claim that the deferred adapters or models exist.

| Shape | Decision and current support |
| --- | --- |
| Ordinary native recording | One FIT session, one TCX Activity, or one GPX track/route uses the shared typed pipeline. Empty GPS/sensors and valid summary-only native FIT are accepted. |
| Multisession FIT | Preserve one owner/original-hash parent activity identity. Native session declarations now persist in source order under that recording with explicit sample/lap/event ownership and native metrics. Single and multiple sessions use the same output stages with bounded saved session reads. Chained files and unrepresentable ownership remain rejected. Do not split sessions into independent activities or connect their separate timelines. A supplied activity session count must match the decoded declarations; its optional missing sentinel does not override actual messages. |
| Legacy FIT diagnostics | Keep CRC, field-width/padding diagnostics and content validation fatal. Compatibility requires a pinned decoder fix or narrow format-specific adapter with representative byte fixtures and retained originals. No blanket warning suppression, guessed byte patch or reserialization to a fake native original. These historical inputs remain unsupported until that work lands. |
| Strava app-upload JSON | The Strava-owned decoder distinguishes app-upload metadata/data tables from the integration activity/streams bundle and rejects mixed shapes. It accepts the inspected decimal Unix-second time axis and indexed time/latlng/elevation/distance/speed fields, with latitude/longitude in degrees and measurements in SI units. Table keys, field names, duplicate fields and row widths are checked; unsupported table/unit declarations fail explicitly. Accuracy, course and device-time fields are recognized native metadata but do not replace the measured route or timestamps. Preserve row order, fractional timestamps, null measurements and raw pause codes. Every pause marker fences observation continuity without guessing moving time or translating its enum into FIT events. Native timer, elapsed and override-distance totals retain strava/app-upload provenance; other totals remain shared summary-stage work. Exact original JSON remains retained. Metadata-only CSV publication remains separate. |
| Strava API JSON | A separate vendor-owned acquisition/schema adapter may feed the same ActivityImport outputs. It must not be used as an assumed decoder for app-upload originals. Acquisition/account operations remain deferred. |
| Metadata-only Strava archive activity | Retain the exact CSV header plus one exact source record as a content-addressed CSV original, linked to the retained ZIP hash, catalog path and provider identity. The Strava-owned adapter accepts one row without Filename, the inspected UTC Activity Date format, and explicit SI metrics after Filename. It preserves zero/missing values and strava/archive provenance; Calories become joules through the shared conversion. Declared elapsed supplies the end bound, independently of timer/moving time. No GPS, sensor observations, laps, events, local timezone or offset are invented. Existing sample/detail/summary/route stages accept the empty observation set and publish a summary-only activity. CSV remains excluded from manual upload and generic archive original allowlists. Invalid summaries fail per item in the existing report. |
| FIT creator context | File identity and creator device manufacturer declarations supply positive virtual (Zwift) or indoor (TrainerRoad) evidence to the parent and all native sessions. Accessory manufacturers are excluded. Generic linked metadata cannot erase this evidence; saved sport/context fields serve the existing route and load stages. |
| Unknown virtual/indoor context | Keep nullable unknown context. Explicit positive evidence survives enrichment; GPS presence or empty GPS alone cannot establish outdoor/indoor/virtual classification. Spatial consumers keep their stated eligibility contracts rather than inferring a new context. |

Do not claim full-history support while multisession, legacy compatibility or validated Garmin summary association is missing. App-upload JSON acceptance covers the explicitly supported native table shape, not arbitrary JSON exports.

## Normalization across formats

All adapters produce the same typed recording and use shared validation, sport mapping, Prepare and Summarize functions. Format decoding owns unit conversion and native boundaries; producers never calculate a second summary.

| Concern | Current rule |
| --- | --- |
| Dispatch/content | Suffix chooses exactly one adapter. The decoder validates FIT/XML structure; MIME is a hint, not authority. No try-every-decoder path. |
| Supported shape | One FIT activity session, one GPX track or route, or one TCX Activity. FIT validates CRCs/chaining/diagnostics; XML validates root/namespace/version, bounded structure, DTD rejection and completion. An unavailable optional FIT session counter is allowed with one actual session. Multisession/legacy compatibility remains unfinished. |
| Observation order | Preserve every supported observation, repeated timestamp/coordinate, nullable sensor and explicit source break. Maximum 1,000,000 samples. Missing sensors never become zero. Unmodeled FIT messages/XML extension fields remain recoverable from the original. |
| Units/coordinates | Normalize supported units to SI. Coordinates require a finite in-range pair; otherwise retain the sensor observation with null position. GPS does not establish outdoor context. |
| Sport/context | Use one canonical alias mapping. Generic ride does not become road/MTB by guessing. Indoor/virtual/outdoor and assistance are independent nullable facts; raw source declarations remain for reprocessing. |
| Title | User edit wins on reads. Otherwise explicitly linked Strava title, meaningful embedded native title, original filename stem, then sport/date fallback. FIT sport-profile names and TCX IDs are not activity titles. Garmin summary titles are not guessed onto originals. |
| Timing | Retain supplied recorded instants; use earliest/latest valid sample timestamps when native bounds are absent, without changing source order. Never use upload time or GPX document creation. Route-only/untimed input remains untimed. FIT summary intervals and retained message timestamps follow the timing policy above. |
| Native totals | Retain supplied distance, elapsed/timer/moving and elevation totals with provenance. These fields have different meanings. TCX lap TotalTimeSeconds is timer duration, not moving time. |
| Missing totals | Summarize fills missing elapsed from recorded/sample span, distance from ordered cumulative increments or adjacent coordinates, and ascent/descent from altitude deltas. Read saved plausible distance increments and frame height predecessors. CSV moving time can fill a missing activity value, never manufacture route timing. |
| Place | User place, meaningful source place, then saved offline nearest-populated-place label with dataset provenance. This is not street-level geocoding or a boundary determination. |
| Quality | Normalization preserves source rows/native totals, groups partial observations and saves plausible progress with uncertainty. Elevation correction, coordinate interpolation, downsampling and display simplification remain unimplemented. Bounds-valid coordinates and recorded totals are not a quality guarantee. |

Native observations and native totals remain distinguishable from derived/display data. The policies above govern new outputs; later elevation correction or changes to continuity/eligibility require reviewed code and fixtures. History inspection screens do not independently authorize another filter.

## Archive acquisition, paging and recovery

The browser sends filename/provider metadata to embedded tusd. POST creates an owner-scoped transfer; PATCH streams 8 MiB chunks; HEAD recovers byte offsets after connection/API restarts. File locks coordinate PATCH, completion and DELETE. The same owner/provider/endpoint/file identity resumes a saved transfer after reload.

Completion streams the finished staging reader into the retained ZIP, computes SHA-256 and enqueues upload.bulk. HTTP 202 acknowledges retention/enqueue, not parsing. The browser removes tus staging only after that acknowledgement. Completion failures remain visible and retryable. Whole ZIPs are never buffered into byte slices. Moving away from file-backed storage requires choosing the matching resumable backend, not disposable worker storage for uploads.

| Boundary | Limit / rule |
| --- | --- |
| Retained ZIP | 8 GiB, retained forever. PrepareArchive streams and verifies it once into its private preparation scratch for ReaderAt. |
| ZIP structure | At most 100,000 root/nested entries and indexed filesystem entries; at most 16 GiB expanded files. Reject unsafe/duplicate paths, links and unrelated provider layouts. Garmin uploaded-file ZIP parts are expanded during preparation. |
| Native original | At most 50 MiB uncompressed. Garmin nested ZIP part: at most 512 MiB. Strava CSV: at most 16 MiB. Compact artifact: at most 32 MiB. |
| Candidate activities | At most 20,000. Health/settings entries are skipped outside the failure denominator. |
| Strava relation | CSV Filename is the explicit relation. Never equate filename stem with Activity ID. Use the SI metric block after Filename, not duplicate display-distance columns. Retain original/source hashes and scalar metadata. |
| Garmin relation | Native files are usable without summary JSON. No guessed ID/time join; retaining the full ZIP preserves unmatched metadata for future support. |
| Batch cursor | Temporal carries a workspace ID, the next CSV record or lexically sorted extracted file, the Garmin part and completed-part file count. The published immutable filesystem supplies ordering; no pending entries, page lists, extraction manifests or checkpoint objects. |
| Batch read | Read the shared extracted directory and retain at most 50 records' originals/metadata. The batch reader never reopens the original ZIP. Skips also consume the batch budget. Batch descriptors stop at 64 KiB encoded JSON, leaving room for final outcomes; no normalized data is returned. |
| Retry | A read Activity failure repeats its input cursor and at most one batch. Content-addressed originals/metadata and idempotent recording stages make repeated work safe. Heartbeats every 10 seconds indicate liveness only; they carry no recovery data. |
| Settled continuation | Import children run sequentially through ActivityImport with stable archive-entry child IDs. Save the permanent batch outcomes, then continue-as-new with the next cursor, cumulative counts, at most 20 error previews and the latest report reference. No list grows with archive size. |
| Permanent outcomes | A completed batch writes one immutable report containing only that batch's per-file results and a previous-report reference. The final result references the last report, linking all completed outcomes without temporary index versions. These reports are retained audit output, never extraction recovery state. Skip-only batches write no report. |
| Failures | Native Activity retries handle transient I/O. Invalid files fail individually; successes remain. More than 2% failed candidates fails the archive; exactly 2% is allowed. Error previews are bounded; full outcomes remain in permanent reports. |

Archive Activity inputs/results and continuation arguments have a separate 128 KiB encoded-JSON budget, checked at producer boundaries. Count limits do not substitute for encoded-byte limits. Single descriptors that cannot fit fail explicitly before entering Temporal. No file bytes, sample arrays or recording bodies cross these boundaries.

A batch cursor advances only after all its imports and its permanent report have completed. Temporal history recovers completed commands after a worker restart; a lost Activity completion can repeat retention of the same batch. Stable child IDs and idempotent saved stages prevent duplicate activity data. Continue-as-new starts only at settled batch boundaries.

The parent BulkUpload workflow owns this lifetime:

```mermaid
flowchart LR
    ZIP["Retain original ZIP forever"] --> PREP["PrepareArchive"]
    PREP --> DAG["Provider DAG: batches → shared ActivityImport"]
    DAG --> CLEAN["CleanupArchive"]
```

PrepareArchive builds in a private attempt directory, including supported Garmin nested parts, and atomically publishes only complete files. Retries reuse the same published workspace. A per-workspace filesystem lock serializes preparation/cleanup and lets a retry discard interrupted attempt files before rebuilding. IDs include the parent execution identity, so two imports of the same ZIP cannot clean up each other's files. File enumeration is deterministic and Strava cursors count CSV records, including quoted newlines.

The preparation/cleanup worker polls archive-preparation with ARCHIVE_WORKER=true. Its retained-upload mount is read-only and its ARCHIVE_DIRECTORY mount is writable. The import worker mounts ARCHIVE_DIRECTORY read-only and polls activity-ingestion. Both use the existing import-worker executable; only the role and mounts differ. Shared application storage survives worker restarts and must remain available for the active DAG. It is separate from disposable build caches.

CleanupArchive is scheduled by the parent after the provider child settles across all Continue-As-New batches. Cancellation waits for the child and the active batch read to acknowledge cancellation before cleanup runs in a disconnected context. Cleanup is idempotent and the DAG remains open while transient cleanup failures retry; it removes only that execution's workspace and interrupted preparation attempts. Saved activity sources and metadata are permanent references outside the workspace, so later reprocessing/derived stages remain valid. A new full replay prepares a new workspace from the retained original.

Forced Temporal termination bypasses workflow cleanup code. Operator cleanup for terminated/abandoned executions remains necessary; no automatic sweeper is implemented. Storage must also be sized for concurrent active DAGs, since each can require up to 8 GiB source scratch plus 16 GiB expanded files and nested-part scratch. The companion infrastructure change provides a separate configurable workspace PVC and the two mount roles; applying it and live acceptance remain separate.

Owner-scoped status reads native Temporal state without reparsing or restarting work. Explicit Rerun retained ZIP starts a full pass after a closed execution, including success; an active execution is reused. Completed recordings stay immutable; code changes do not automatically replace them. Status beyond Temporal retention becomes retained/reprocessable; permanent archive history and a live per-file archive stream remain unfinished. Abandoned tus staging cleanup and explicit retained-output retention remain unfinished.

## Serving and named outputs

Current list/basic detail reads saved fields only. List pages default to ten activities, filter by canonical sport before keyset pagination and bind cursors to the selected filter. Responses contain route availability without loading observations. Route reads resolve the owner's selected recording once, then read its saved multipart display and availability, preserving breaks and the 100,000-point/1,000-part bounds. Saved charts, native lap fields and matched segment efforts are served by the detail-card API. Each output reports its own availability, described below. Saved previews, heatmap contributions, typed effort comparison points, private standings and earned awards have independent producer activities. Their bounded read and privacy contracts are described in the [surface contract](feature-surfaces.md). Fitness/freshness has separate load and daily-history producers. Add each as a concrete Activity with a persisted output, stable domain key and explicit inputs, outputs and completion rules. Pass selected recording IDs/references, never sample arrays. Empty GPS/sensor output is a valid result where source data is unavailable.

| Stage (implemented or planned) | Inputs and persisted output | Required decisions/dependencies |
| --- | --- | --- |
| CreateActivityViews | Full saved observations → bounded route/chart/lap projections with source sample-number correspondence | Reuse saved edges, corrected progress/uncertainty and uncorrected elevation provenance; choose measured display tolerances/budgets and concrete projection inputs. Display reduction never replaces full matching/training input. |
| CreatePreviewImage | Selected saved route + light/dark theme → cached snapshots | Dedicated internal renderer; authorized saved-byte reads. Multipart routes retain separate paths over the same detailed basemap. No read-time rendering. |
| CreateHeatmapContribution | Eligible selected route parts → saved map coordinates and geographic bounds | Selection saves owner/sport/date/eligibility and pending state; generation verifies the actual selected checksum. Preserve breaks, exclude indoor/virtual/non-cycling recordings, and invalidate on reclassification/deletion/replacement. Tiles count distinct activities without joining source records or transforming history on GET. |
| MatchSegments | GiST spatial candidates + full ordered samples + fixed segment geometry → distinct ordered effort windows | Direction, timing, repeated traversals, stable traversal index and route identity. Windows reference sample/time/distance bounds without copying the full recording. |
| CreateEffortViews | Saved effort windows → at most 2,000 typed comparison points per effort | Preserve actual elapsed time, nullable sensors, endpoints and stable selections; never assume constant speed. |
| CreateStandings | Current owner-visible timed efforts → persisted competition ranks | Ties share rank. Date filters select attempts; ranks remain all-time. No cross-owner publication. |
| CreateAchievements | Chronologically ordered current timed efforts → earned first/best/matched-best awards | Later faster efforts do not erase earned history; explicit invalidation and rebuilding handle removed inputs. |
| AnalyzeTraining | Full timed sensors + saved athlete/profile/threshold configuration → activity/session load facts | Define supported models and missing-data policy. Untimed/GPS-only input must not fabricate power, intensity or load. |
| UpdateFitnessAndFreshness | Saved load facts + affected date range + model/profile snapshots → daily history, fitness, fatigue and freshness projections | Define model/time-window semantics and historical rebuilds. Late imports/edits/deletes invalidate affected history. No history-wide calculation on GET. |

The current pipeline uses the FIT declared-interval rule and canonical source descriptor and implements shared partial-row continuity plus plausible progress. Elevation correction and the unsupported history adapters/models above remain separate implementations. Edit/delete and sport/training/race classification use owner-scoped API mutations. Per-activity explicit reprocessing and invalidation of matching, fitness, previews, heatmap contributions, standings and awards are implemented; future producers must extend those invalidations. Existing edit columns and archive replay do not provide those product capabilities.

A new producer should retain a source and call ActivityImport. A new file format should implement the common recording adapter and reuse normalization/output stages. A new derived capability should append its own persisted output stage with explicit dependencies. No generic ledger, second coordinator or user-wide lock is needed.

HTTP requests and response envelopes live in internal/api/models; shared limits, cursor serialization and result windows live in internal/api/pagination. The API request owns sport validation, page limits and filter-bound cursor encoding/decoding; cursors use the indexed timestamp precision without reducing the returned recording precision. Repositories own Ent and SQL selection. HTTP handlers only adapt the authenticated principal, request and response.

## Verification and speed

Normal local hooks use fixture unit tests, SDK workflow mocks and in-process API seams. The Go unit task never enables database cases based on environment variables. All SQL/PostGIS tests and their private database helpers live under tests/integration with the integration build tag; test:integration runs only that area on the separate SQL runner. Unit tests keep mocked repository boundaries, and lint rejects direct database connection imports in unit tests/helpers. The local test-postgres service uses the pinned PostGIS image and a bounded 512 MiB tmpfs for its entire data directory, with no persistent test data volume or published port. Default CI uses unit fixtures and mocked repositories, with no database server or test data volume. The pinned strict Woodpecker schema does not accept a tmpfs service definition; database-backed CI is not enabled or claimed. Application PostgreSQL and uploads keep their persistent storage.

The Go task has a 90-second deadline and a 60-second per-package timeout; ci:check has a two-minute deadline. These fail slow runs without removing checks. Tool/compiler/package caches remain shared. Dependency setup, release image publication and deployment are outside the check-task deadline; actual end-to-end CI/CD duration must still be measured on the runner. See the test map for service lifecycle and commands.

Fixture/repository verification is not an upload-to-production acceptance claim. Confirm compatible PostGIS, migrations, exact API/worker images and an authorized live import/replay before claiming deployment or recovered history.

## Activity presentation

- List cards follow Bike's full-width route-above-card layout, sport icons, title/place/time metadata and five metric tiles. Use saved summaries, batched earned highlights and cached map images. When no compatible snapshot exists, the separate-part SVG remains the fallback. Cached previews avoid list-card geometry reads.
- Reuse Bike's icon-and-text sport menu, keyboard navigation and compact square upload link. Keep the sport filter in the URL and use cursor-backed infinite scroll for the activity list; reset the feed when the sport changes and retain valid no-route/empty/error states.

- Detail uses Bike's header/actions, primary summary, activity data, interactive route map, segments/climbs tabs, zone distribution, ride signals and lap cards. The map reuses Bike's light/dark OpenFreeMap styles and preserves disconnected route parts. Data, metadata and route reads are live; analysis cards read saved signals, laps and segment efforts. Climbs read their own saved producer; configured zone distribution remains a separate workstream. Unsupported segment-building, source-download and derived-data actions are omitted.

## Manual upload receipts

- Retain the original and an owner-scoped receipt before enqueueing. Return the receipt ID, filename, size and queued time rather than a private object URI. Persist processing/completed/failed/cancelled outcomes and an optional resulting activity link; stale processing cannot overwrite a terminal result. Record enqueue failures visibly.
- Receipts outlive Temporal retention and begin with this release. Do not invent times/outcomes for older retained files. Existing archive upload/status/report behavior remains separate.

Upload history stores scalar typed columns. Its request model owns limits and cursor handling; cursors contain only the queued timestamp and upload ID and are never persisted. Handlers, services and repositories use the same ListRequest and UploadListRequest models from internal/api/models; there are no parallel domain query DTOs. The repository builds an owner-scoped indexed query and returns typed rows.

- The picker accepts multiple native files using the generated suffix allowlist and existing 50 MiB limit. Queue files independently and show immediate per-file success/failure feedback. Preserve archive uploads on the same page.
- Show durable uploaded-file history with status, filename, queued time and completion links. Use the shared numbered pagination control and cursor-history hook rather than appending uploads. Poll only the displayed page while its uploads are active, stop at terminal outcomes and refresh activity reads when processing completes. Other lists use numbered pagination; only activities use infinite scroll.

## Activity management

PATCH edits title, sport, training/race purpose, location, description, private notes and gear display name using typed columns. Empty location restores the source/resolved location. User edits survive reprocessing; source headers and measurements remain unchanged. DELETE records a tombstone and clears upload-history links transactionally. Public list/detail/route/spatial reads exclude deleted rows, and late ingestion cannot revive them or relink a receipt. Retained originals and recordings remain available for explicit reprocessing.

## Detail-card contract staging

GET /activities/{id}/analysis authorizes the selected recording and reads its saved charts, native laps and matched efforts. Climb and zone producers are described below. GET performs no derivation or pipeline repair.

## Saved ride and segment views

Native decoding retains lap declarations in typed columns with metric provenance. TCX includes distance, timer, average/maximum heart rate, maximum speed, calories, cadence and the standard LX speed/cadence/power extensions. Calories use 4,184 joules per kilocalorie in saved energy_j; the UI converts back to kcal. Field definitions follow Garmin's [TCX schema](https://www8.garmin.com/xmlschemas/TrainingCenterDatabasev2.xsd) and [activity extensions](https://www8.garmin.com/xmlschemas/ActivityExtensionv2.xsd).

Lap duration_seconds remains elapsed time, and timer_seconds is a separate nullable field in saved API/UI reads. TCX TotalTimeSeconds is timer time. A native lap start wins; otherwise use the earliest timed lap observation. The latest timed observation supplies the lap end; source order and continuity are unchanged. Elapsed is the nonnegative bound span and is never inferred from timer duration. Preserve native average speed; when missing, divide native lap distance by positive timer duration, or by positive elapsed only when timer is absent. A zero timer cannot supply a denominator. Each derived metric retains its specific origin.

CreateActivitySummary rolls up TCX distance, timer and energy only when every lap supplies the quantity. Lap maxima likewise require complete declarations. Average speed, HR, cadence and power use timer-weighted lap averages only when every lap has a valid timer and every positive-duration lap supplies that average; zero-duration laps have zero weight. Missing coverage does not become zero or a partial native total. Existing sample-based fallbacks remain available with their own provenance. Native summary values are never overwritten, and no new DAG, parser version or automatic repair is introduced.

CreateActivityViews runs in the independent enrichment child after route completion and source selection. It reads saved native observations and saved decisions, merges same-instant supplemental sensors without changing raw rows, and publishes at most 2,000 source-indexed display points atomically. The axis begins at the first timed observation. Untimed/reversed clocks are omitted with a visible break; every skipped gap survives reduction. Points use part-local corrected progress and retain estimation and progress parts. The source-index stride bounds responses without claiming preservation of extrema; chart labels describe shown peaks. Original observations remain matching inputs.

Activity analysis reads saved charts and native laps plus saved segment efforts for the selected recording. Independent lap/effort pages contain 25 rows and total counts; a recording_id can bind subsequent pages across reprocessing. SQL applies limits, and a read-only repeatable-read snapshot keeps the selected source, saved counts and effort pages consistent during replacement or definition deletion. Saved personal ranks are populated after standings complete. Overall ranks remain null without cross-owner publication; segment ascent and grade read saved effort measurements; climbs read their saved windows and metrics; unsupported zones remain empty. Its status object reports signals, segments, effort_views, laps, climbs and heart_rate_zones independently as pending, ready, empty, unavailable or failed. The selected recording ID and checksum identify all results. Existing recording_views and recording_match_summaries rows supply completion; completed empty output is distinct from absent output, and saved completion wins over earlier failure diagnostics. Matching completion includes every current owner-owned definition; effort playback separately requires all matching work and saved effort views. Per-effort playback_status controls selection links. Readiness is a typed per-recording output, with no manual version or coordinator. Climb completion comes from recording_climb_results, including unavailable input and completed zero-climb outcomes. Other unsupported producers remain unavailable. The UI polls until every supported output reaches a terminal state. Each recording/segment pair saves its completed match result atomically with its efforts, including zero-match results. Deletion removes the corresponding results. GET never parses, matches or repairs.

ActivityImport matches after selection and before optional place resolution. Segment uploads start a bounded selected-history rebuild, covering both import orders. Matching uses saved accepted GPS, source predecessor and progress decisions. Estimated intervals within the effort are ineligible; estimates earlier in the same part do not disqualify an otherwise supported later traversal. Per-recording/definition replacement is atomic and repeatable, with stable effort IDs. Reads follow only the selected recording, and deletion removes definitions/efforts or hides activity output. Ranks and earned awards are read only from their separate saved producers; GET never infers them.

A recording_match_summaries row retains the activity, owner, selected recording/checksum, effort count, matching/playback completion and publication time. Matching completeness includes all current owner definitions, including zero-match results; playback requires all corresponding saved views. New or deleted definitions invalidate that owner's summaries in the definition transaction. Same-source duplicate uploads and repeated absent deletions leave current summaries intact. Matching/view writes and source invalidation clear only their recording's summary. Publishers share-lock the existing owner row before their sorted recording/selection locks; definition changes take the conflicting owner lock first. Publishers for different recordings can proceed together, and a definition change cannot race a late ready publication. No raw data or point scan is needed.

After definition deletion, independent bounded matching-summary and activity-achievement refresh children are durably started. Metadata publication never matches routes, generates playback, computes awards or rebuilds fitness. The normal import finalizer does not rescan history for readiness; per-activity stages already publish it. A missing summary remains pending until the producer publishes it.

The pre-release initial migration creates only the current schema, without retired pipeline counters or historical data conversion.

## Explicit replacement and independently retryable analysis

Source publication completes samples, detail, summary and route, then selects the saved activity. Every input uses the same activity.import workflow; there is no archive-specific import workflow. It durably starts optional activity.enrich with parent-close abandonment and awaits CreateActivityLoad plus the paged SegmentMatches workflow. Those independent fact outcomes and failure markers settle before the import returns. Analysis failure does not turn an already saved source into a failed file; cancellation remains explicit. Charts, previews, heatmaps and place lookup do not hold the aggregate barrier. The existing preview Activity uses the activity-previews task queue with one execution slot per import-worker process, matching the serialized browser renderer. Excess previews wait in Temporal before their execution timeout starts; sample processing, matching, signals and heatmaps keep their ordinary ingestion capacity. Maps rebuilds use the same preview queue. No new workflow, database queue or finalizer is introduced.

The enclosing operation owns import.finalize. Manual receipts record saved-source completion, then durably start one independent finalizer. Live Strava delivery and the individual provider entry do the same; provider deletion also finalizes fitness and segment history. Archive upload.bulk and first-connect strava.backfill await all their paged children and then await one finalizer, including partial failure. The Strava page workflow carries only its connection/window, failure count and page; capture children never publish aggregates. Explicit analysis/native reprocessing uses activity.rebuild-analysis to refresh facts and finalize once. FinalizeImport starts fitness.update and segments.refresh-analytics independently so a failed branch cannot prevent the other from being attempted.

FitnessUpdate retains its bounded missing-load repair and idempotent daily publication. SegmentMatches writes match results, effort views and their saved readiness; it never creates standings or awards. Segment-definition import similarly has a paged matching child followed by one publication of that definition, including partial failure. The import finalizer currently pages every owner definition once. Per-activity invalidation is restricted to the old recording's outputs; the finalizer owns refreshing shared ranks and awards. The single publication pass remains simple; no generic batch ledger or unbounded ID list is introduced.

Batch cancellation and archive preparation failure skip finalization; the daily fitness repair does not repair segment history. A cancelled child stops archive entry processing instead of becoming a bad-file count. The archive screen explains incomplete aggregate history and an explicit rerun of the retained ZIP. A finalizer or cleanup failure after a completed import preserves its known counts and permanent-report reference in the existing ArchiveFailed details. Status exposes those counts and the bounded failure explanation. Cancelled/terminated runs have no complete summary; expired history is retained/reprocessable, not an invented success or zero-file result. When import and publication both fail, the original import failure remains primary and the finalizer execution records its own error. The [recovery guide](../operations/import-recovery.md) distinguishes a whole-source rerun, a saved-analysis rebuild, native reprocessing and owner aggregate publication. No background reconciliation or automatic replay is introduced. A separate daily parent repairs eligible missing loads and publishes each tracked owner's history. Schedule ownership lives only in internal/scheduler and is initialized at worker startup.

View, matching and fitness failures are recorded through their own domain-specific Activity entries and do not prevent unrelated analysis attempts. Their public failure fields distinguish unavailable analysis from a completed empty result. Rebuild analysis retries saved observations explicitly; GET never repairs them.

SegmentMatches calls MatchActivitySegments once, then CreateActivityEffortViews once. CreateMatchingSummaries runs after each attempted stage, including partial failures, and publishes saved effort counts, matching completion and playback readiness without loading observations or points. It clears matching diagnostics only when both outputs are complete. Matching pages definitions within its existing repository loop while retaining one loaded recording; effort-view publication reads that recording once for all of its current saved efforts. Temporal carries only the compact activity reference. Segment imports rebuild only their own definition across pages of selected activity references. Matching uses current public cycling eligibility in addition to retained indoor/virtual evidence. Sport edits invalidate previous results transactionally; publication checks the current selected recording/checksum and the sport used for matching. Unknown/non-cycling/trainer/virtual classifications cannot establish XC/DH efforts.

POST `/activities/{id}/rebuild` authorizes the selected source and starts its saved-output enrichment. POST `/activities/{id}/reprocess` starts activity.reprocess against the exact selected original. Its distinct CreateReplacementSamples Activity decodes that retained original into a new opaque snapshot ID, then reuses the ordinary detail/summary/route stages. SaveReplacementActivity is a separate Activity that locks the stable activity and publishes only if the expected selection/checksum remains current. A retry of the same publication succeeds; a newer replacement or deletion wins. Old complete recordings remain readable until the switch, and superseded recordings remain retained. User edits stay separate. No manual parser, schema or projection version counter is added.

Changing code or replaying an archive still does not silently replace a completed native recording. Use the explicit per-activity reprocessing operation when native normalization must be updated. The current UI queues these operations and tells the rider to refresh after completion; durable live reprocessing progress is a later capability. Fitness has its own bounded saved history, backfill and daily rest-day publication, specified in [fitness and freshness](fitness-freshness.md).

### Saved effort telemetry

The existing effort-view stage reads the selected complete recording and saved normalization decisions. It attaches same-instant supplemental sensors to accepted GPS source rows, including sensors adjacent to either end of an effort window. Values follow the common observation-frame and supported-speed policy. Point reduction selects at most 2,000 eligible observations, preserving endpoints, source indexes and skipped continuity breaks. Full-resolution matching and training inputs are unchanged.

Effort progress uses saved distance within one progress part; flat counters fall back to the connected geographic curve. Elapsed time uses the restored source timestamp, including sub-microsecond precision. The producer replaces only the selected recording’s effort views under the existing recording lock and checksum guard. A targeted definition rebuild uses the same producer with a definition filter; activity imports publish all of their effort views together. Comparisons read saved points, never derive on GET. The effort-view producer saves cadence and source correspondence during ingestion; requests never trigger rebuilding.

### Bounded route display

The existing route stage saves complete normalized route_parts from accepted GPS observations, then publishes one ordered multipart display in recording_route_displays in the same transaction. When a recording has more than 100,000 route points and no more than 1,000 parts, display generation applies [PostGIS topology-preserving simplification](https://postgis.net/docs/ST_SimplifyPreserveTopology.html) to each part with a fixed tolerance of 0.00005 degrees in EPSG:4326. Otherwise the saved display preserves every source vertex. This is a display policy, not a distance/elevation correction. Parts and their endpoints remain separate; no edge is introduced between parts. Full route geometry remains the input to heatmaps, and full observations remain the input to matching and measurements. The separate display is serving data; source route parts remain retained.

The stage saves exact source sizes and the simplification flag. Stored generated columns derive actual display part/point counts and availability when geometry is written, including direct oversized writes. GET reads those saved facts and serializes geometry only when ready; it never aggregates sizes, checks every part or simplifies geometry. At most 100,000 points and 1,000 parts are returned. Larger output is unavailable with point_limit or part_limit; no GPS is empty. Ready simplified routes are labeled in the UI. has_route reads the saved source count independently of display availability. The producer writes geometry and its metadata together during ingestion.

## Display preferences and paged laps

The existing user profile stores one display unit choice: imperial by default, metric, or Bike-compatible mixed (kilometres, mph, metres). PATCH `/account/preferences` validates that choice and updates only the authenticated owner. Current/synchronized profile responses expose it; OIDC identity synchronization preserves it. The generated API contract supplies the UI type. Shared presentation formatters consume the profile context for list/detail metrics, native laps, chart summaries/tooltips and segment distances. Saved SI measurements and analysis jobs are unchanged by a preference update. No source reprocessing or aggregate publication is needed.

The lap card uses `lap_count` for its heading, independently of the current 25-row page. It shows the saved lap-processing state and does not label pending, failed or unavailable output as zero completed laps. Completed empty lap output remains an honest empty state.

## Saved climb analysis

The independent activity.create-climbs presentation stage consumes full saved observations and their existing height/progress decisions. It runs alongside chart/map work; failure is recorded independently and never causes another owner-history finalization. The ordinary explicit analysis rebuild reruns it from saved observations without decoding the original.

Physical cycling, running, walking and hiking are eligible; indoor/virtual context, unsupported sports or no usable height/time/progress intervals yield unavailable results. Each candidate stays within consecutive supported timestamp frames: present heights and time, saved height predecessors, one progress part, non-estimated incoming progress, and a positive interval shorter than 120 seconds. Missing values, breaks, reversed time and unsupported intervals finish the prior candidate and start fresh. An estimate before a later candidate does not poison that candidate's relative distance.

Use Bike's 20 m net gain, 300 m distance and 90-second minimums, including exact boundaries. Track the valley and highest crest; a drop of at least 5 m confirms the summit, and end-of-continuity/end-of-recording also finishes the candidate. Equal summit heights retain the first crest time. Bike's 8 m valley-reset branch was unreachable after its 5 m summit-drop branch and is not a separate rule. All heights remain uncorrected. Save both cumulative ascent and valley-to-crest net gain; average grade is net gain divided by saved supported distance. No climbing category is invented.

Completion and climb rows publish atomically under the selected owner, recording/checksum and sport guard. Stable IDs derive from recording identity and source bounds. Each row retains activity-wide sequence, inclusive source-frame bounds, progress part, part-local start/end metres, distance, duration, ascent, gain, grade and its saved PostGIS multipart GPS overlay. No JSON recording or route blobs are persisted. Sport edits, deletion and recording replacement remove only that recording's climb completion/rows through the recording key and cascades. Late tasks cannot restore replaced/deleted outputs.

Analysis returns 25 climbs per independent numbered page with a total count and selected-recording guard. Sequence numbers do not restart on later pages. A selected-climb route endpoint returns only its owner's currently selected saved overlay. Overlays retain disconnected GPS parts and original endpoints; the existing 100,000-point/1,000-part display bounds produce explicit unavailable output rather than truncation. The Go window projector counts all accepted line parts and vertices before allocating a bounded overlay; singleton fixes are excluded. New climb rows save those exact source sizes even when too large to display. Stored generated columns retain the actual saved overlay sizes and availability, so GET neither counts geometry nor decides display limits. No GET detects climbs or reconstructs overlays.

## Configured heart-rate zones

The authenticated account owns dated threshold settings: exactly four strictly increasing integer ceilings from 40 to 240 bpm, or an empty set to disable zones from that date. Effective dates start at midnight UTC. Select the latest setting at or before the activity start; missing start or applicable settings cannot establish zones. Account reads use bounded numbered pages. Saving settings never launches a history-wide rebuild or overwrites completed activity results. Future calculations and explicit activity analysis rebuilds select the applicable settings.

`CreateHeartRateZones` is a named activity before `CreateActivityLoad` in the existing import/analysis path. Matching runs alongside this dependency; optional enrichment remains independent. Zone failures record both zone and load failure rather than publishing an unsubstantiated fallback. Go calculates from full `ObservationFrames`, including same-instant sensor-only rows, independently of GPS and chart reduction. Each forward interval must be shorter than 120 seconds, have positive finite HR at both endpoints, and have no source break at its end. Save the whole-recording distribution and separate native-session distributions with their existing source-order indexes. The load stage reads those facts and uses cycling sessions only; it does not rescan observations. Assign each interval to the left endpoint's zone, with exclusive lower and inclusive upper ceilings; no interpolation or average-HR fallback is used. A high-water timestamp prevents repeated/reversed observations from counting the same time twice. Missing timestamps interrupt eligibility.

Shares use classified seconds only. Unclassified seconds are the forward observed timestamp extent minus classified seconds, including missing readings, breaks and long gaps; neither value is native timer/moving duration. No last-sample duration is invented. Missing thresholds or no eligible HR intervals produce an unavailable completed output with no zone rows. Never infer thresholds from age or native averages.

Publish a typed completion row, exact applied effective date/ceilings, classified/unclassified seconds and five typed zone rows atomically under owner, selected recording and checksum guards. The copied settings remain the calculation provenance even if that account setting is later edited. Reruns replace only this recording's zone output. Recording replacement, sport-edit invalidation and deletion remove its saved output through the existing recording key; no other activity history is locked or refreshed by this stage. Failures have their own diagnostic and state. GET reads saved output, never recalculates or repairs it.

## Historical segment award chronology

Matching publishes each effort with its activity, recording and owner identity plus its exact first observation time and sub-microsecond remainder. The existing per-definition finalizer reads these saved effort facts directly, without joining activities, recordings or raw samples. Whole-activity start dates and sample indexes cannot order efforts across recordings. Exact-time ties use stable effort ID order. A small Go running-best calculation assigns first, personal-best and matched-best; invalid or untimed durations receive no award. These historical labels remain separate from current competition ranks, where equal durations share a rank. Results are published in batches into segment_awards with direct activity, recording, segment and owner links, earned time, duration and the named award kind. Activity highlights read these saved awards; only the current editable segment title is joined from its definition. Matching retains selection/checksum guards and existing effort foreign keys cascade local replacement, deletion and rematching. Indexed owner/segment keys bound finalizer replacement; no workflow, counter or history ledger is added. Matching and finalization populate these fields on first ingestion and replace their owned outputs on explicit rebuild.

## Saved analysis counts

The sample/detail/summary writers retain lap_count with the recording header. Matching writes effort_count on each recording/definition result; climb publication writes climb_count on its existing completion row; effort-view publication writes point_count and the recording identity on its completion row. Counts and their child rows commit together, including zero results, and retries replace the scoped values. Foreign-key cascades retain the existing replacement/deletion boundary.

Analysis reads those saved values. Playback readiness does not open segment_effort_points; each effort uses its saved point count. The current per-recording aggregation of completion rows and check for newly added definitions remain explicit audit follow-ups in ING-27. The producer saves counts with its outputs; GET never repairs missing publication or changes history.

## Segment summaries and generated result counts

CreateStandings consumes only generated effort facts in duration order. A shared Go calculation counts all attempts, excludes missing/nonpositive/nonfinite durations from timing, assigns competition ranks (1, 1, 3) and retains the personal best. Batched standings and the segment_summaries row commit together under the existing definition publication lock. The summary contains attempt count, timed count, best duration and calculation time; an absent row means no summary has been published, while zero attempts is a completed empty result. The enclosing finalizer publishes standings and summaries together.

The list and detail readers fetch saved summaries for only their selected segment IDs. UI results are labelled as the last completed calculation. Individual recording replacement, sport edits, deletion and matching leave this shared summary untouched until the enclosing finalizer runs; they do not contend on a per-segment summary update for every import. Deleting the definition cascades its summary. This publication model does not claim a live processing/failure state; ING-17 retains that segment-list work.

Recent, fastest and award page totals use their respective generated fact tables and indexed owner/segment/time filters. Page counts describe current rows, independently of the last-completed summary, so pagination stays consistent with in-progress imports. Date ranges use exact effort start time, including its saved nanosecond remainder, with an inclusive start and exclusive end. Activity/title joins remain only for the bounded displayed page and selected comparisons. Read-only repeatable-read transactions keep counts/pages and comparison headers/points in one snapshot during replacement or finalization, without locking activity rows. Current editable titles are not copied into immutable result facts.

## Activity achievement publication

After RefreshSegments finishes all definition pages, it runs activity.refresh-achievements once. Targeted segment rebuilds do the same after their definition's standings/awards publish, including successfully published partial history. This child reuses the existing selected-activity pager and continues in pages of 25 compact source references. Each page performs one named CreateActivityAchievements stage; it never matches, parses recordings or rebuilds fitness. Failed segment publication leaves the previous activity summaries in place until an explicit successful retry.

The producer locks only its selected page's recording headers and activity selections, checks the current recording/checksum and owner, then reads generated standings for current personal ranks one through three, ordered by rank, exact start time and effort ID. It saves the complete podium count in activity_achievements and the first ten references, including their saved personal rank, as typed activity_achievement_highlights rows. Equal times keep their competition ranks. It publishes the page in one transaction with calculation time, including completed zero-result outputs. Standing row share locks keep definition deletion from racing a stale summary write; originals and raw observations are never loaded. No versions, coordinator, per-import ledger or reconciliation job is introduced.

Historical first, personal-best and matched-best events remain separate saved awards on effort details. Feed highlights show current PR (gold), 2nd best (silver) and 3rd best (bronze) results; they do not imply public KOM or cross-owner ranks. Activity list/detail reads saved totals and selected references only; current editable segment titles are joined for those bounded references. The UI shows the full count and truncation. Missing publication stays distinct from zero. Page source references bind enrichment to the same selected recording, preventing replacement output from appearing beside an older activity summary.

Source replacement, sport changes, deletion and rematching clear only the affected activity/recording summary. Standings and award recalculation do not cascade another activity's last published highlights. Definition deletion captures its dependent activity IDs from generated efforts, deletes the definition and cascaded results, then clears those activity summaries in the same transaction. The API first resolves the owned definition, then starts segment.delete with its existing ID, owner and creation timestamp. No rows are changed if enqueue fails. The workflow retries deletion and waits for durable creation of the independent matching-summary and achievement refresh children without rebuilding fitness or waiting for their completion. Concurrent deletes return a retryable conflict; cancelling an HTTP wait does not cancel accepted work. A missing row succeeds on deletion retry, while a different creation timestamp preserves a later upload of identical bytes. Only the producer publishes a completed calculation.

### Pre-release schema policy

Move has no production data to migrate. The initial migration creates the current schema directly. Reset pre-release databases when that schema changes; do not add historical backfills, data conversion migrations or compatibility paths until a working product needs them. Runtime retries, retained-source rebuilding and scoped replacement/deletion remain part of normal ingestion.

### Grouped segment runs

The existing matching stage saves one summary on each recording/segment match result: full run count, stable best-effort identity, peak heart rate from full observation frames and the first-to-last run trend. A faster/slower trend requires a change of at least the larger of eight seconds or three percent of the first run, rounded to seconds. Missing timing or sensor observations remain unknown; recorded zero remains zero. Per-effort peaks are saved before playback reduction. No workflow or source version is added.

The existing recording matching publication also saves the matched-definition count. Owner-authorized activity segment and per-segment run endpoints read these facts in a selected-recording snapshot with 25-row pages. Pagination may pin the recording identity; replacing the recording rejects the old selection. GET does not rescan observations, playback points or all efforts to calculate totals or bests. All fields are present in the fresh-install schema and produced on first ingestion. The activity UI groups segments, loads run pages on expansion and uses saved private ranks and earned awards. Public leaderboard populations remain unsupported.

### Segment comparison distance axis

The shared static-route normalizer computes cumulative distance for every segment point alongside the total distance. Segment definition publication retains these values with the original ordered geometry. Matching and owner-authorized route reads share the same bounded saved-point reader. Comparison elevation, elapsed-time lines and playback use that saved distance axis; GET never recomputes route distance. Fullscreen race views use the same selected attempts and interpolation as segment comparison, preserving saved gaps and missing sensors.

### Activity map layers

The existing matching stage saves accepted GPS parts for every matched source window in its recording/segment result. Repeated runs remain separate parts. The matching-summary stage publishes whole-layer availability and the existing climb stage publishes its own map availability. Both use the shared route display bounds; an oversized layer is unavailable as a whole rather than silently truncated. No new workflow or coordination stage is needed.

The activity map endpoint reads the route and completed layers in one owner-scoped, selected-recording snapshot. It reads saved geometry and current segment titles, without raw observations or request-time matching. Existing recording invalidation, definition changes and climb replacement own cleanup. The UI keeps map instances and cameras through layer selection and basemap changes.

### Derived-output transaction locks

Derived writers acquire the recording before its activity selection. They serialize on the existing recording row using PostgreSQL's no-key-update lock: the retained recording key remains immutable, and foreign-key reference checks from selection edits can proceed. The activity selection lock and checksum/sport checks still fence stale publication. Source decoding stages retain their own recording transaction; no coordinator or additional lock table is introduced.

Activity route details initially select populated climbs when matching has completed empty. Other matching states remain visible, and an explicit tab choice survives analysis polling and pagination. Shared charts shrink to the available card width on mobile; the server-rendered initial dimensions do not impose a minimum layout width.

### Saved map refresh and partial failure

The explicit map rebuild reuses the normal heatmap and preview activities, with the same bounded retries as other analysis work. Each selected-history page schedules its independent outputs before waiting. Failed outputs do not prevent the remaining page or later pages from running; continue-as-new carries only the accumulated failure count and the selected-history cursor. The terminal workflow reports partial failure after all pages settle. Preview work retains its dedicated serialized worker queue; no fitness or segment finalizer is added.

Tile clipping can produce geometry collections containing route lines and isolated boundary points. Heatmap decoding keeps every line as one activity contribution, preserves separate parts and ignores points, so density still counts an activity once per pixel. The UI refreshes metadata during preparation and periodically thereafter, reloads the existing tile source after successful reads and preserves the camera and palette. Image failures expose an explicit retry; switching activity or theme resets the image state. These changes have authored fixtures but no executed validation at the user's request.

### Speed without native readings

Saved supported speed readings retain precedence. When a frame lacks one, serving projections can use its saved incoming GPS/counter distance and predecessor timestamp to calculate an interval speed. Broken, reversed, untimed, zero-duration, long-gap and speed-estimated-distance intervals remain unavailable; the existing supported-speed ceiling still applies. Source observations stay unchanged. Summary maximums use the complete frame sequence before reduction and fill only a missing native/sample maximum, with interval provenance. Activity charts and segment playback use the same recording helper during their existing DAG stages; GET performs no derivation.

### Garmin summary identity

Standard Garmin account exports need no separate mapping input. Garmin FIT File Id manufacturer/device serial/file creation can identify a unique summary device/begin key exactly. Numbered files, missing identities, non-Garmin creators and ambiguous keys do not gain summary metadata. The existing metadata reference retains provider ID, archive/member/original identity, start and converted observed totals. Native values remain authoritative. Garmin moving-time enrichment additionally requires matching native start, distance and elapsed declarations, preventing user-trimmed summaries from shortening a full recording. No nearest-time or filename join, repair-on-read path or additional workflow is introduced.
