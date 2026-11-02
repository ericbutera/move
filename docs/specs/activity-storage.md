# Activity storage

## Delivery series

This branch contains step 3 of three stacked PRs. The full data flow below describes the completed stack; later-step functions and serving behavior are not present in an earlier step. Source links for later steps point at the delivery branch.

| Step | Branch | Added here |
| --- | --- | --- |
| 1 | `feat/activity-summary-delivery` | Recording types, central sport mapping, FIT/GPX/TCX decoders and fixtures. |
| 2 | `feat/activity-recording-storage` | Typed PostgreSQL/PostGIS publication, activity selection and repository reads. |
| 3 | `feat/activity-delivery` | Temporal wiring, offline place lookup, authorized API/UI and mocked workflow/API coverage. |

Only the complete third step makes manual uploads available as saved activities. No step deploys or merges the others.

Status: implemented in the second PR of the activity delivery series after the 2026-11-02 storage revision. Brevard's PostGIS provisioning is handled separately. Original uploads remain immutable objects; normalized data lives in typed PostgreSQL/PostGIS tables. There is no overloaded summary column and no normalized JSON recording object.

```mermaid
flowchart TD
    U["Upload: Morning ride.fit<br/>Synthetic original: 187,313 bytes"] --> O[("Object storage<br/>Unchanged original + SHA-256 + filename")]
    O --> L["LoadFIT / LoadGPX / LoadTCX<br/>Decode once"]
    subgraph TX["One transaction publishes an immutable recording version"]
        V[("recordings<br/>ID + owner + source/output hashes + versions<br/>title = Morning ride<br/>started_at = recorded 13:00Z<br/>sport = mountain_bike")]
        P[("activity_samples: 7,200 typed rows<br/>sample_no = 0, recorded_at = 13:00Z<br/>position = POINT(-85.6006 44.7631)<br/>heart_rate_bpm = 140, power_w = 220")]
        E[("recording_laps / recording_events<br/>Ordered boundaries, pauses and totals")]
        G[("PostGIS route_parts<br/>LineString in EPSG:4326 per GPS part<br/>GiST spatial index")]
        P --> G
    end
    L --> V
    L --> P
    L --> E
    V --> S["SaveActivity<br/>Select this completed recording ID/version"]
    S --> A[("activities<br/>Stable activity ID + owner + source<br/>Current recording ID<br/>Separate user title/place edits")]
    A --> R["Owner-scoped list/basic detail<br/>Read typed summary columns only"]
    S --> LOC["ResolveLocation<br/>Read first eligible coordinate<br/>Offline GeoNames lookup"]
    P -. bounded coordinate query .-> LOC
    LOC --> A
    G --> Q["Owner-scoped current-route bounds queries<br/>Ordered sample windows for later stages"]
```

## Granularity and publication

The [database reference](../database.md) describes each table. A sample keeps its order, null sensors and nullable time even without GPS. Lap/event rows retain explicit boundaries and totals. Breaks and missing GPS split spatial geometry; duplicate points remain intact. Route-only GPX stays untimed. One valid coordinate is retained as a point without fabricating a line.

Load commits a complete immutable recording version before returning its UUID. Publication uses bounded batches and a transaction; a failure rolls back the header and all child rows. Concurrent/retried publication uses the same content-derived recording UUID and cannot duplicate samples. The normalized checksum streams a header and ordered rows; it does not allocate or persist another full JSON recording.

SaveActivity reads the small typed header and selects it under the existing newer-version guard. Most parsed summary values live in `recordings`; `activities` also stores the normalized sport and a start-time pagination copy, plus selection/source metadata, stable identity and user edits. The [lineage duplication audit](../activity-data-lineage.md#duplication-audit-and-required-cleanup) identifies these copies, their purposes and the remaining consolidation work. Full sample rows are not copied by SaveActivity. A retry after saving cannot duplicate an activity; a late older parser cannot replace the selected version. ResolveLocation remains separate and saves a label after activity persistence. It queries the first coordinate, and a place failure leaves the saved activity available.

The normalized Move sport and source aliases live in [`internal/activity/sport.go`](../../internal/activity/sport.go). Loading resolves it once; `activities.sport` stores the value used by reads. Format adapters live in `internal/recording/fit`, `gpx` and `tcx`, each exposing `Decode` with short private helper/method names.

## Queries and indexes

- The `(recording_id, sample_no)` primary key supports bounded ordered sample windows, including selected effort windows. A full recording read is reserved for reprocessing/exports.
- The owner/start/activity-ID index supports summary keyset pagination, with untimed activities last.
- Route-part GiST indexing supports spatial bounds queries using `ST_Intersects`. Queries join the owner's current recording selection and exclude known indoor/virtual recordings, so retained older versions cannot appear as current routes.
- Sensor-only recordings produce no route parts. Unknown context remains unknown; geometry does not establish outdoor travel.
- Spatial candidate filtering does not establish a directional/repeated segment match. Matching still needs ordered sample windows; it remains a later stage.

PostGIS is a PostgreSQL extension, so spatial geometry and typed sensor rows share transaction and ownership boundaries. Per-point spatial indexes are deferred until a query needs them. See [PostGIS spatial indexes](https://postgis.net/documentation/faq/spatial-indexes/) and [geometry data management](https://postgis.net/docs/using_postgis_dbmanagement.html).

## Earlier measured synthetic example

A generated two-hour ride has 7,200 samples with GPS, elevation, distance, heart rate, cadence, power, speed and temperature. These measurements were made inside Docker on 2026-11-02 while comparing storage choices. GPX/TCX contain comparable data, rather than byte-identical information.

| Representation | Measured bytes |
| --- | --: |
| FIT original | 187,313 |
| Comparable GPX original | 1,756,986 |
| Comparable TCX original | 2,871,619 |
| Previous normalized JSON representation | 1,724,258 |
| Same previous representation, gzip compressed | 185,358 |
| Previous compact summary JSON | 575 |
| One sample as JSON | 221 |
| Illustrative typed PostgreSQL tuple using numeric latitude/longitude | 105 |

The 105-byte tuple illustration excludes indexes, page occupancy and PostGIS geometry costs; it is not a measurement of the final PostGIS schema. These are format-size examples, not production benchmarks or a claim that rows take less space than compressed files. Real file sizes/hashes and independently inspected values are pinned in `data/recordings.json` for eight rides and 18 segments.

## Deferred alternatives

PostgreSQL/PostGIS is the initial online authority. TimescaleDB may be evaluated for large sensor histories, including untimed-recording constraints. Parquet/DuckDB may serve analytical exports; ClickHouse would require a separate justified workload. None is required for this delivery, and none has been deployed by this draft.

The [current lineage](../activity-data-lineage.md) traces each function, measured fixture cardinalities, history findings, remaining duplication and proposed downstream reductions. Route parts are full resolution today; sampling and GPS/elevation quality rules are not implemented.
