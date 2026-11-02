# Activity ingestion

## Delivery series

This branch contains step 1 of three stacked PRs. The full data flow below describes the completed stack; later-step functions and serving behavior are not present in an earlier step. Source links for later steps point at the delivery branch.

| Step | Branch | Added here |
| --- | --- | --- |
| 1 | `feat/activity-summary-delivery` | Recording types, central sport mapping, FIT/GPX/TCX decoders and fixtures. |
| 2 | `feat/activity-recording-storage` | Typed PostgreSQL/PostGIS publication, activity selection and repository reads. |
| 3 | `feat/activity-delivery` | Temporal wiring, offline place lookup, authorized API/UI and mocked workflow/API coverage. |

Only the complete third step makes manual uploads available as saved activities. No step deploys or merges the others.

## Terms and scope

| Term | Contract |
| --- | --- |
| Import | [Owner UUID, retained RawActivity URI, original SHA-256 and optional filename](../../internal/activity/import.go). Bytes and sample arrays never enter Temporal history. |
| RawActivity | Exact original bytes retained at `<user>/<sha[:2]>/<sha>.<extension>`. Filenames are inert metadata, independent of the object key. Originals remain available for reprocessing. |
| Normalized recording | [Versioned typed recording](../../internal/activity/recording.go): source identity, compact summary, full ordered sample/lap/event rows, breaks and indexed PostGIS route parts. Each completed recording has its own UUID/hash. |
| Activity | A stable owner/source identity and typed [saved summary](https://github.com/ericbutera/move/blob/feat/activity-delivery/docs/database.md) in PostgreSQL/PostGIS. Immutable original references are separate from selected recording IDs, recorded time and place. |
| Unimplemented | Strava JSON loading, bulk extraction, provider acquisition/account operations and downstream projections remain explicit non-retryable TODO operations. |

The [lineage design](../activity-data-lineage.md) owns downstream delivery direction. This specification describes the complete first-delivery stack; the table above identifies what this branch adds. [Regression map](../testing/activity-summary.md) links its fixtures and saved-data/read proof.

## Manual upload and workflow

HTTP authenticates, enforces the supported suffix and 50 MiB limit, retains the original and enqueues `upload.manual`. It returns 202 without parsing. `ManualUpload` awaits `ActivityImport`; its concrete extension switch remains the format dispatch. There is no generic handler registry or second orchestration framework.

```mermaid
flowchart TD
    U["Authenticated upload"] --> R["Retain RawActivity + filename"]
    R --> M["ManualUpload"]
    M --> I["ActivityImport: concrete extension switch"]
    I --> FIT["LoadFIT"]
    I --> GPX["LoadGPX"]
    I --> TCX["LoadTCX"]
    I -.-> JSON["Strava LoadJSON: unimplemented"]
    FIT --> N[("PostgreSQL typed recording + summary + PostGIS route parts")]
    GPX --> N
    TCX --> N
    N --> S["SaveActivity: PostgreSQL summary"]
    S --> L["ResolveLocation: offline GeoNames label"]
    S --> A["Owner-scoped list/basic detail"]
    L --> A
```

Each Load Activity reads and decodes once per attempt. XML roots/namespaces must match the selected format; DTDs, excessive nesting, malformed/truncated data and multiple independent recordings are rejected. FIT decoding uses the pinned Go decoder with CRC checking, rejects courses/workouts, chained files and multiple sessions, and retains pause events. All adapters preserve sample order, missing sensors and explicit recording breaks. There is a one-million-sample limit; invalid content is non-retryable. Storage/database failures use native Temporal retries.

A complete recording transaction commits before `SaveActivity` commits its reference. The original hash identifies source bytes; the normalized hash identifies the deterministic typed header and ordered rows. Upserts preserve the stable activity UUID, source metadata and user edits; a late older parser cannot overwrite a newer result. Location updates also require the selected recording UUID/hash/version. Reprocessing follows the same stages from retained originals. No automatic source-quality replacement is included.

## Summary policies

- Title: separate user edit, otherwise embedded track/activity name, retained filename stem, then sport/date. FIT sport-profile names and TCX IDs are not user-facing activity titles.
- Time: recorded session/activity times, otherwise first/last valid samples. Store UTC instants and the supplied offset separately. Upload time and GPX document creation time never supply activity timing. Route-only GPX remains untimed and the detail screen says timing is unavailable.
- Place: separate user edit, meaningful source place metadata when present, otherwise the worker's offline nearest-city lookup using Bike's embedded GeoNames snapshot. The supported FIT/GPX/TCX standard fields do not guarantee source place labels. Known indoor/virtual and GPS-free recordings remain null. Source and dataset provenance are saved. Coordinates alone never establish outdoor recording context.
- Metrics: preserve valid session totals. TCX lap `TotalTimeSeconds` is timer duration; elapsed time derives from recorded start/end. Moving time stays missing unless supplied. Missing distance/elevation derive from ordered samples without crossing breaks, using explicitly versioned rules. Values use SI units; unavailable sensors and metrics remain null.

`ResolveLocation` runs separately after saving, with bounded retries. An enrichment failure does not invalidate the saved summary. It performs no HTTP calls or runtime dataset downloads. Dataset attribution and version live beside the [embedded city data](https://github.com/ericbutera/move/blob/feat/activity-delivery/internal/location/data/README.md).

## Classification

The [sport mapping](../../internal/activity/sport.go) owns the shared FIT/GPX/TCX and provider vocabulary rules. Native loaders retain raw type fields in the recording, then save the normalized sport, independent indoor/virtual/outdoor context and electric assistance in the summary. Generic Biking/Ride is saved as ride with unknown discipline. The API and screens use the saved activity sport. Provider sport_type takes priority when supplied; Strava JSON loading and archive metadata attachment remain unimplemented.

## Readers and ownership

`GET /api/activities` returns narrow compact summaries with recorded-start/ID keyset pagination, untimed activities last. `GET /api/activities/{id}` returns a basic summary. Both require the authenticated Move owner and return `Cache-Control: no-store`; another owner's activity is indistinguishable from a missing activity. Object URIs and full recordings are not browser responses.

The UI uses generated OpenAPI React Query hooks for `/activities` and `/activities/{id}`. Saved-summary reads do not parse files, call the geocoder or trigger repairs. Map/chart/lap projections, efforts, heatmaps and training screens remain future slices.

## Code links

- Upload: [service](https://github.com/ericbutera/move/blob/feat/activity-delivery/internal/uploads/service.go), [bucket](https://github.com/ericbutera/move/blob/feat/activity-delivery/internal/storage/bucket/raw_activity.go), [supported types](https://github.com/ericbutera/move/blob/feat/activity-delivery/internal/uploads/file_types.go).
- DAG and Activities: [workflow](https://github.com/ericbutera/move/blob/feat/activity-delivery/workers/ingestion/workflows/activity.go), [worker steps](https://github.com/ericbutera/move/blob/feat/activity-delivery/workers/ingestion/activities.go), [registration](https://github.com/ericbutera/move/blob/feat/activity-delivery/workers/ingestion/registration.go).
- Decoders: [FIT](../../internal/recording/fit/decode.go), [GPX](../../internal/recording/gpx/decode.go), [TCX](../../internal/recording/tcx/decode.go), [summary rules](../../internal/recording/summary.go).
- Outputs/persistence: [recording publication](https://github.com/ericbutera/move/blob/feat/activity-delivery/internal/storage/recordings/repository.go), [repository](https://github.com/ericbutera/move/blob/feat/activity-delivery/internal/storage/activities/repository.go), [schema](https://github.com/ericbutera/move/blob/feat/activity-delivery/internal/storage/ent/schema/activity.go).
- Reads: [API routes](https://github.com/ericbutera/move/blob/feat/activity-delivery/internal/api/routes/activities.go), [list](https://github.com/ericbutera/move/blob/feat/activity-delivery/ui/components/activities/ActivityList.tsx), [detail](https://github.com/ericbutera/move/blob/feat/activity-delivery/ui/components/activities/ActivityDetail.tsx).

## Deferred intake

Garmin/Strava bulk archive workflows remain registered, but upload entrypoints and `ExtractActivities` are unimplemented. Large exports must stream to object storage rather than buffering an archive in memory. Strava's integration service owns OAuth, tokens, provider acquisition and quotas; its JSON loader and account workflow operations remain unimplemented in Move. These boundaries are separate from the working manual FIT/GPX/TCX path.

The [storage design](https://github.com/ericbutera/move/blob/feat/activity-delivery/docs/specs/activity-storage.md) shows the implemented typed PostgreSQL/PostGIS layout, query boundaries, examples and earlier size comparisons. Production extension provisioning and release remain separate.
