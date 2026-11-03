# Activity ingestion

This is the current pipeline contract and data lineage. It describes repository behavior, not a claim about deployment or historical replay. [TODO](../TODO.md) owns unfinished work; the [test map](../testing/activity-summary.md) owns fixtures and verification commands. The dated [history findings](../reviews/activity-history-import.md) remain evidence of known source-data problems.

## One shared import path

Every producer retains its original bytes and passes an `activity.Import` descriptor into the same ActivityImport workflow. The descriptor contains the authenticated Move owner, original URI/SHA-256, inert original filename and optional metadata reference. File bytes, recordings and sample arrays never enter workflow/activity inputs, results or heartbeat details.

| Input | Producer-specific work | Shared handoff and current state |
| --- | --- | --- |
| Manual FIT / GPX / TCX | Validate the supported suffix and bounded upload; retain the original | ManualUpload awaits ActivityImport. Implemented. |
| Garmin account ZIP or UploadedFiles part | Select native activities from the export; inspect FIT FileId to skip health/settings files | Each retained native original enters ActivityImport. Implemented; Garmin summary edits are not associated by guessed IDs/times. |
| Strava account ZIP | Match activities.csv Filename exactly, unwrap gzip and retain explicitly linked scalar metadata | Each retained native original enters ActivityImport. Implemented; missing/unsupported originals are per-activity failures. |
| strava-integration | Fetch/retain the provider JSON, then return the same Import descriptor | The provider workflow already calls ActivityImport. Acquisition, account operations and the vendor-owned JSON decoder remain explicit non-retryable stubs. No provider tokens or quotas move into readers. |

```mermaid
flowchart TD
    MAN["Manual upload: retain native original"] --> IMPORT["ActivityImport"]
    GAR["Garmin archive: select and retain native originals"] --> IMPORT
    STR["Strava archive: retain original + linked metadata"] --> IMPORT
    GATE["strava-integration: acquisition and JSON decoder TODO"] -.-> IMPORT
    IMPORT --> SAMPLES["CreateActivitySamples"]
    SAMPLES --> DETAIL["CreateActivityDetail"]
    DETAIL --> SUMMARY["CreateActivitySummary"]
    SUMMARY --> ROUTE["CreateActivityRoute"]
    ROUTE --> SELECT["SaveActivity: select completed recording"]
    SELECT --> PLACE["ResolveLocation: optional place enrichment"]
    SELECT --> READ["Saved list/basic detail: zero sample rows"]
```

The [workflow](../../workers/ingestion/workflows/activity.go) owns this concrete sequence. [Output activities](../../workers/ingestion/activity_outputs.go) do I/O through the shared decoder/storage functions. Add future named outputs to this DAG; no provider needs a second normalization, publication or serving pipeline.

## Current output stages and persisted data

| Stage | Actual work | Persisted output and activity result |
| --- | --- | --- |
| CreateActivitySamples | Read and verify the retained original; choose one decoder by suffix; validate actual content; decode once. Retain native header/totals and every supported ordered sample, lap and event. Native title/time fallbacks are prepared here; sample-derived aggregate metrics are deferred. | One unselected recording header and its native observation rows, committed atomically. Return only the recording UUID. |
| CreateActivityDetail | Read metadata from the canonical retained source and apply title/type/context/provider enrichment through the shared mapping. | Typed detail columns on that recording; no sample result. |
| CreateActivitySummary | Read saved observations and fill missing distance/time/elevation totals, preserving native totals and metric provenance. | Typed metric/provenance columns and updated normalized checksum; no sample result. |
| CreateActivityRoute | Build ordered PostGIS route parts in SQL. Explicit source breaks and missing GPS split geometry. Singleton GPS observations remain in samples. | Route rows and a completed recording. The worker does not hydrate samples for this stage. |
| SaveActivity | Verify ownership/source/checksum/versions and completeness; select the recording for the stable activity. | Current activity selection plus indexed sport/start copies. Preserve user edits; no observation copies. |
| ResolveLocation | Skip an existing place, known indoor/virtual context and GPS-free input; read at most one coordinate and use the offline GeoNames snapshot. | Optional place/provenance on the exact selected version. Failure after three 30-second attempts leaves the saved activity available. |

