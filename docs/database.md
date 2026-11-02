# PostgreSQL and PostGIS storage

This reference describes the current layout, including bulk archive imports, on 2026-11-02. The [ingestion contract](specs/activity-ingestion.md) owns behavior, the [lineage](activity-data-lineage.md) traces producers/consumers and sample counts, and [TODO](TODO.md) owns the remaining cleanup and capabilities.

PostGIS is an extension of the same PostgreSQL database. `recordings` is a table containing recording headers, not another database or a table of every GPS fix. The [Goose baseline](../internal/migration/migrations/202610310001_initial.sql) creates the initial layout and enables PostGIS when available. The application tables have no JSON, JSONB or array columns. Originals remain retained objects; there is no normalized JSON recording object.

## Tables and granularity

| Store/table | Row granularity | Stored data |
| --- | --- | --- |
| Object storage | Original key per owner/hash/extension | Exact FIT/GPX/TCX bytes, retained ZIPs and original filename/download metadata. Resumable tus bytes/offset metadata are durable staging on the same persistent upload volume and are removed after acknowledgement, rather than another normalized recording store. Compact manifests, linked provider metadata and per-file reports are separate objects, never another normalized sample store. The key contains the content hash, not a filename or activity date. |
| `users` | Owner | Authenticated profile and owner UUID. |
| `activities` | Stable owner/source activity | Selected recording ID, source/output identity and version metadata, saved normalized public sport, indexed start copy, separate title/place edits and resolved place. A composite foreign key prevents selecting another owner's/source's recording. |
| `recordings` | Immutable completed parsed version | Source URI/hash/filename and optional immutable metadata URI/hash pair; normalized hash; parser/schema versions; raw type declarations; typed parsed title, start/end/offset/timezone, source place, sport/context/assistance and individual metric/provenance columns. |
| `activity_samples` | Supported observation per `(recording_id, sample_no)` | UTC time/remainder; nullable `geometry(Point,4326)`; SI elevation, cumulative distance, HR, cadence, power, speed and temperature; break flag and route part number. Sample order, repeated timestamps/positions and missing values are preserved. |
| `recording_laps` | Source lap per recording/lap number | Recorded start/end, sample-window reference and typed totals/provenance. TCX assigns windows during append; FIT locates observations within available recorded lap bounds. Missing bounds do not become a fabricated window. |
| `recording_events` | Source event per recording/event number | Time/remainder, kind and transition type in source order, such as device timer start/stop. These are separate from Temporal workflow history and regular sensor observations. |
| `route_parts` | Continuous GPS group with at least two points | `geometry(LineString,4326)`, first/last sample number and count. XY vertices preserve order/duplicates. Singleton GPS observations remain in samples. The line contains no sensor/time arrays. |

For the measured Lumberjack fixture, this means **one activity, one recording header, 35,797 sample rows, three route-part rows, one lap and eight events**. A reprocessing version can add another recording snapshot; it does not create another current activity for the same owner/source hash.

## Why sample metrics share a row

Elevation, speed, HR and position belong together when they describe the same recorded observation. They have separate typed columns. This stores the recording/sample identity and time once and allows comparisons across metrics without reconstructing alignment through several metric tables. Absent readings remain null; no resampling or zero filling is implied.

Activity/lap totals, future chart buckets, daily training facts and spatial route geometry have different granularities and consumers. Those are separate outputs. A future independent sensor stream with its own clock/rate can also need its own representation; the current adapters do not create arbitrary metric-name/value rows or separate raw elevation/speed tables.

