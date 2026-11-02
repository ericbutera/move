# Activity ingestion contract

This is the behavior contract for manual and bulk archive imports on 2026-11-02. The [lineage](../activity-data-lineage.md) traces concrete functions, transforms and sample counts; the [database reference](../database.md) owns tables, keys and repeated representations; [TODO](../TODO.md) owns the ordered unfinished work. The [test map](../testing/activity-summary.md) identifies unit coverage and optional database checks. Activity-type constants and aliases belong only in [Go code](../../internal/activity/sport.go).

## What is implemented

| Capability | Current state |
| --- | --- |
| Manual upload | Authenticated FIT/GPX/TCX upload retains the original and filename, then starts Temporal. Maximum body/original size is 50 MiB. |
| Decoding | Concrete format adapters produce a shared typed recording: every supported observation, summary, laps, events and explicit breaks. |
| Persistence | One transaction publishes a recording header, typed sample/lap/event rows and PostGIS route parts. SaveActivity selects that completed version for a stable owner/source activity. |
| Place | A separate ResolveLocation Activity uses the embedded GeoNames snapshot after saving. Known indoor/virtual and GPS-free recordings skip lookup. |
| Reads and UI | Owner-scoped list and basic detail endpoints/screens return saved summary fields. They do not return samples, maps, charts or laps. |
| User edits | Separate title/place columns are preserved and override parsed values on reads. Edit/reclassification/delete endpoints and screens are not implemented. |
| Bulk archive intake | Authenticated streaming Garmin/Strava ZIP upload, retained originals, bounded extraction/import pages, owner-scoped status/retry and a small upload/status screen. See the archive policy below. |
| Deferred intake | Strava JSON loading, metadata-only activities, Garmin summary matching, provider acquisition and account operations remain unimplemented. |
| Deferred outputs | Map images, interactive route/chart/lap views, segment definitions/matching/efforts, heatmaps and training/fitness outputs are not implemented. |

These statements describe repository code. Deployment and historical replay are separate operational work; a merged PR does not identify the running application version.

## Objects and identities

- **Import:** owner UUID, original URI, original SHA-256, optional filename and optional linked metadata reference. This descriptor enters Temporal; bytes and sample arrays do not.
- **Original / RawActivity:** retained bytes at `<owner>/<sha[:2]>/<sha>.<extension>`, with filename metadata. Retain for recovery, original downloads and reprocessing. The filename is inert metadata and never a filesystem path.
- **Recording:** one immutable parsed output version. Its scalar header is a `recordings` row; child tables contain ordered observations, laps/events and spatial route parts. The source hash and normalized hash have separate meanings.
- **Activity:** the stable owner/source identity selecting the current recording, with saved public sport and separate user edits/resolved place. It is not a sample, lap or processing attempt.