CreateActivitySamples is the only source-decoding path for live imports. Legacy LoadFIT/LoadGPX/LoadTCX/LoadJSON registrations compose the same output functions for replay; they contain no second parser or publisher. Pure decoder facades used by offline fixture/export callers also reuse the same native decoder and Summarize function.

The sample stage commits native rows in one transaction. Detail and summary transactions lock one recording, verify its saved checksum and advance once. The route transaction creates geometry and marks completion together. Repeating an already completed stage does nothing; an earlier stage cannot overwrite a later output. Incomplete rows remain available for recovery but cannot pass Summary or activity selection. This is one recording's publication invariant, not a user-wide lock or a generic workflow ledger.

## Code ownership

| Location | Responsibility |
| --- | --- |
| [internal/activity](../../internal/activity) | Shared source/reference/output contracts, canonical sport/context mapping and native file suffixes/limits. |
| [internal/recording](../../internal/recording) | Common value/time/coordinate validation, native FIT/GPX/TCX adapters, detail fallbacks and aggregate derivation. TCX is a file format even though its XML namespace is Garmin's. |
| [internal/archive](../../internal/archive) | Shared ZIP/gzip access, safe paths, bounded original retention, temporary extraction lifecycle, read-only file trees, logical cursors and permanent batch reports. Provider layout rules do not live here. |
| [integrations/garmin/archive](../../internal/integrations/garmin/archive) | Garmin export parts and activity-file selection. |
| [integrations/strava/archive](../../internal/integrations/strava/archive) | Strava CSV columns/units, explicit original relation and metadata extraction. |
| [integrations/strava/recording](../../internal/integrations/strava/recording) | Strava JSON decoder seam used by the shared sample stage; currently unimplemented. |
| [integrations/strava](../../internal/integrations/strava) | Gateway acquisition/account seams and provider entry workflows/registration. |
| [workers/ingestion](../../workers/ingestion) | Output activities, runtime dependencies, registration and replay adapters. Its workflows directory contains DAGs and their direct tests. |
| [internal/uploads](../../internal/uploads) | Retain originals and enqueue workflows; resumable transfer/status/reprocess application services. |
| [internal/storage](../../internal/storage) | Object access, normalized rows, selected activities and owner-scoped serving queries. |

File suffixes and the 50 MiB native-original limit have one shared definition. The manual browser picker contract is generated from that allowlist. Manual originals, extracted originals, archives and compact artifacts use the same bounded content-addressed writer; ZIP size limits differ from native-original limits. Provider adapters call shared archive operations directly, without a handler registry or another orchestration framework.

CreateActivitySummary also saves nullable average/maximum speed, heart rate, cadence and power in typed recording columns with metric provenance. Native FIT session values win. Missing sensor averages use the arithmetic mean of present supported samples, including zero; maxima use present samples. Fallback average speed is distance divided by positive elapsed seconds, without substituting timer/moving time or inferring motion. Empty sensors stay null. Existing recording versions remain readable and require explicit reprocessing for these new summaries.

## Storage and lineage

PostgreSQL/PostGIS is the online normalized store. Object storage retains originals, linked source metadata and permanent import reports. There is no stored normalized JSON recording, JSONB summary, copied sample array in a workflow, or read-triggered repair.

| Store/table | Granularity and purpose |
| --- | --- |
| Original objects | Exact original bytes at owner/hash-prefix/hash.extension. Equal bytes and suffix for an owner resolve to one key. Filename is separate inert metadata, never an object path or recorded start time. Retain originals for reprocessing. |
| Source metadata / import reports | Immutable scalar metadata and permanent per-file outcomes. Each completed batch report links its predecessor; the final result references the last report. No extraction manifests or recovery snapshots. |
| Archive workspace | Temporary extracted files on shared application storage, scoped to one parent workflow execution. PrepareArchive publishes a complete directory; processing mounts it read-only. CleanupArchive removes it after the entire provider DAG settles. The original ZIP remains retained forever. |
| tus staging | Partial transfer bytes and offsets on the persistent upload volume. Remove after retention/enqueue acknowledgement; abandoned-transfer cleanup remains unfinished. |
| recordings | One parsed version header: canonical source and optional metadata reference, normalized checksum, parser/schema versions, output stage, native declarations, typed detail and metric/provenance columns. Mutable only while required outputs complete, then immutable. |
| activity_samples | One row per ordered supported observation: UTC timestamp/remainder, nullable PostGIS Point, SI elevation/distance/HR/cadence/power/speed/temperature, source break and route-part number. |
| recording_laps / recording_events | Ordered source lap totals/windows and native timer/other events. No copied sample arrays. |
| route_parts | One full-resolution ordered LineString per GPS group with at least two observations. Geometry repeats XY intentionally for spatial queries, not sensor/time arrays. |
| activities | Stable owner/source identity, selected recording/version guard, indexed start and normalized public sport, separate user edits and resolved place. |

