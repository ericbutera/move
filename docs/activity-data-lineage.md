# Activity data lineage

Updated 2026-11-02 for the three-PR activity delivery series. The history/decoder measurements were inspected at `038101c6ed0d5cb883675da21f412a6a17d0658a`. This document describes the implemented PostgreSQL/PostGIS path, the gaps found in the owner's Strava/Garmin history, and the proposed downstream transformations. It does not claim those fixes or future stages are implemented or deployed. The [ingestion specification](specs/activity-ingestion.md), [database reference](https://github.com/ericbutera/move/blob/feat/activity-delivery/docs/database.md) and [regression map](testing/activity-summary.md) describe the same first delivery.

The original file remains in object storage. A completed normalized recording is a header plus ordered relational rows in PostgreSQL; PostGIS supplies their spatial types and queries. There is no normalized JSON recording object, `parsed_summary` column or saved sample array.

**Current sample reduction is 0%.** Every decoded supported observation becomes an `activity_samples` row, including observations with missing GPS or sensors. The summary lets list/detail reads return zero sample rows. `route_parts` is a second representation of the GPS coordinates, currently at full resolution; it is not a downsampled route. Display sampling, elevation/GPS cleaning, map images, segment matching and heatmaps remain future work.

## Delivery series

This branch contains step 1 of three stacked PRs. The full data flow below describes the completed stack; later-step functions and serving behavior are not present in an earlier step. Source links for later steps point at the delivery branch.

| Step | Branch | Added here |
| --- | --- | --- |
| 1 | `feat/activity-summary-delivery` | Recording types, central sport mapping, FIT/GPX/TCX decoders and fixtures. |
| 2 | `feat/activity-recording-storage` | Typed PostgreSQL/PostGIS publication, activity selection and repository reads. |
| 3 | `feat/activity-delivery` | Temporal wiring, offline place lookup, authorized API/UI and mocked workflow/API coverage. |

Only the complete third step makes manual uploads available as saved activities. No step deploys or merges the others.

## Implemented path across the complete stack: inputs → functions → saved rows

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

Strava gzip originals and Garmin ZIPs are **audit inputs, not working bulk-upload entrypoints**. The [history inspection](reviews/activity-history-import.md) unwrapped them before invoking the same decoders. The future archive path must stream extraction, identify actual activities, attach provider metadata and then enter `ActivityImport`. Strava JSON loading and provider acquisition are also unimplemented.

### Each function's transformation

Links refer to the current source files. Private helpers are included where they change the data representation.

