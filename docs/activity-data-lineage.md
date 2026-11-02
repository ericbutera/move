# Activity data lineage

This is the current manual/bulk import path on 2026-11-02. It traces inputs through concrete functions to saved rows and readers. Dashed downstream stages are proposals, not implemented functions. Repository capability does not establish live deployment/replay status.

The [ingestion contract](specs/activity-ingestion.md) owns behavior and decision locations. [PostgreSQL/PostGIS storage](database.md) owns tables, identities, indexes, repeated data and size comparisons. [TODO](TODO.md) owns unfinished work; the [test map](testing/activity-summary.md) distinguishes unit fixtures/mocks from optional database checks.

The original remains in object storage. Normalized data is typed PostgreSQL/PostGIS rows; there is no normalized JSON recording object or `parsed_summary` column. **Current sample reduction is 0%.** Every supported decoded observation is retained, including missing GPS/sensors. Full-resolution route parts repeat XY for spatial queries; summary readers return zero sample rows. Quality cleaning, display sampling, maps, matching and heatmaps remain future work.

## Current import path

`N` means decoded observations, `G` means observations with a valid coordinate pair, `L` means laps, `E` means events and `P` means GPS groups containing at least two observations. Some retained GPS observations can be singleton groups, so route vertex count can be less than `G` without any downsampling.

```mermaid
flowchart TD
    FILE["Manual FIT / GPX / TCX<br/>Original file + filename + authenticated owner"] --> HTTP["handlers.Uploads.Activity<br/>Read bounded request; no parsing"]
    HTTP --> UP["uploads.Service.UploadActivity<br/>ManualUploadExtension"]
    UP --> RAW["bucket.WriteRawActivity<br/>SHA-256 original bytes; retain filename"]
    RAW --> OBJ[("Object storage<br/>One retained original key per owner/hash/extension<br/>Bytes unchanged")]
    RAW --> ENQ["uploads.Service.Enqueue<br/>Only Import descriptor enters Temporal"]
    ENQ --> MAN["workflows.ManualUpload"]
    MAN --> DAG["workflows.ActivityImport<br/>Concrete extension switch"]
    DAG --> LOAD["Activities.LoadFIT / LoadGPX / LoadTCX<br/>Activities.load"]
    OBJ --> READ["bucket.ReadRawActivity<br/>Owner/key/size/hash validation"]
    LOAD --> READ
    READ --> DEC["fit.Decode / gpx.Decode / tcx.Decode<br/>Validate content; decode N observations"]
    DEC --> TYPE["activity.Recording.SetType<br/>One normalized sport + context mapping"]
    TYPE --> FIN["recording.Finish<br/>fillRecordedTimes; title; deriveMetrics<br/>N observations remain N"]
    FIN --> PUB["recordings.Repository.Publish<br/>identify: normalized checksum + recording UUID"]
    subgraph TX["One PostgreSQL transaction"]
        HDR[("createHeader → recordings<br/>1 immutable version header + typed summary")]
        SAMPLES[("writeSamples → activity_samples<br/>N rows; nullable PostGIS Point; SI sensors")]
        LAPS[("writeLaps / writeEvents<br/>L lap rows + E event rows")]
        ROUTE[("ST_MakeLine grouped by part_no<br/>route_parts: P full-resolution LineStrings<br/>Singleton GPS points remain only in samples")]
        SAMPLES --> ROUTE
    end
    PUB --> HDR
    PUB --> SAMPLES
    PUB --> LAPS
    ROUTE --> COMMIT["Commit complete recording; return recording ID"]
    HDR --> COMMIT
    LAPS --> COMMIT
    COMMIT --> SAVE["Activities.SaveActivity<br/>recordings.Repository.Summary<br/>activities.Repository.Save"]
    SAVE --> ACT[("activities<br/>1 stable owner/source activity<br/>Select current recording; separate edits/place")]
    SAVE --> LOC["Activities.ResolveLocation<br/>Summary + FirstCoordinate: at most 1 point<br/>location.Geocoder.Reverse → activities.Resolve"]
    LOC --> ACT
    ACT --> API["activities.Repository.List / Get → saved<br/>Typed header + user overrides<br/>0 sample rows in list/basic detail"]
```