A 35,797-observation Lumberjack fixture remains 35,797 sample rows. Its spatial output has three route parts and 35,794 vertices because singleton GPS groups cannot form lines; those observations remain in samples. Current reduction of supported observations is zero. The reviewed [fixture manifest](../../data/recordings.json) owns exact original bytes/hashes/counts; JSON byte examples are not PostgreSQL heap/index/WAL measurements.

The owner/start/ID index supports keyset activity pagination. List and basic detail join the selected typed header and return zero samples. The repository's sample-window read allows at most 10,000 observations. Its spatial read uses GiST/ST_Intersects and returns at most 1,000 eligible selected route-part references. These are repository bounds, not completed route/chart/map endpoints or a segment matcher.

UTC timestamps have separate supplied offset/timezone metadata. A 0–999 nanosecond remainder preserves precision below PostgreSQL's microsecond timestamp storage.

### Identity, reprocessing and repeated storage

Activity UUID is stable for owner/original SHA-256. Schema 3+ recording UUID is based on that identity plus parser/schema versions; schema 2 reads retain their original content-based identity. Current parser/schema version is 5. The normalized checksum covers the typed header and ordered samples/laps/events through transient hashing, never a persisted JSON recording.

Same-byte imports reuse one native snapshot per version, including its canonical source/metadata reference. Completed same-version detail is not silently overwritten by another filename/archive. Different original hashes can still describe the same real ride; no automatic best-source replacement or cross-format merge is implemented. A newer parser/schema version can publish a new snapshot and pass the selection guard. Older/identical versions cannot replace the selection, and late geocoding cannot update another selected version. User edits remain separate and win on reads.

Some repeated values are deliberate or unresolved:

- Original bytes and typed normalized fields serve recovery versus online queries. Keep both.
- Sample XY and route vertices serve ordered sensor reads versus indexed spatial candidates. Do not add another interchangeable full-route object.
- Public sport/indexed start and selected recording hash/version copies support serving and stale-run guards. Consolidation must preserve those guarantees.
- Source URI/filename currently also appear in activity, recording and object metadata. Their authoritative descriptor/retention still needs consolidation.
- Superseded/failed/unselected recording versions need explicit retirement rules. No automatic normalized-output garbage collection exists.

A Temporal version marker preserves the pre-staging command sequence for existing activity histories. Newly started workflows use separate output stages. File I/O stays in Activities, and stages exchange only compact references. Content diagnostics are capped so malformed originals do not create oversized activity failures.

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
| Timing | Retain supplied recorded instants; use first/last valid samples when native bounds are absent. Never use upload time or GPX document creation. Route-only/untimed input remains untimed. Supplied FIT end validation still has a known defect. |
| Native totals | Retain supplied distance, elapsed/timer/moving and elevation totals with provenance. These fields have different meanings. TCX lap TotalTimeSeconds is timer duration, not moving time. |
| Missing totals | Summarize fills missing elapsed from recorded/sample span, distance from ordered cumulative increments or adjacent coordinates, and ascent/descent from altitude deltas. Skip explicit breaks. CSV moving time can fill a missing activity value, never manufacture route timing. |
| Place | User place, meaningful source place, then saved offline nearest-populated-place label with dataset provenance. This is not street-level geocoding or a boundary determination. |
| Quality | No GPS jump/time-gap cleaning, elevation noise correction, speed derivation, downsampling or display simplification is implemented. Bounds-valid coordinates and recorded totals are not a quality guarantee. |