A source SHA identifies bytes, not a real-world activity. Different exports of the same ride can have different hashes. Keep explicit source relationships and selection; automatic best-source replacement is not authorized. The [database identity section](../database.md#identity-versions-and-publication) explains current retry keys, version guards and filename-independent version publication.

## Workflow and API boundaries

`POST /api/uploads/activities` authenticates, validates the suffix/body limit, writes the original, then enqueues `upload.manual`. Its 202 response acknowledges retention/enqueue, not successful parsing. The current acknowledgement contains the original URI, not a completed stable activity ID or import-status resource.

`ManualUpload` awaits `ActivityImport`. Its concrete switch runs LoadFIT, LoadGPX or LoadTCX, followed by SaveActivity, then ResolveLocation. The [function-by-function diagram](../activity-data-lineage.md#current-import-path) owns this flow; no second orchestration framework or parser registry is needed.

Each Load attempt validates/reads the retained original, decodes once, then publishes complete normalized rows. A transient failure/retry can read/decode again. SaveActivity reads the small completed header and selects it; it does not reparse or copy the observations. ResolveLocation makes at most three attempts, each with a 30-second timeout. Its final failure is logged without invalidating the saved activity.

`GET /api/activities` and `GET /api/activities/{id}` require the authenticated owner and return `Cache-Control: no-store`. Another owner's activity is indistinguishable from a missing activity. List pagination uses recorded start and activity ID, with untimed activities last. The list/detail responses contain summaries and stable IDs, not original URIs or full recordings. The browser uses generated OpenAPI React Query hooks. Reads neither geocode nor trigger repairs.

## Bulk archives

The browser uses the tus protocol through the embedded Go tusd server. `POST /api/uploads/archives/tus` creates a transfer from filename/provider metadata and a declared size up to 8 GiB. `PATCH /api/uploads/archives/tus/{id}` streams bytes at the saved byte offset; `HEAD` reads the current offset after a network failure or API restart. Every request uses the existing bearer/owner middleware. The server assigns an owner-prefixed UUID and rejects access by another owner.

The official `tus-js-client` sends 8 MiB chunks, retries network failures and stores the transfer URL in browser storage. Selecting the same file/provider again resumes it after a page reload. Fingerprints include the owner, provider, endpoint, filename, size and modification time. The upload screen shows progress and supports pause/resume. Source SHA-256 is still computed from the complete retained bytes.

Move currently uses file-backed object storage. tusd's file store and file locks persist partial bytes and metadata under `UPLOAD_DIRECTORY/tus` on the existing durable upload volume, outside build/scratch storage. The whole request is never read into a byte slice. After tus finishes, `POST /api/uploads/archives/tus/{id}/complete` locks the completed transfer and streams its reader through `Service.UploadArchive → bucket.WriteArchive` to hash/publish the immutable ZIP and enqueue `upload.bulk`. A 202 acknowledges retention/enqueue, not parsing. No volatile completion callback is needed: the browser can retry completion if retention/enqueue or its response fails.

Only after that acknowledgement does the browser send tus `DELETE` and remove its saved transfer URL. Cleanup removes partial-transfer files, not the retained source. A failed cleanup leaves resumable staging available for a later cleanup attempt; abandoned/expired transfer cleanup remains explicit follow-up work. Supporting a remote bucket later requires choosing tusd's matching object-store backend rather than silently putting partial uploads in disposable local scratch. The browser's upload page supports a full export or a Garmin `UploadedFiles_*.zip` part. `GET /api/uploads/archives/{id}` reads native Temporal status/results; `POST /api/uploads/archives/{id}/retry` explicitly reprocesses the owner's retained ZIP from the beginning, including after a completed import. Status responses never expose storage references.

The resource/workflow identity includes provider, source SHA and current parser/schema versions. Repeated uploads reuse a running/completed version; the explicit reprocess action starts a new run for any closed execution. A running execution is reused. Automatic recovery continues the current execution and restores extraction heartbeat details; it does not call the reprocess endpoint. Status and completed counts are available while Temporal retains history; an expired history becomes `retained` and the ZIP can still be retried. This slice has no permanent import-history table, list endpoint or live per-file progress stream. Keep the status URL. Per-file outcomes and their report index remain immutable objects; Temporal carries only bounded descriptors, counts and at most 20 error previews.

| Decision | Owning function | Rule |
| --- | --- | --- |
| ZIP extraction | `archive.Extractor.Extract`, `builder.index`, `nested` | At most 100,000 ZIP entries, 20,000 candidate activities, 512 MiB per nested Garmin part, 50 MiB per decompressed original, 16 MiB CSV and 32 MiB output artifact. Reject unsafe/duplicate paths and unrelated provider layouts. Scratch files live on worker temporary storage and are removed on close. |
| Strava relation | `builder.stravaRow` | Match CSV Filename exactly within the export; never equate filename stem with Activity ID. Retain the uncompressed original and an immutable scalar metadata object containing provider ID, archive/source hashes and observed totals. Missing/unsupported originals are individual failures. |
| Strava units | `stravaColumns` | Use the SI metric block after Filename, not duplicated display columns before it. Invalid/nonfinite/negative optional values remain absent. |
| Garmin file selection | `builder.garminEntries`, `fit.IsActivity` | Read FIT FileId to skip monitoring/settings/etc. Import native FIT/TCX/GPX without associating summary JSON by start time. Retaining the full ZIP preserves unmatched JSON for later work. |
| Metadata precedence | `recording.Enrich` | Apply explicitly linked Strava title/type through the one shared sport mapping; retain independent native context. Native totals/timing remain intact; moving time may fill a missing activity metric. User edits remain separate and win on reads. Route-only input never gains timing. |
| Publication/reimport | `recordings.identify`, `publish` | Schema 3+ keys a recording by owner/source SHA/parser/schema. First completed snapshot wins for that version, including metadata; overlapping archives cannot duplicate its sample set or overwrite an existing same-version selection. New versions can reprocess. Different bytes are not automatically merged. |
| Workflow size/failures | `workflows.ExtractActivities` | Process up to 50 descriptors sequentially, publish a report page and continue-as-new. Native Activity retries handle transient I/O. Invalid files fail individually; successful activities remain. More than 2% of candidate activities failing makes the archive fail; exactly 2% is allowed. Health/settings files are excluded from this denominator. |

Garmin edits, Strava metadata-only activities, multi-session FIT and app-upload JSON remain limitations. The archive screen reports individual failures rather than manufacturing samples or silently discarding unsupported activities. Existing GPS/elevation/timing defects remain explicit follow-up work; bulk import does not clean source observations.

### Interruption and recovery

The extraction Activity uses `HasHeartbeatDetails` / `GetHeartbeatDetails` before `Extractor.Resume`. Its versioned checkpoint binds owner, archive SHA and provider to the next sorted Garmin part/entry or Strava CSV row. It carries completed manifest-page references, counts and at most 49 pending descriptors whose original/metadata objects are already published. Fifty descriptors form an immutable manifest page. Bytes and normalized observations are absent from heartbeat details.

Advance the checkpoint only after an entry's retained output or explicit failure outcome is complete. Record that checkpoint after each entry; every 10 seconds, repeat the same latest details during slower I/O. A 30-second heartbeat timeout makes extraction retry on worker loss. Bounded manifest/report Activities use ordinary five-minute timeouts and do not falsely expire for missing heartbeats.

On retry, reopen/verify the source ZIP and, when needed, the current compressed part. Skip completed parts and entries; a Strava CSV may be reread to its row offset without re-extracting earlier originals. Completed import children and stage Activities recover from Temporal history. Continue-as-new carries the settled import offset, counts and report references; it does not start extraction over.

The SDK throttles heartbeat delivery, so a crash can lose the newest local checkpoint. Repeating work since the last delivered heartbeat is safe: original/metadata/page objects are content-addressed, outcome indexes/counts come from that restored checkpoint, and saved recording keys prevent duplicate activities. This is at-least-once recovery, not a promise that the very last in-flight entry never repeats. See [Temporal heartbeat behavior](https://docs.temporal.io/develop/go/activities/timeouts).

**Reprocess retained ZIP** is an explicit full pass independent of automatic recovery. It can run after success/failure/cancellation or history expiry. Same-version recording publications remain immutable and are reused; changed parsing rules still require a newer parser/schema version. Checkpoint descriptor pages are small retry inputs, not copies of recording samples; their retirement belongs with retained import-artifact cleanup.

## Where decisions are made

The table identifies the owning code and current policy. Open correctness problems remain listed in [TODO](../TODO.md#next-code-slice) and the dated [history findings](../reviews/activity-history-import.md); a documented policy is not a claim that those cases are fixed.

| Decision | Owning code | Current rule |
| --- | --- | --- |
| Format routing versus content validation | [ActivityImport](../../workers/ingestion/workflows/activity.go), [FIT](../../internal/recording/fit/decode.go), [GPX](../../internal/recording/gpx/decode.go), [TCX](../../internal/recording/tcx/decode.go) | Extension chooses one adapter. Actual FIT/XML structure must match; do not try every decoder or use MIME as authority. |
| Original integrity and ownership | [ReadRawActivity](../../internal/storage/bucket/read.go) | Restrict bucket/key/owner; bound the read; verify original size/hash before decoding. |
| Sport, recording context and assistance | [Recording.SetType](../../internal/activity/sport.go) | Resolve once from declared fields and save the Move value. Generic ride does not become road/MTB by guessing. GPS does not establish outdoor context; unknown stays unknown. Reads use saved `activities.sport`. |
| Title | [title](../../internal/recording/summary.go), [saved](../../internal/storage/activities/repository.go) | User edit wins; otherwise embedded supported name, retained filename stem, then sport/date. FIT sport-profile names and TCX IDs are not activity titles. An explicitly linked Strava archive name precedes the embedded/native fallback. Garmin summary names are not attached. |
| Start/end | Adapter summary construction and [fillRecordedTimes](../../internal/recording/summary.go) | Supplied recorded values, otherwise first/last valid samples. UTC instants plus supplied offset metadata. Never upload time or GPX document creation time. Current FIT end validation has a known defect. |
| Missing timing | [GPX kind handling](../../internal/recording/gpx/decode.go), [Finish](../../internal/recording/summary.go) | Route-only or untimed input remains untimed. A basic detail can show timing unavailable. Do not manufacture a timed effort. |
| Totals and missing metrics | FIT/TCX summary builders and [deriveMetrics](../../internal/recording/summary.go) | Retain supplied totals; fill missing distance from cumulative increments/coordinate steps and elevation from positive/negative deltas, skipping explicit breaks. Source/derivation labels accompany metrics. No GPS/elevation quality filter exists yet. |
| Elapsed, timer and moving | [Metrics](../../internal/activity/recording.go), TCX summary builder | Different fields. TCX lap TotalTimeSeconds is timer duration; sample span supplies missing elapsed. Moving stays null when absent from both the native recording and explicitly linked Strava metadata. Missing recorded speed is not currently derived from GPS/time. |
| Coordinate validity and continuity | [Coordinate](../../internal/recording/summary.go), format break handling, [writeSamples](../../internal/storage/recordings/samples.go) | Finite/in-bounds coordinate pair or null. Preserve the observation and other sensors. Explicit breaks/missing GPS split geometry; large jumps and long time gaps currently do not. |
| Place selection | [ResolveLocation](../../workers/ingestion/activities.go), [Geocoder.Reverse](../../internal/location/geocoder.go), `saved` | User edit, meaningful source place, then saved nearest-city label. Worker skips an existing place and known indoor/virtual/GPS-free data. Caller supplies dataset provenance to persistence. The first coordinate has no quality screen yet. |
| Complete publication and current selection | [Publish](../../internal/storage/recordings/repository.go), [Save](../../internal/storage/activities/repository.go) | Commit header/children/geometry together, then select a verified completed recording. Preserve user edits; reject stale selection/enrichment updates. |
| Serving and projections | Repository [List](../../internal/storage/activities/list.go)/[Get](../../internal/storage/activities/repository.go), future named stages | Basic reads use saved fields. Display sampling and downstream derivation are separate outputs, never replacements for full supported observations. |

Place lookup is an offline nearest-populated-place label, not a street address or administrative-boundary determination. The [dataset documentation](../../internal/location/data/README.md) owns attribution, source hashes and upgrade/provenance requirements.

## Validation and preserved information

XML adapters validate root/namespace/version and bounded structure; they reject DTD/directives, excessive nesting, malformed/truncated documents and multiple independent activities/tracks/routes. FIT validates CRCs and rejects chained files, non-activity file types and multiple sessions. An unavailable optional Activity.NumSessions counter is allowed when exactly one actual session exists; supplied conflicting counts remain invalid. Some legacy field-width diagnostics still require an explicit compatibility decision.

At most 1,000,000 samples are accepted. Missing times, coordinates, sensors and metrics stay null, rather than becoming zero or upload time. Repeated timestamps/coordinates remain separate ordered observations. Only supported normalized fields are modeled; unmodeled FIT messages/XML extension values remain recoverable from the original. GPS-free and valid session-only FIT inputs can still save a summary with empty geometry.

No sample downsampling or quality correction is implemented. Summing raw altitude deltas can inflate GPX ascent; trusting source cumulative distance can preserve GPS-related distance errors. Preserving recorded totals is not the same as establishing their quality.

## Retry, reprocessing and invalidation

Invalid content/reference errors are explicitly non-retryable. Native Temporal retries handle transient storage/database failures. Original retention precedes enqueue; complete recording publication precedes activity selection. A retry with identical inputs reuses stable keys. The version-based publication identity and selection metadata copies are documented in the [database reference](../database.md#duplication-and-retention).

Reprocessing can run the same named stages from retained originals with newer parser/schema versions. The selection guard compares parser version first, then schema version when parser versions match. Older/identical versions do not replace the current selection. Location updates must match the exact selected recording reference.

Future derivations receive activity/recording IDs and input versions, not sample arrays. They need domain-specific stable keys, transactions and newer-output guards. Empty route/sensor output is valid where input is unavailable. Delete/reclassification must remove or rebuild affected efforts, heatmap contributions and aggregate history. Public edit/delete/reprocess operations, retention cleanup and those downstream invalidations are still unfinished.

No generic ledger, user-wide lock, polling coordinator or read-triggered repair is required. Add each concrete stage and its saved output when its consumer is implemented.

## Open decisions before expansion

The [unfinished-work list](../TODO.md) sets priority. The unresolved contracts are:

- GPS continuity: accepted edge quality, time-gap boundaries, handling of conflicting recorded speed/distance and treatment of unknown context in geographic outputs.
- Elevation: initialization/outlier/noise rules and presentation of recorded versus corrected/derived totals. Preserve raw supported values and provenance; do not silently overwrite them.
- Sources and versions: one authoritative source descriptor, selection metadata consolidation and retention of superseded outputs.
- Archives: explicit original-to-provider-ID relations, export-specific units, source overlap and precedence when provider summaries conflict with native files or user edits.
- History shapes: multisession identity, legacy FIT compatibility, Strava app-upload JSON and metadata-only activities without original files.
- Display/analysis: measured geometry tolerances, chart budgets and cache/projection versions. The lineage's example budgets are proposals, not implemented guarantees.