Selecting only elevation reduces response columns but does not guarantee reading only elevation bytes from disk: ordinary PostgreSQL storage is organized by rows/pages. Narrow tables or additional indexes need a measured query need, not an assumption that splitting metrics is automatically faster. Missing values use a null bitmap; they do not require a separate row. [PostgreSQL row storage](https://www.postgresql.org/docs/17/storage-page-layout.html).

## Identity, versions and publication

[identify](../internal/storage/recordings/identity.go) creates a stable activity UUID from owner/original SHA, then (schema 3 onward) a recording UUID from that activity identity and parser/schema versions. The normalized checksum remains separate and verifies the exact selected output. Schema 2 recordings retain their original content-derived identity on reads. The checksum streams the typed header, versions and ordered samples/laps/events through transient JSON serialization. That serialization is not stored. Route geometry is derived from the sample positions/breaks; it is not another separately hashed sample array.

`schema_version` identifies the normalized representation; `parser_version` identifies decoding/derivation rules. Both are currently 3 in [the shared contract](../internal/activity/recording.go), separate from Goose migration numbering. Changes to normalization or route construction must account for output versions and reprocessing; changing code alone does not replace an already published immutable output.

[Publish](../internal/storage/recordings/repository.go) inserts the header, bounded batches of samples/laps/events and route geometry in one transaction. It returns only after commit. An existing owner/source/parser/schema publication reuses its completed header and children. The first completed snapshot wins for those versions, including its filename and linked metadata. A renamed or overlapping import cannot publish a second same-version sample set. Child primary keys and transaction boundaries prevent partial/duplicate child sets.

[Save](../internal/storage/activities/repository.go) verifies the completed header and selects it for the stable activity. Its upsert allows a higher parser version, or a higher schema version when parser versions match; identical/older versions preserve the current selection. Selection clears the old resolved place while preserving user edits. Place enrichment must match the exact selected recording ID/hash/versions, and the caller supplies the label's provenance.

SQL timestamps store UTC instants. A separate 0–999 nanosecond remainder preserves precision below PostgreSQL's microsecond timestamp storage; together they restore one original instant. The remainder is not a duplicate timestamp.

## Duplication and retention

The current layout contains deliberate repeated representations and metadata that still needs consolidation. It is not free of unnecessary copies.

| Repeated value | Current purpose | Remaining decision/work |
| --- | --- | --- |
| Original bytes and normalized supported fields | Recovery input versus queryable observations | Keep both; never replace originals with cleaned/display output. Unmodeled source fields remain only in the original. |
| Sample XY and full-resolution route vertices | Timed/sensor observation versus indexed spatial route | Explicit derived duplication. Keep for the actual spatial query purpose; do not add another interchangeable full route array/object. Compare its cost with indexed part bounds plus ordered sample reads before changing this design. |
| Parsed `recordings.sport` and public `activities.sport` | Immutable parser result versus directly saved active classification | Reads use `activities.sport`. Give future reclassification explicit snapshot/current semantics and rebuild eligibility-dependent outputs. Keep raw source declarations distinct from normalized values. |
| Recording start and indexed activity start | Versioned precise parsed start versus owner/start/ID pagination | Explicit serving/index copy written with selection. No second full activity summary is needed. |
| Recording hash/parser/schema versions in the selected activity and header | Current selection/enrichment guard implementation | Consolidate through the selected header without losing stale-run protection. The database does not independently constrain every copied value to equal that header. |
| Source URI/filename in activity, recording and object metadata | Current independent publication/read validation and download behavior | Choose one authoritative source descriptor; retain required owner/source foreign-key identity. Repeated source metadata must not become independently editable truth. |
| Full sample sets in superseded versions | Retained reprocessing snapshots | Define retention/retirement of obsolete versions and failed/unselected outputs. No automatic garbage collection exists. Current reads join only the selected version. |

For schema 3+, identical owner/source bytes/parser/schema reuse the same recording UUID even when the retained filename or provider metadata changes. The first completed snapshot remains immutable; importing another archive does not silently revise an existing same-version activity. A newer parser/schema version can publish a new snapshot and pass the existing selection guard. The checksum still covers its actual header and rows. Old schema 2 snapshots keep their content-derived UUIDs for read compatibility.

A different original SHA can still represent the same real-world ride. Hash-based publication does not solve archive/provider identity, cross-format overlap or source-quality precedence. Those need explicit relationships and preservation of user edits, not automatic best-source replacement.

## Queries and indexes

- `(recording_id, sample_no)` supports ordered windows. [Samples](../internal/storage/recordings/query.go) checks owner/reference and allows at most 10,000 observations per request. This is a repository count bound, not a chart aggregation API. Full `Read` is reserved for reprocessing/exports.
- The activity owner/start/ID index supports keyset list pagination, with untimed activities last. List/Get fetch selected typed headers and apply user/resolved-place precedence, without sample/lap/event/geometry reads.
- The route GiST index supports [WithinBounds](../internal/storage/recordings/query.go) using `ST_Intersects`. It joins only the owner's selected recording and excludes known indoor/virtual context, returning at most 1,000 part references. This is candidate filtering, not a directional segment match or an interactive-map endpoint.
- Sample points have no individual spatial index. Route parts serve spatial queries; sample windows serve time/sensor queries. Add an index for an identified consumer, not one per metric by default.
- Source breaks/missing GPS split route parts. Large coordinate jumps and long time gaps currently pass through. The geometry index does not establish travel quality.

See [PostGIS spatial indexes](https://postgis.net/documentation/faq/spatial-indexes/) and [geometry storage](https://postgis.net/docs/using_postgis_dbmanagement.html). Geometry, typed sensor rows, ownership and publication share PostgreSQL transaction boundaries.

## Size measurements

The [lineage's real-file table](activity-data-lineage.md#actual-counts-and-sizes-no-hidden-downsampling) owns decoded/sample/route cardinalities. Those counts are not a database disk-size benchmark.

### Earlier measured synthetic example

A generated two-hour recording had 7,200 observations with GPS, elevation, distance, HR, cadence, power, speed and temperature. These measurements were made inside Docker on 2026-11-02 when comparing encodings. The GPX/TCX contain comparable fields, rather than byte-identical source information.

| Representation | Measured bytes |
| --- | --: |
| FIT original | 187,313 |
| Comparable GPX original | 1,756,986 |
| Comparable TCX original | 2,871,619 |
| Earlier normalized JSON encoding, not the current store | 1,724,258 |
| That encoding compressed with gzip | 185,358 |
| Earlier compact summary JSON | 575 |
| One sample as JSON | 221 |
| Illustrative PostgreSQL tuple using numeric latitude/longitude | 105 |

The 105-byte tuple excludes indexes, page occupancy and PostGIS geometry costs and is not the final schema's row size. None of these figures demonstrates that relational rows take less disk than compressed originals. Final heap/TOAST/index/WAL sizes, projection/image sizes and cold/warm query behavior remain unmeasured. Do not multiply a JSON sample size or the illustrative tuple by N and present it as database disk usage.

## Environment and scope

Local Compose uses the pinned PostGIS image. Any running environment needs compatible PostgreSQL/PostGIS, migrations and API/import-worker versions. Production rollout and historical replay follow their own authorized operational process; old one-off database-reset or paused-writer notes are not current release instructions.

Normal tests use unit fixtures/mocked boundaries. The small repository transaction/PostGIS checks are explicitly optional; the [test map](testing/activity-summary.md) owns their opt-in command and limits. Default CI does not provision a test database.

PostgreSQL/PostGIS is the selected online store. TimescaleDB, Parquet/DuckDB and ClickHouse are not parts of this implementation. Consider another layout/engine only when a concrete workload and storage/query measurements justify it.