Native observations and native totals remain distinguishable from derived/display data. Resolve continuity, elevation initialization/noise and conflicting speed/distance rules before silently changing saved totals or geographic eligibility. The history inspection contains concrete examples; they are not approved repair thresholds.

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

Owner-scoped status reads native Temporal state without reparsing or restarting work. Explicit Reprocess retained ZIP starts a full pass after a closed execution, including success; an active execution is reused. Same-version completed recordings stay immutable. New decoding rules require a new parser/schema version. Status beyond Temporal retention becomes retained/reprocessable; permanent archive history and a live per-file archive stream remain unfinished. Abandoned tus staging cleanup and explicit retained-output retention remain unfinished.

## Serving and future named outputs

Current list/basic detail reads saved fields only. List pages default to ten activities, filter by canonical sport before keyset pagination and bind cursors to the selected filter. Responses contain route availability without loading observations. Route reads resolve the owner's selected recording once, then select ordered route parts by that recording ID, preserving breaks and the 100,000-point/1,000-part bounds. Populated chart/lap projections, renderer previews, heatmaps, segment matching and fitness/freshness are not implemented. The detail-card UI and empty response contracts are staged separately. Add each as a concrete Activity with a persisted output, stable domain key and explicit input/output versions. Pass selected recording IDs/references, never sample arrays. Empty GPS/sensor output is a valid result where source data is unavailable.

| Future stage | Inputs and persisted output | Required decisions/dependencies |
| --- | --- | --- |
| CreateActivityViews | Full saved observations → bounded route/chart/lap projections with source sample-number correspondence | Shared continuity/elevation rules, measured display tolerances/budgets and projection versions. Display reduction never replaces full matching/training input. |
| CreatePreviewImage | Saved route projection + bounds/style/renderer version → cached map-renderer image | Reuse the map projection and map renderer. No second route parser, full-array workflow payload or render-on-list repair. |
| CreateHeatmapEntry | Eligible selected recording route → idempotent spatial contribution/chunks/tiles | Exclude known virtual/indoor travel; define unknown-context and discontinuity policy. Reclassification/deletion must remove the old contribution. |
| MatchSegments | GiST spatial candidates + full ordered samples + segment version → distinct ordered effort windows | Direction, timing, repeated traversals, stable traversal index and route versions. Windows reference sample/time/distance bounds without copying the full recording. |
| CreateEffortViews / SegmentAnalytics | Saved effort windows → bounded selected-effort views, ranks and period summaries | Explicit timing/tie/rank rules and source/version invalidation; keep repeated efforts separate. |
| AnalyzeTraining | Full timed sensors + athlete/profile/threshold versions → activity/session load facts | Define supported models and missing-data policy. Untimed/GPS-only input must not fabricate power, intensity or load. |
| UpdateFitnessAndFreshness | Saved load facts + affected date range + model/profile versions → daily history, fitness, fatigue and freshness projections | Define model/time-window semantics and historical rebuilds. Late imports/edits/deletes invalidate affected history. No history-wide calculation on GET. |

The immediate correctness gaps are supplied FIT time bounds, GPS continuity/time gaps, elevation initialization/noise, source/metadata authority/retention, explicit provider-original overlap and unsupported recording shapes. Edit/delete and sport/training/race classification use owner-scoped API mutations. Public reprocessing and invalidation of future derived outputs remain unfinished. Existing edit columns and archive replay do not provide those product capabilities.

A new producer should retain a source and call ActivityImport. A new file format should implement the common recording adapter and reuse normalization/output stages. A new derived capability should append its own persisted output stage with explicit dependencies. No generic ledger, second coordinator or user-wide lock is needed.

HTTP requests and response envelopes live in internal/api/models; shared limits, cursor serialization and result windows live in internal/api/pagination. The API request owns sport validation, page limits and filter-bound cursor encoding/decoding; cursors use the indexed timestamp precision without reducing the returned recording precision. Repositories own Ent and SQL selection. HTTP handlers only adapt the authenticated principal, request and response.