The arrows show data dependencies, not concurrent branches. `Publish` writes the header, samples, laps, events and route parts sequentially inside one transaction. `SaveActivity` runs after that transaction commits. `ResolveLocation` runs after saving; its failure leaves the saved activity available. No database query is triggered by a screen read to repair missing outputs.

### Bulk archive path

The [archive policy](specs/activity-ingestion.md#bulk-archives) owns provider matching, limits and failure rules. The dated history inspection remains a separate measurement; the full private exports are not committed test fixtures.

```mermaid
flowchart TD
    ZIP["Garmin / Strava ZIP + owner + provider"] --> TUS["tus-js-client → tusd<br/>POST creates transfer; PATCH streams 8 MiB chunks<br/>HEAD resumes from saved byte offset"]
    TUS --> STAGE[("Persistent upload storage<br/>Partial bytes + tus metadata/offset<br/>File locks; no whole-archive memory buffer")]
    STAGE --> UP["POST transfer complete → Resumable.Complete<br/>Service.UploadArchive → bucket.WriteArchive<br/>Stream + hash + retain immutable ZIP"]
    UP --> ROOT["BulkUpload → provider BulkUpload<br/>ExtractGarmin / ExtractStrava<br/>GetHeartbeatDetails → Extractor.Resume"]
    ROOT --> TEMP["bucket.OpenArchive<br/>Stream/hash to bounded worker scratch ZIP<br/>No whole-archive memory buffer"]
    TEMP --> STR["builder.strava<br/>activities.csv Filename → exact original<br/>Gzip unwrap; retain linked scalar metadata"]
    TEMP --> GAR["builder.garmin → nested → garminEntries<br/>FIT FileId: activity versus health/settings<br/>No guessed Garmin summary join"]
    STR --> MAN[("WriteRawActivity + WriteMetadata<br/>Publish completed activities.jsonl manifest<br/>Per-file references/errors only")]
    GAR --> MAN
    STR --> CHECK["After each retained entry/outcome<br/>Checkpoint: next part/entry or CSV row<br/>≤400 page refs + ≤49 pending descriptors"]
    GAR --> CHECK
    CHECK --> HB["RecordHeartbeat: progress + 10-second keepalive<br/>Retry restores last delivered checkpoint"]
    HB -.-> ROOT
    MAN --> PAGE["Extractor.Batch: at most 50 descriptors<br/>ActivityImport children sequentially<br/>Continue-as-new between pages"]
    PAGE --> LOAD["Existing Load: read original + Decode once<br/>ReadMetadata → recording.Enrich if linked<br/>N source samples remain N"]
    LOAD --> SAVE["Existing Publish → SaveActivity → ResolveLocation<br/>Typed PostgreSQL / PostGIS rows"]
    PAGE --> REPORT["Extractor.Record / Finish<br/>Immutable per-page outcomes + report index<br/>Temporal result: counts + first 20 errors"]
    REPORT --> STATUS["Service.ArchiveStatus / RetryArchive<br/>Owner-scoped status; explicit full reprocess"]
```

Strava example: CSV activity ID `123`, title `My trainer ride`, type `Virtual Ride`, filename `activities/987.fit.gz` → retained `987.fit` bytes plus a linked metadata object → typed parsed title and `virtual_ride`/virtual context. IDs and filename stems are not assumed equal. The later CSV metric block is SI; a display `Distance=2.4` before Filename is not mistaken for the later `Distance=2400` metres. Native distance/time/elevation totals remain authoritative; CSV moving time only fills a missing value.

Garmin example: a nested UploadedFiles ZIP containing one activity FIT and one monitoring FIT yields one activity descriptor and one skipped non-activity file. Summary JSON remains in the retained full ZIP; its different IDs/start times are not used to guess a native-file relation. A Garmin UploadedFiles part alone is also accepted. FIT identity inspection reads at most 64 KiB and does not normalize samples; the shared Load still performs the full CRC/content validation and single decode.

Heartbeat offsets describe archive entries/CSV rows, not sample numbers or arbitrary compressed byte offsets. The [recovery contract](specs/activity-ingestion.md#interruption-and-recovery) explains checkpoint publication, retry overlap and explicit full-source replay. A retry may reread a ZIP/current compressed part while reusing completed extraction output.

Extraction reduces archive entries to actual candidate activities, not samples. Each successful native file still produces all N supported observations, one header and one selected activity. Same owner/source bytes/parser/schema reuse the first completed snapshot, even across renamed/overlapping archives; different bytes can still represent the same real ride and are not automatically combined. No GPS or elevation correction is introduced by this path.

### Each function's transformation

Links refer to the current source files. Private helpers are included where they change the data representation. The [policy decision map](specs/activity-ingestion.md#where-decisions-are-made) owns fallback/validation choices; this table shows their execution order.

| Function | Input → output | Transform, validation and reduction |
| --- | --- | --- |
| [handlers.Uploads.Activity](../internal/api/handlers/uploads.go), [uploads.Service.UploadActivity](../internal/uploads/service.go) | HTTP file body/name + owner → `activity.Import` | Authenticated route, bounded nonempty upload and supported suffix; maximum 50 MiB. Upload time is not activity start. No observations are decoded here. |
| [bucket.WriteRawActivity](../internal/storage/bucket/raw_activity.go) | Original bytes → retained object + source SHA/URI/filename | Key is owner/hash-prefix/hash/extension. Filename is inert metadata, not a path. Source bytes are unchanged. |
| `Service.Enqueue` → [ManualUpload → ActivityImport](../workers/ingestion/workflows/activity.go) | Source descriptor → one concrete Load Activity | Temporal gets owner/reference/hash/filename, not file bytes or sample arrays. Workflow chooses a parser by extension; the parser validates actual content. |
| [Activities.load](../workers/ingestion/activities.go) → [ReadRawActivity](../internal/storage/bucket/read.go) | Descriptor → bounded byte buffer | Checks bucket/owner/key and recomputes the original SHA. Each Load attempt reads/decodes once. A transient failure followed by a Load retry can read/decode again; completed downstream stages reuse saved rows. |
| [fit.Decode](../internal/recording/fit/decode.go) | FIT messages → `activity.Recording` | CRC/diagnostic/file-type/session checks; `builder.summarize`, `sample` and `builder.events` select supported fields. One Record message becomes one sample. Sessions supply typed totals; laps/events are separate. Timer events mark breaks; `builder.events` also locates lap sample windows using recorded lap start/end times. Unknown/unmodeled FIT messages remain recoverable only from the original. |
| [gpx.Decode](../internal/recording/gpx/decode.go) | One GPX track or route → recording | `recording.DecodeXML` validates XML; root/namespace/version and single-track/route checks apply. `builder.append` creates one sample per track/route point. Each source segment starts a break. Route imports do not become timed efforts. GPX document creation time is ignored. |
| [tcx.Decode](../internal/recording/tcx/decode.go) | One TCX Activity → recording | XML namespace validation. Activity ID/lap starts supply recorded time. `builder.append` preserves every Trackpoint, including sensor-only points, and lap sample windows; Track boundaries mark breaks. `builder.summarize` sums supplied lap distance/timer totals. `Biking` alone stays generic ride. |
| [Recording.SetType](../internal/activity/sport.go) | Raw sport/subsport/provider fields → saved normalized sport, context, assistance | Shared constants/mapping in one place. Unknown stays unknown. Indoor/virtual/outdoor are independent nullable flags. GPS does not establish outdoor travel. Explicitly linked Strava fields pass through the same mapping after decoding. |
| [recording.Finish](../internal/recording/summary.go) | Parsed recording → fallback title/times/metrics | Calls `fillRecordedTimes`, `title`, `deriveMetrics`. Enforces at most 1,000,000 samples and rejects an end before the start. Missing timing stays null when unavailable. Fills missing metrics; retains existing totals. Keeps all N rows. Known timing and quality defects are listed below. |
| [Repository.Publish → identify](../internal/storage/recordings/identity.go) | Header + ordered samples/laps/events → normalized SHA and recording UUID | Streams deterministic JSON into a hash, with canonical metric provenance. That transient serialization is not stored. Source SHA verifies original bytes; normalized SHA verifies the selected representation, including header, versions and rows. |
| [createHeader](../internal/storage/recordings/header.go) | Recording summary/source/version → one `recordings` row | Title, timing, sport/context and each metric/provenance have individual typed columns. It is not one row per second. |
| [writeSamples → insertRows](../internal/storage/recordings/samples.go) | N samples → N SQL rows | Batches up to 1,000 inserts. Creates `POINT(longitude latitude)` in SRID 4326; splits `part_no` at explicit breaks or missing GPS. Nullable GPS does not remove a sensor observation. No resampling, timestamp deduplication or smoothing. |
| [writeLaps](../internal/storage/recordings/laps.go), [writeEvents](../internal/storage/recordings/events.go) | L/E objects → L/E ordered rows | Lap totals/boundaries and event time/kind/type; no copied sample arrays. TCX assigns windows during append; FIT counts ordered samples within each recorded lap time range. A FIT lap with unavailable bounds has no identified window, rather than a fabricated one. |
| [publish: route SQL](../internal/storage/recordings/repository.go) | Valid points grouped by recording/part → P route rows | `ST_MakeLine(position ORDER BY sample_no)`, only groups of at least two points. Copies XY into full-resolution LineStrings. Does not filter jumps, split long gaps, simplify geometry or copy sensors into the line. |
| `Activities.SaveActivity` → `Repository.Summary` → [activities.Repository.Save](../internal/storage/activities/repository.go) | Completed recording ID/header → stable activity/current selection | Owner/source/header validation; stable owner/source ID and retry upsert; newer parser/schema selection guard. Does not load or copy N samples. Does copy some header metadata, detailed below. User edits survive selection changes. |
| `ResolveLocation` → `FirstCoordinate` → [Geocoder.Reverse](../internal/location/geocoder.go) → `Repository.Resolve` | Selected recording + zero/one coordinate → optional place label | Skips known indoor/virtual, an existing place and missing GPS. Offline nearest-city lookup using Bike's GeoNames snapshot. Updates only the exact selected recording version. The first coordinate currently has no GPS-quality screen. |
| [Repository.List](../internal/storage/activities/list.go), `Get` → `saved` | Owner + page/ID → compact summary | Fetches activity selection plus typed recording header; applies user edits and resolved-place fallback. Sport is read from `activities.sport`, with no classification on read. No samples/laps/events/route geometry in these responses. |

### Field transformations, with small data examples

The following values are illustrative; real file sizes/counts are in the next section.

| Raw source | Normalized value | PostgreSQL/PostGIS destination |
| --- | --- | --- |
| FIT `Distance = 12345` in hundredths of a metre | `123.45 m` | Sample `distance_m`, or summary/lap distance from its own corresponding source field. These are different granularities. |
| FIT `TotalElapsedTime = 3600123` in milliseconds | `3600.123 s` | `recordings.elapsed_seconds`, `elapsed_source = recorded-session`. Timer and moving time have separate columns. |
| FIT enhanced altitude `3127` | `3127 / 5 - 500 = 125.4 m` | `activity_samples.elevation_m`. Enhanced altitude wins when present; standard altitude is the fallback. |
| FIT enhanced speed `6421` | `6.421 m/s` | `activity_samples.speed_mps`; standard speed is the fallback. |
| FIT semicircle position | Degrees via `value * 180 / 2^31` | Nullable `position geometry(Point,4326)` with X = longitude and Y = latitude. Source latitude/longitude are not also stored as separate SQL doubles. |
| GPX/TCX timestamp `2026-08-01T08:00:00-04:00` | UTC `12:00:00Z`, supplied offset `-14400` retained | Timestamp columns plus separate offset/timezone metadata. Nanoseconds below PostgreSQL microsecond precision use a 0–999 remainder column. |
| TCX `AltitudeMeters`, `DistanceMeters`, `Watts`, `Speed` | Metres, watts, m/s; absent fields remain null | Typed sample columns. A missing power reading is not zero power. |
| FIT cycling/mountain; GPX mountain biking; provider MountainBikeRide | Normalized `mountain_bike` | Saved classification; raw declarations remain separate for reprocessing. Indoor and virtual context are separate from discipline. |
| Out-of-bounds/nonfinite coordinate with valid HR | Position null, HR retained, sample order retained | Same sample row with `position = NULL`; geometry breaks around it. |
| No embedded title, retained `Saturday ride.tcx` | `Saturday ride` | Parsed `recordings.title`; a separate user title overrides it when reading. |

`deriveMetrics` currently prefers supplied totals. Otherwise, distance sums nondecreasing recorded-distance increments, falling back to adjacent-coordinate distance; ascent/descent sum positive/negative altitude deltas. Explicit breaks are skipped. The current rules do not reject plausible-range GPS jumps or elevation initialization errors. The original retains fields the typed model does not represent; "full samples" means every observation of the supported normalized fields, not every FIT message/extension field.

## Actual counts and sizes: no hidden downsampling

These counts were obtained on 2026-11-02 by running the current production decoders over the eight committed rides and counting groups using `writeSamples`/route SQL's rules. Original byte sizes agree with the [fixture facts](../data/recordings.json). These are decoder/cardinality measurements, not a database disk-size benchmark.

| Original file | Original bytes | Decoded → SQL sample rows | Valid GPS observations | Route rows / total vertices | Lap / event rows |
| --- | --: | --- | --: | --- | --- |
| `2020 - VST - Saplings trophy.fit` | 117,945 | 3,159 → 3,159 | 3,159 | 1 / 3,158 | 1 / 30 |
| `City Climbing 5k.fit` | 737,647 | 19,474 → 19,474 | 19,474 | 1 / 19,473 | 1 / 14 |
| `Full_stop.fit` | 497,581 | 13,114 → 13,114 | 13,114 | 1 / 13,113 | 1 / 35 |
| `Lumberjack_100.fit` | 1,348,091 | 35,797 → 35,797 | 35,797 | 3 / 35,794 | 1 / 8 |
| `Marquette_South_II.gpx` | 4,303,560 | 14,737 → 14,737 | 14,737 | 1 / 14,737 | 0 / 0 |
| `Palmer.fit` | 656,046 | 17,210 → 17,210 | 17,210 | 1 / 17,209 | 1 / 13 |
| `activity_23658767714.tcx` | 4,366,077 | 6,763 → 6,763 | 6,763 | 1 / 6,763 | 1 / 0 |
| `chickenleg_5.fit` | 753,423 | 19,894 → 19,894 | 19,894 | 2 / 19,893 | 1 / 48 |

Each imported file also gets one recording header for this version and one stable activity, not another activity per point. Timer-event breaks can leave singleton groups that cannot form a LineString. Those observations still exist in `activity_samples`.

For Lumberjack, the current path is **1,348,091 original bytes → 35,797 normalized sample rows → 3 route rows holding 35,794 XY pairs**, plus one summary, lap/events and current activity selection. This is an expansion into queryable representations, not a storage compression claim. The current list/basic detail returns one summary and **zero sample rows**; it does not reduce and overwrite the recording.

A first Lumberjack sample serializes to 247 JSON bytes and its summary to 582 JSON bytes in this inspection. These illustrate fields returned/hashed, not stored JSON blobs or SQL row sizes. The [earlier synthetic comparison](database.md#earlier-measured-synthetic-example) includes original/JSON sizes; its 105-byte illustrative tuple is not the final PostGIS row size. Actual heap/TOAST/index/WAL costs, compression, image sizes and future projection sizes have not been measured. Do not infer database disk savings by multiplying JSON size or that tuple estimate by N.

## Storage boundaries

A `recordings` row is one recording-version header, not one GPS observation. `activity_samples` is the full ordered observation sequence; time, position and available elevation/speed/other sensors share a row. Lap/session totals, source events and route geometry have different granularities. The [table reference](database.md#tables-and-granularity) and [metric-row rationale](database.md#why-sample-metrics-share-a-row) explain those boundaries.

The implementation has intentional coordinate/index copies and unresolved metadata/publication duplication. The [duplication and retention audit](database.md#duplication-and-retention) is the single inventory: it includes intentional XY copies, repeated source/selection fields and superseded snapshots. Schema 3 publication uses owner/source/parser/schema identity rather than the filename-dependent checksum. Do not describe the current store as free of unnecessary copies. SaveActivity selects a completed recording; it does not duplicate its sample rows.

## Known gaps at transformation boundaries

The dated [history inspection](reviews/activity-history-import.md) owns the counts, exact filenames/sample indexes and inspection limits. It examined 1,288 distinct successfully decoded payloads with 6,049,349 observations; differently encoded copies can represent the same real-world activity. Those figures are historical inspection results, not a new run. The following gaps remain reflected in the merged code and [next-work list](TODO.md).

| Boundary | Finding and consequence | Owning change/decision |
| --- | --- | --- |
| FIT validation and time summary | Missing optional session counters are now allowed when one actual session exists. Some supplied end timestamps still equal the start despite long recorded/sample duration. | Fix `fit.Decode` validation and adapter/shared timing fallback with focused unit fixtures. Never use upload time as a repair. |
| Coordinates → distance/route | Plausible-range GPS jumps pass bounds checks; long sample gaps become straight edges. In one hike the 318.69 m/2 s coordinate jump also adds 317.10 m to source cumulative distance. | Agree on a shared continuity policy. Cleaning a map edge alone does not repair the recorded distance. Keep source values and explicit provenance. |
| Altitude → derived ascent | Startup jumps/noise enter raw positive-delta sums. One GPX yields 607.2 m ascent while a corresponding FIT records 352 m; not all of the difference comes from its initial 146.2 m jump. | Agree on initialization/outlier/noise handling and recorded-versus-derived presentation. Preserve supported source observations. |
| Original file → classification/summary | Native files can lack provider names, moving time, place and virtual classification. Twelve Strava Virtual Ride TCX entries become generic rides without their CSV metadata. | Attach validated archive/provider relations and source-specific units before saving normalized fields. Coordinates never prove outdoor context. |
| Source identity → publication/selection | Schema 3 reuses a same-version publication for identical bytes under another filename. Different hashes can still be the same activity; provider summaries can conflict with originals. | Consolidate source/selection metadata and define overlap/precedence/retention; preserve user edits. No automatic best-source replacement. |
| Empty or unsupported shapes → future stages | GPS-free/session-only data and duplicate timestamps are valid; multisession, legacy FIT, Strava app-upload JSON and metadata-only rows need explicit policies. | Keep sample order and unavailable timing. Empty route output must not become an endless retry or a fabricated timed effort. |

## Proposed downstream path and sample reduction

Everything in this diagram after the selected recording is a **future stage**, except the existing basic summary reads. Names describe the intended domain stages, not functions present in the merged manual-import slice. Inputs are activity/recording IDs and versions; sample arrays remain outside Temporal history.

```mermaid
flowchart TD
    BASE[("Selected recording<br/>Full ordered N samples + lap/event rows<br/>Full-resolution route_parts + typed summary")]
    BASE --> BASIC["Implemented list/basic detail<br/>1 summary; 0 samples"]
    BASE -.-> V["BuildActivityViews — proposed<br/>Shared continuity/elevation rules<br/>Keep sample-number correspondence"]
    V --> MAP["Route map<br/>Viewport/zoom-bounded geometry<br/>M vertices; M measured after simplification"]
    V --> IMG["Map renderer image<br/>Reuse route projection + style/bounds<br/>Store/cache raster + version key"]
    V --> CHART["Charts<br/>Bounded sensor buckets or display samples<br/>Missing values and breaks retained"]
    BASE -.-> MATCH["MatchSegments — proposed<br/>GiST route/segment candidate query<br/>Then full ordered sample windows"]
    MATCH --> EFF[("Efforts<br/>Recording + segment + traversal index<br/>Exact start/end sample/time/distance<br/>No copied full activity array")]
    EFF --> EV["BuildEffortViews<br/>Selected-window chart/split projection"]
    EFF --> RANK["RebuildSegmentAnalytics<br/>Ranks and period summaries"]
    BASE -.-> HEAT["PrepareHeatmap — proposed<br/>Eligible outdoor geometry; breaks preserved<br/>Zoom-band spatial chunks → tiles"]
    BASE -.-> TRAIN["AnalyzeTraining — proposed<br/>Full timed sensor values; profile settings"]
    EFF --> TRAIN
    TRAIN --> FITNESS["RebuildFitness<br/>Affected daily history"]
```

Filtering and simplification are different: first decide which edges are valid/continuous, then simplify geometry for a display's tolerance. Neither step deletes source rows. A route-only file may produce a map but no timed effort. Known virtual/indoor coordinates are ineligible for real-world heatmaps; unknown context remains explicit and needs an eligibility policy.

### Reduction budget, using the 35,797-sample ride

Only the first three rows below exist. Other numbers are illustrative output budgets for design review, not implemented limits, measured quality results or promises about byte sizes.

| Consumer/representation | Input → output | Reduction/storage rule |
| --- | --- | --- |
| Full normalized samples — implemented | 35,797 observations → 35,797 rows | 0% sample reduction. Preserve supported precision/order/nulls. |
| Spatial routes — implemented | 35,797 valid points → 35,794 vertices in 3 LineStrings | Singleton groups omitted from lines only. Additional XY storage, not a simplified copy. |
| Basic list/detail — implemented | Typed header → 1 summary, 0 samples | Query reduction; does not modify stored samples. Page size defaults to 25 activities, maximum 100. |
| Optional list route preview — proposed | 35,797 source observations → at most 24 display vertices | Illustrative 99.93% fewer vertices. Preserve breaks/endpoints or omit an unusable preview; never use it for matching or analysis. Save only if the list actually needs it. |
| Interactive route map — proposed | Eligible route parts → M vertices per viewport/zoom | M depends on spatial tolerance, route shape and bounds. Start with bounded queries over existing route parts; materialize reduced geometry only when a consumer/performance measurement justifies it. No known M or byte reduction yet. |
| Static map image — proposed | Same route projection + style/bounds → 1 raster | Render once per version/style key. Image is a distinct output; do not save another full route just for the renderer. Raster byte size must be measured. |
| Sensor chart — proposed | Full timed observations → e.g. at most 600 time buckets per metric | 98.32% fewer output rows than 35,797 observations, but buckets are aggregates, not retained observations. Store count/min/max/mean or chosen display extrema only as required; preserve gaps/nulls and source-window references. Do not use averages as training input or claim 600 buckets means 600 extrema. |
| Segment matching — proposed | Spatial candidates → W full-resolution ordered observations per candidate window | W is a subset, not display sampling. Save effort identity/boundaries/totals; do not duplicate the parent ride's sensor history. Repeated traversals remain distinct. |
| Effort viewer — proposed | Selected effort windows → bounded display/split outputs | Reference original recording and sample range; persist a projection only for a concrete read need. Keep attempt order separate from rank. |
| Heatmap — proposed | Eligible continuous geometry → zoom-band chunks → requested tiles | Spatial reduction, not an arbitrary one-in-N point rule. One activity contributes once at a location; repeated laps do not become extra activities. Each persisted band is an intentional derived representation with its own version/retention. |
| Training/fitness — proposed | Full timed sensors + effort context → activity/session/daily facts | Small metrics, not copied telemetry. Null sensors remain unavailable. Rebuild affected dates after changes. |

A sample row, a lap/session total, a chart bucket and a daily metric are different granularities. They can coexist when each has an identified producer, source/version, consumer and invalidation rule. Avoid saving interchangeable full recordings in SQL, JSON, objects and every downstream table.

## Downstream data requirements

These requirements preserve the useful product decisions from the earlier design review. None implies the corresponding output is already saved. Follow the ordered [unfinished work](TODO.md) instead of maintaining another delivery queue here.

| Consumer | Required input/transform | Saved/read boundary |
| --- | --- | --- |
| Interactive map and renderer image | Continuous ordered route parts, bounds/zoom/style; simplify only after handling invalid connections. A virtual activity may have a display route while remaining excluded from a geographic heatmap. | Bounded geometry for the route view; a version/style-keyed raster for the renderer. Reuse geometry rather than persisting another full route for each screen. Fewer than two valid points can mean no line while the summary remains usable. |
| Detail charts and laps | Full supported sensor/time observations, explicit gaps, source lap boundaries/totals. Missing sensors mean unavailable values. | Bounded display series/buckets and lap facts. Sampling a chart does not replace analytical observations or synthesize GPX laps. |
| Personal segment matching | Owner-scoped segment definitions and spatial candidates, then full ordered windows with direction, start/end and timing checks. Coordinates alone cannot establish duration or rank. | Stable effort identity, segment/recording versions, traversal index and exact sample/time/distance windows. Continue after each accepted traversal; keep attempt order distinct from fastest-first rank. No parent activity array copied per effort. |
| Effort comparison and race playback | Selected effort windows with relative time/distance, compatible split layouts and explicit reference selection. | Bounded selected-effort samples and split facts. Client interpolation handles playback; a theoretical best remains labeled theoretical. Plain geometry cannot reproduce pacing, and leaderboard responses should not contain every effort's geometry. |
| Heatmaps | Eligible context, activity/date/owner filters, continuous geometry and zoom-band preparation. Unknown context needs a policy. | Prepared spatial chunks and revision-keyed tiles. One activity contributes once at a location; laps are not separate rides. Deletion/reclassification removes or rebuilds contributions. |
| XC/DH training, fitness and progress | Full timed HR/workload/elevation as available, rider profile/zone settings, goals and segment-derived context where required. DH mode is an explicit decision, not an inference from downhill geometry. | Activity/session measures, affected daily history and bounded progress/rank summaries. Missing sensors remain unavailable. Preserve dated attempts, stable ties and profile/input versions; rebuild affected outputs after edits/deletes. |

Repository [sample/spatial query limits](database.md#queries-and-indexes) are the starting boundary, not implemented map/chart endpoints. Spatial intersection identifies candidates; it does not establish a directional traversal. Future stages receive IDs and versions, read only required fields/windows, and publish outputs under domain-specific retry/version guards. The [invalidation contract](specs/activity-ingestion.md#retry-reprocessing-and-invalidation) owns deletion/reclassification requirements.

## Decision history

The original [2026-11-01 review](https://github.com/ericbutera/move/blob/e55e8e303c9e21e287b8390c4612b807176fe65b/docs/activity-data-lineage.md) preserves the PR 44 scaffold review and pinned Bike product comparison. It is historical context. The current contract, code and database reference above supersede its older normalized-object/storage proposals. Bike remains a presentation/field reference; Move owns its storage and API contract.