| Function | Input → output | Transform, validation and reduction |
| --- | --- | --- |
| [handlers.Uploads.Activity](https://github.com/ericbutera/move/blob/feat/activity-delivery/internal/api/handlers/uploads.go), [uploads.Service.UploadActivity](https://github.com/ericbutera/move/blob/feat/activity-delivery/internal/uploads/service.go) | HTTP file body/name + owner → `activity.Import` | Authenticated route, bounded nonempty upload and supported suffix; maximum 50 MiB. Upload time is not activity start. No observations are decoded here. |
| [bucket.WriteRawActivity](https://github.com/ericbutera/move/blob/feat/activity-delivery/internal/storage/bucket/raw_activity.go) | Original bytes → retained object + source SHA/URI/filename | Key is owner/hash-prefix/hash/extension. Filename is inert metadata, not a path. Source bytes are unchanged. |
| `Service.Enqueue` → [ManualUpload → ActivityImport](https://github.com/ericbutera/move/blob/feat/activity-delivery/workers/ingestion/workflows/activity.go) | Source descriptor → one concrete Load Activity | Temporal gets owner/reference/hash/filename, not file bytes or sample arrays. Workflow chooses a parser by extension; the parser validates actual content. |
| [Activities.load](https://github.com/ericbutera/move/blob/feat/activity-delivery/workers/ingestion/activities.go) → [ReadRawActivity](https://github.com/ericbutera/move/blob/feat/activity-delivery/internal/storage/bucket/read.go) | Descriptor → bounded byte buffer | Checks bucket/owner/key and recomputes the original SHA. Each Load attempt reads/decodes once. A transient failure followed by a Load retry can read/decode again; completed downstream stages reuse saved rows. |
| [fit.Decode](../internal/recording/fit/decode.go) | FIT messages → `activity.Recording` | CRC/diagnostic/file-type/session checks; `builder.summarize`, `sample` and `builder.events` select supported fields. One Record message becomes one sample. Sessions supply typed totals; laps/events are separate. Timer events mark breaks; `builder.events` also locates lap sample windows using recorded lap start/end times. Unknown/unmodeled FIT messages remain recoverable only from the original. |
| [gpx.Decode](../internal/recording/gpx/decode.go) | One GPX track or route → recording | `recording.DecodeXML` validates XML; root/namespace/version and single-track/route checks apply. `builder.append` creates one sample per track/route point. Each source segment starts a break. Route imports do not become timed efforts. GPX document creation time is ignored. |
| [tcx.Decode](../internal/recording/tcx/decode.go) | One TCX Activity → recording | XML namespace validation. Activity ID/lap starts supply recorded time. `builder.append` preserves every Trackpoint, including sensor-only points, and lap sample windows; Track boundaries mark breaks. `builder.summarize` sums supplied lap distance/timer totals. `Biking` alone stays generic ride. |
| [Recording.SetType](../internal/activity/sport.go) | Raw sport/subsport/provider fields → saved normalized sport, context, assistance | Shared constants/mapping in one place. Unknown stays unknown. Indoor/virtual/outdoor are independent nullable flags. GPS does not establish outdoor travel. Archive metadata is not attached yet. |
| [recording.Finish](../internal/recording/summary.go) | Parsed recording → fallback title/times/metrics | Calls `fillRecordedTimes`, `title`, `deriveMetrics`. Enforces at most 1,000,000 samples and rejects an end before the start. Missing timing stays null when unavailable. Fills missing metrics; retains existing totals. Keeps all N rows. Known timing and quality defects are listed below. |
| [Repository.Publish → identify](https://github.com/ericbutera/move/blob/feat/activity-delivery/internal/storage/recordings/identity.go) | Header + ordered samples/laps/events → normalized SHA and recording UUID | Streams deterministic JSON into a hash, with canonical metric provenance. That transient serialization is not stored. Source SHA verifies original bytes; normalized SHA verifies the selected representation, including header, versions and rows. |
| [createHeader](https://github.com/ericbutera/move/blob/feat/activity-delivery/internal/storage/recordings/header.go) | Recording summary/source/version → one `recordings` row | Title, timing, sport/context and each metric/provenance have individual typed columns. It is not one row per second. |
| [writeSamples → insertRows](https://github.com/ericbutera/move/blob/feat/activity-delivery/internal/storage/recordings/samples.go) | N samples → N SQL rows | Batches up to 1,000 inserts. Creates `POINT(longitude latitude)` in SRID 4326; splits `part_no` at explicit breaks or missing GPS. Nullable GPS does not remove a sensor observation. No resampling, timestamp deduplication or smoothing. |
| [writeLaps](https://github.com/ericbutera/move/blob/feat/activity-delivery/internal/storage/recordings/laps.go), [writeEvents](https://github.com/ericbutera/move/blob/feat/activity-delivery/internal/storage/recordings/events.go) | L/E objects → L/E ordered rows | Lap totals/boundaries and event time/kind/type; no copied sample arrays. TCX assigns windows during append; FIT counts ordered samples within each recorded lap time range. A FIT lap with unavailable bounds has no identified window, rather than a fabricated one. |
| [publish: route SQL](https://github.com/ericbutera/move/blob/feat/activity-delivery/internal/storage/recordings/repository.go) | Valid points grouped by recording/part → P route rows | `ST_MakeLine(position ORDER BY sample_no)`, only groups of at least two points. Copies XY into full-resolution LineStrings. Does not filter jumps, split long gaps, simplify geometry or copy sensors into the line. |
| `Activities.SaveActivity` → `Repository.Summary` → [activities.Repository.Save](https://github.com/ericbutera/move/blob/feat/activity-delivery/internal/storage/activities/repository.go) | Completed recording ID/header → stable activity/current selection | Owner/source/header validation; stable owner/source ID and retry upsert; newer parser/schema selection guard. Does not load or copy N samples. Does copy some header metadata, detailed below. User edits survive selection changes. |
| `ResolveLocation` → `FirstCoordinate` → [Geocoder.Reverse](https://github.com/ericbutera/move/blob/feat/activity-delivery/internal/location/geocoder.go) → `Repository.Resolve` | Selected recording + zero/one coordinate → optional place label | Skips known indoor/virtual, an existing place and missing GPS. Offline nearest-city lookup using Bike's GeoNames snapshot. Updates only the exact selected recording version. The first coordinate currently has no GPS-quality screen. |
| [Repository.List](https://github.com/ericbutera/move/blob/feat/activity-delivery/internal/storage/activities/list.go), `Get` → `saved` | Owner + page/ID → compact summary | Fetches activity selection plus typed recording header; applies user edits and resolved-place fallback. Sport is read from `activities.sport`, with no classification on read. No samples/laps/events/route geometry in these responses. |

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

A first Lumberjack sample serializes to 247 JSON bytes and its summary to 582 JSON bytes in this inspection. These illustrate fields returned/hashed, not stored JSON blobs or SQL row sizes. The [earlier synthetic comparison](https://github.com/ericbutera/move/blob/feat/activity-delivery/docs/specs/activity-storage.md#earlier-measured-synthetic-example) includes original/JSON sizes; its 105-byte illustrative tuple is not the final PostGIS row size. Actual heap/TOAST/index/WAL costs, compression, image sizes and future projection sizes have not been measured. Do not infer database disk savings by multiplying JSON size or that tuple estimate by N.

## Where the data lives, and which values repeat

All tables below are in the same PostgreSQL database. PostGIS is its extension; there is no second database called "recordings". The [baseline SQL](https://github.com/ericbutera/move/blob/feat/activity-delivery/internal/migration/migrations/202610310001_initial.sql) contains no JSON, JSONB or array columns.

| Store/table | Row granularity | Canonical contents and access |
| --- | --- | --- |
| Object storage | One original key per owner/hash/extension | Exact source bytes and original filename metadata. Recovery/download/reprocessing, not a screen query. |
| `recordings` | One immutable normalized output version | Typed parsed title, start/end/offset/timezone, source place, normalized sport/context, metrics/provenance, raw type fields, hashes and versions. A second version can intentionally retain a full independent snapshot; it is not a second current activity. |
| `activity_samples` | One supported observation per recording/sample number | Sole full typed sensor/time sequence. Nullable PostGIS point plus elevation, cumulative distance, HR, cadence, power, speed, temperature and break/part fields. Primary key `(recording_id, sample_no)` supports ordered windows. Repeated timestamps and positions are valid observations. |
| `recording_laps` | One source lap | Boundaries, sample-window references where populated, recorded totals/provenance. A lap total is not a copy of the entire activity's samples. |
| `recording_events` | One source event | Time, event kind/type and source order. No sample payload. |
| `route_parts` | One continuous GPS group with at least two points | Full-resolution XY LineString plus source first/last sample/count. GiST index supports spatial candidates; no sensor/time arrays inside geometry. No separate persisted bounding-box column: the geometry index handles its spatial bounds. |
| `activities` | One stable owner/source identity | Current recording selection; saved normalized public sport; start-time pagination copy; separate user edits and resolved place. Stable identity is owner + source hash, not filename. Source/output metadata is also repeated here, as discussed next. |

### Duplication audit and required cleanup

**The complete storage implementation does contain repeated data. It would be inaccurate to claim otherwise.** The following distinguishes useful representations and references from unnecessary copies or unresolved retention behavior.

| Repeated value | Current reason | Direction |
| --- | --- | --- |
| Original bytes versus normalized supported fields | Exact recovery input versus queryable typed observations | Keep both. Never replace the original with cleaned/sampled output. |
| Point XY versus `route_parts.route` vertices | Per-observation time/sensors versus a spatially indexed route projection | Explicit derived duplication. Keep only for its spatial query purpose; it is full resolution today. Do not add another full route array/object. If its storage cost is not justified, evaluate indexed part bounds plus ordered sample reads rather than silently claiming the line was sampled. |
| Parsed `recordings.sport` versus selected `activities.sport` | Immutable parser result versus saved public classification requested on the activity | Read the activity value directly. Keep raw provider/native type fields separately. These two normalized values currently coincide; any future reclassification must give them explicit snapshot/current semantics and update derived eligibility. |
| `recordings.started_at` versus `activities.started_at` | Versioned precise source summary versus owner/start/ID pagination index | An explicit read projection, written with recording selection. Do not create a second full activity summary. |
| `activities.recording_sha256`, parser/schema versions versus selected recording header | Current implementation's selection/enrichment guards | Redundant metadata reachable through `recording_id`. Consolidate guards against the selected header when removing these copies; preserve the late-run protections. Current SQL does not independently constrain every copied field to equal its referenced header. |
| Source URI and filename in activity, recording header and object metadata; owner/source SHA in several keys | Current independent publication/read validation and ownership constraints | Keep required ownership/foreign-key identity fields. Choose one authoritative source descriptor and reference it; repeated mutable filename/URI copies should be consolidated, not treated as separate editable truth. Object download metadata has a separate delivery purpose. |
| Whole sample sets in historical recording versions | Reprocessing snapshots retained by the current schema | Retain deliberately under a documented version-retention policy; queries select current versions. No automatic retirement/garbage collection currently exists. |

Retries with the **same owner, source descriptor, parser/schema versions and normalized contents** use the same content-derived recording UUID and cannot insert another set of child rows. Sample primary keys and the complete publication transaction enforce that. Stable activity upserts prevent duplicate current rows for the same owner/source hash.

There is an additional gap: `identify` hashes the source descriptor, including its filename, and the filename may also supply the title. Re-uploading identical bytes under another filename can therefore produce a different recording UUID and another full set of samples, while the same-version selection guard keeps the existing activity. Normalize source identity/metadata before hashing and avoid publishing an unselectable same-version output for a filename-only change. This needs a regression; it is not fixed by writing this document.

Across different source hashes, source-byte deduplication does not identify the same real-world activity. The history has both byte-identical overlap and differently encoded copies. Preserve source relationships and explicit selection; do not add automatic best-source replacement. Before calling storage free of unnecessary duplicates, resolve the source/selection metadata copies, filename-dependent publication and historical-version retention. No schema changes are made by this documentation update.

## History findings that affect these transformations

The [full report](reviews/activity-history-import.md) gives exact source filenames, sample indexes and inspection limits. It read 1,127 Strava originals and 35,561 Garmin ZIP entries; 34,477 Garmin entries are non-activity FIT files. Successful output covers 1,288 distinct payloads and 6,049,349 observations. Counts refer to distinct bytes, so differently encoded copies can be counted twice.

| Finding | Current transform affected | Required handling |
| --- | --- | --- |
| 25 valid one-session Strava FIT files rejected because `NumSessions = 65535` means absent | `fit.Decode` validation | Allow an absent optional count while still checking actual Session messages and conflicting supplied counts. |
| 178 outputs have equal start/end despite elapsed time over 60 seconds; 498 have broader span/elapsed disagreement | FIT `builder.summarize` → `fillRecordedTimes` | Validate supplied timestamps, define narrow fallbacks with provenance and retain elapsed/timer/moving distinctions. Broader conflicts are review cases, not blanket permission to replace all end times. |
| 11 payloads have coordinate steps over 45 m/s; a hike jumps 318.69 m in 2 s, another 383.71 m in 2 s | Coordinate validation → `deriveMetrics` → route SQL | Bounds validation alone cannot identify discontinuities. Preserve samples; agree on a versioned continuity rule before maps/matching/heatmaps. The threshold is a diagnostic screen, not an adopted filter. |
| The 318.69 m GPS jump also adds 317.10 m to source cumulative distance | Recorded totals and distance fallback | Removing the map edge does not repair the saved distance. Retain recorded and derived quantities/provenance; decide how questionable recorded totals are displayed/corrected. |
| 122 payloads have unbroken gaps over 60 s; GPX examples bridge 155.73 m over 176 s and 657.57 m over 685 s | `part_no`, route SQL and fallback distance | Explicit time-gap handling; a speed-only filter misses these missing sections. Do not invent an observed path through the gap. |
| 18 payloads have altitude jumps over 100 m within 2 s, mostly at initialization | Sample elevation → positive-delta ascent | Preserve source height; add an agreed initialization/outlier/noise rule for derived metrics. GPX `20762367320.gpx.gz` yields 607.2 m ascent, including a 146.2 m/1 s jump; corresponding Garmin FIT records 352 m ascent. Not all of that difference is attributable to the single jump. |
| 12 Strava Virtual Ride TCX files become generic ride without the CSV | `SetType` receives incomplete inputs | Attach explicit archive metadata, then save normalized type/context once. Do not infer outdoor from GPS or MTB from shape/speed. |
| Garmin metadata supplies moving time/name/place absent from native parsing | Source descriptor/summary construction | Validate the original-to-provider-ID relation and retain metadata. Diagnostic exact-start matches found 1,032 missing moving durations and 889 source places; the join is not an authoritative identity mapping. |
| Provider summaries can disagree with originals, including distance 2,155.34 m versus 4,802.34 m | Summary precedence/reprocessing | Preserve both with sources; do not silently undo provider/user corrections or assume every difference is a confirmed edit. Garmin archive distances/elevation gains use centimetres and durations milliseconds in the inspected files. Strava CSV duplicate headers need explicit column selection. |
| 871 original hashes occur in both exports; different hashes can also be the same activity | Stable activity/source identity | Handle explicit overlap; hashes alone do not establish real-world identity or justify replacement. |
| One true 12-session MTB FIT repeated across exports, two legacy diagnostic-producing FITs, two Strava JSON originals and five CSV rows without files | Intake and format support | Separate policies for multisession, compatible legacy decoding, JSON shape and metadata-only activities. Do not suppress all diagnostics or silently drop history. |
| 105 GPS-free payloads, two session-only outputs, four payloads with repeated adjacent timestamps | Samples, route parts and future matching | Empty geometry is valid; sample number remains identity. No unique timestamp constraint, division by zero or endless missing-route retry. |

The lineage inspection also exposes the filename-dependent recording-hash gap described above. It was found by tracing the current code, not counted as a completed fix or existing regression coverage.

Quality transforms should retain original supported observations and record their source relationships. A shared rule must govern which edges may become route geometry and fallback metrics so the image, interactive map, matcher and heatmap do not each invent different paths. Do not silently overwrite supplied totals or invent altitude, positions, timing or sensors to fill gaps.

## Proposed downstream path and sample reduction

Everything in this diagram after the selected recording is a **future stage**, except the existing basic summary reads. Names describe the intended domain stages, not functions already present in PR 48. Inputs are activity/recording IDs and versions; sample arrays remain outside Temporal history.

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

### PostGIS/PostgreSQL query boundaries

- `activity_samples` has the `(recording_id, sample_no)` primary key. `recordings.Repository.Samples` validates owner/reference and returns an ordered window of at most 10,000 rows. This is a count limit, not automatic time/metric aggregation; a new consumer must request the window or add a specific query.
- `route_parts.route` has a GiST index. `Repository.WithinBounds` joins the owner's current recording and filters known indoor/virtual context before `ST_Intersects`; it returns at most 1,000 part references, not route arrays. It is a spatial candidate query, not a segment traversal match or an implemented interactive-map endpoint.
- Current sample points have no individual spatial index. Spatial candidate work uses route parts; time/sensor work uses ordered sample windows. Add another index only for an actual query.
- Proposed map/preview/heatmap geometry must preserve part breaks. A simplifier must not connect sections across gaps or erase segment-matching input. Matching needs full ordered observations and direction/time checks after spatial candidate selection.
- Efforts should reference recording/version, segment/version and exact windows. Their identity must distinguish repeated traversals. Save supported split facts without copying an entire ride into every effort.
- All derived rows should be keyed by stable activity/effort identity and input/projection versions. A retry after commit must not duplicate them; a late older result must not replace a newer selected output. Delete/reclassification must remove or rebuild spatial contributions, efforts and aggregate history.
- These stages use native Temporal retries for transient database/storage errors and non-retryable errors for invalid inputs. Empty route/sensor outputs are valid where data is unavailable. No generic ledger, user-wide lock, polling coordinator or read-triggered repair is required.

## Delivery order

1. Correct FIT session-counter validation and inconsistent timing; add focused regressions for missing/invalid fields.
2. Resolve filename-dependent publication and source/selection metadata duplication before claiming storage is complete. Make version retention explicit.
3. Agree on GPS continuity, time-gap and elevation derivation rules using the history cases. Preserve source values and test geometry/metrics together; apply the same rules to later consumers.
4. Add bounded route/chart/image reads, then segment matching/effort views, then heatmaps and training/progress. Complete the actual consumer queries before choosing extra persisted resolutions or another database.
5. Implement archive extraction/metadata relations, units and source overlap, with explicit decisions for multisession, legacy FIT, JSON and metadata-only history.

The [full history findings](reviews/activity-history-import.md) retain the individual source cases; the [regression map](testing/activity-summary.md) identifies what is already tested. No automatic source-quality replacement, production release or historical replay is included in this document.

## Historical Bike product reference

The following reference was reviewed on 2026-11-01 at Bike `7b871c02d2058e25508ab4e9204e7cc24cb26e84`. It is retained for downstream screen requirements, not a claim about current Bike deployments or Move storage. The implemented path and storage decisions above take precedence over this older comparison.

The common Bike path is retained artifact → [activity_reprocessing::reprocess](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/bike-core/src/activity_reprocessing.rs#L79) → [format parser](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/bike-core/src/activity_parser.rs) → [summary/derived persistence](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/bike-core/src/entities/activities/parsed.rs). It saves scalar columns and derived_data_json on activities. The [Temporal derived stages](https://github.com/ericbutera/bike/blob/7b871c02d2058e25508ab4e9204e7cc24cb26e84/bike-rs/bike-temporal/src/workflows/steps/derived.rs) then match segments, rebuild segment analytics and achievements, prepare heatmaps, and update training/fitness.

At this revision Bike's application reads still use these JSON fields. Historical migrations and previous storage designs are not facts that current consumers use a different path.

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