## Verification and speed

Normal local hooks use fixture unit tests, SDK workflow mocks and in-process API seams. The Go task enables existing repository/PostGIS cases when MOVE_TEST_DATABASE_URL is configured. The local test-postgres service uses the pinned PostGIS image and a bounded 512 MiB tmpfs for its entire data directory, with no persistent test data volume or published port. Default CI uses unit fixtures and mocked repositories, with no database server or test data volume. The pinned strict Woodpecker schema does not accept a tmpfs service definition; database-backed CI is not enabled or claimed. Application PostgreSQL and uploads keep their persistent storage.

The Go task has a 90-second deadline and a 60-second per-package timeout; ci:check has a two-minute deadline. These fail slow runs without removing checks. Tool/compiler/package caches remain shared. Dependency setup, release image publication and deployment are outside the check-task deadline; actual end-to-end CI/CD duration must still be measured on the runner. See the test map for service lifecycle and commands.

Fixture/repository verification is not an upload-to-production acceptance claim. Confirm compatible PostGIS, migrations, exact API/worker images and an authorized live import/replay before claiming deployment or recovered history.

## Activity presentation

- List cards follow Bike's full-width route-above-card layout, sport icons, title/place/time metadata and five metric tiles. Use saved summaries and separate route reads. The current preview is a route-only SVG and preserves disconnected parts; enhanced basemaps remain unfinished.
- Reuse Bike's icon-and-text sport menu, keyboard navigation and compact square upload link. Keep the sport filter in the URL and use cursor-backed infinite scroll for the activity list; reset the feed when the sport changes and retain valid no-route/empty/error states.

- Detail uses Bike's header/actions, primary summary, activity data, interactive route map, segments/climbs tabs, zone distribution, ride signals and lap cards. The map reuses Bike's light/dark OpenFreeMap styles and preserves disconnected route parts. Data, metadata and route reads are live; the new analysis card contract returns empty arrays until the next-PR producers are implemented. Unsupported segment-building, source-download and derived-data actions are omitted.

## Manual upload receipts

- Retain the original and an owner-scoped receipt before enqueueing. Return the receipt ID, filename, size and queued time rather than a private object URI. Persist processing/completed/failed/cancelled outcomes and an optional resulting activity link; stale processing cannot overwrite a terminal result. Record enqueue failures visibly.
- Receipts outlive Temporal retention and begin with this release. Do not invent times/outcomes for older retained files. Existing archive upload/status/report behavior remains separate.

Upload history stores scalar typed columns. Its request model owns limits and cursor handling; cursors contain only the queued timestamp and upload ID and are never persisted. Handlers, services and repositories use the same ListRequest and UploadListRequest models from internal/api/models; there are no parallel domain query DTOs. The repository builds an owner-scoped indexed query and returns typed rows.

- The picker accepts multiple native files using the generated suffix allowlist and existing 50 MiB limit. Queue files independently and show immediate per-file success/failure feedback. Preserve archive uploads on the same page.
- Show durable uploaded-file history with status, filename, queued time and completion links. Use the shared numbered pagination control and cursor-history hook rather than appending uploads. Poll only the displayed page while its uploads are active, stop at terminal outcomes and refresh activity reads when processing completes. Other lists use numbered pagination; only activities use infinite scroll.

## Activity management

PATCH edits title, sport, training/race purpose, location, description, private notes and gear display name using typed columns. Empty location restores the source/resolved location. User edits survive reprocessing; source headers and measurements remain unchanged. DELETE records a tombstone and clears upload-history links transactionally. Public list/detail/route/spatial reads exclude deleted rows, and late ingestion cannot revive them or relink a receipt. Retained originals and recordings remain available for explicit reprocessing.

## Detail-card contract staging

GET /activities/{id}/analysis authorizes the owner once and identifies the selected recording, then returns typed empty arrays for segment efforts, climbs, heart-rate zones, ride signals and laps. It performs no derivation or pipeline repair. The Bike-style cards consume this contract; populated examples are synthetic unit fixtures only. Existing saved summary/metadata and route reads remain live. The next-PR checklist in TODO owns the required persistence, bounded readers, configuration, producers and backfill work.
