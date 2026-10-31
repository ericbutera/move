# Activity intake

- Move owns activity import and publication. Strava-side behavior is defined in [strava-integration](https://github.com/ericbutera/strava-integration/blob/main/docs/specs/gateway.md); consume its [delivery contract](../../contracts/strava/gateway/v1/README.md).
- This spec owns retention, import identity, duplicate policy and publication across intake modes. [Delivery status](../TODO.md) · [Upload transport](../imports.md) · [Browser behavior](one-off-uploads.md).

## Implemented manual recording flow

```mermaid
flowchart TD
    Create["Authenticated upload creation"] --> Reserve["Reserve recording.upload workflow<br/>before accepting bytes"]
    Reserve --> Wait["Worker waits for complete bytes<br/>then seals and retains the original"]
    Wait --> Import["Await shared activity.import child<br/>with owner/source/permission identity"]
    Import --> Extract["Verify retained size/hash<br/>Extract activity metadata"]
    Extract --> Transaction["Publication transaction<br/>Lock owner"]
    Transaction --> Existing{"Saved decision for this command?"}
    Existing -->|Yes| Result
    Existing -->|No| Duplicate{"Duplicate match without permission?"}
    Duplicate -->|Yes| Reject["Save rejection and matching activities"]
    Duplicate -->|No| Save["Save activity metadata and import decision"]
    Reject --> Result["Return committed result"]
    Save --> Result
    Result --> Poll["Status reads saved decision<br/>otherwise reads Temporal execution state"]
    Save --> Read["Saved activity API and activity list"]
```

- Acquisition/retention and publication are separate workflows on the import worker; every adapter must use the same publication rules. The Strava worker only acknowledges durable deferred delivery; it does not run the importer yet.

## Target flow (planned adapters shown with dashed arrows)

```mermaid
flowchart TD
    Upload["Manual file upload<br/>Server reserves durable processing before accepting bytes"] --> Kind{"File kind?"}
    Kind -->|FIT / TCX / GPX| Import["Move activity.import<br/>Activity metadata candidate"]
    Bulk["Separate bulk archive entrypoint<br/>Select Garmin or Strava"] --> Archive["Verify provider and inventory bounded per-activity candidates"]
    Kind -->|Unknown / ambiguous| Invalid["Reject unsupported input"]
    Archive --> Import
    Strava["Strava connect / changes"] -.-> Gateway["strava-integration"]
    Gateway -.-> Change{"Typed change"}
    Change -.->|Planned: upsert / initial import| Import
    Change -.->|Planned: delete| Delete["Remove Strava source association"]
    Change -.->|Planned: disconnect| Disconnect["Fence integration writes"]
    Import --> Duplicate{"Duplicate match for this owner?"}
    Duplicate -->|No match or explicit permission| Save["Save activity metadata"]
    Duplicate -->|Likely / uncertain without permission| Reject["Reject with matching activities and reason"]
    Reject -->|User resubmits with allow_duplicates| Import
    Save --> Read["Owner-scoped API and screens"]
```

## Move's contract

- Retain immutable originals on persistent storage; PostgreSQL stores source identity/hash, import timing and decisions. Publish only title, UTC start time, text city/state and canonical activity type. Decoded coordinates, sensor series and screen projections are outside this slice.
- XML metadata comes from the format’s activity paths and namespace: GPX track title/type and timed trackpoints, or TCX activity identity/sport and lap/trackpoint timing. Document metadata and extensions cannot replace activity metadata. Accept GPX 1.1 and TCX v2 namespaces plus namespace-free recordings; every TCX lap requires its own timezone-qualified StartTime, never a previous lap’s timing.
- Resolve locality from transient recording coordinates; GPS-free activities may have no location. Preserve supplied timezone and raw type; never guess missing timing or classification. Reuse [activity-type mappings](activity-types.md).
- Authenticate the owner before accepting uploads or gateway work. Gateway deliveries must match the established app/owner/link/connection generation; incoming messages cannot establish that binding. Saved receipts preserve immutable delivery identity across retries; `DEFERRED` confirms handoff only.
- Use native Temporal workflows with compact owner/source references and stable command identities. Await required results; original bytes and credentials stay outside workflow history. The gateway exclusively owns provider I/O; Move has no direct-provider acquisition or credential RPC.
- Detect archives from their contents and layout; bound expansion and concurrent children. Report per-activity outcomes and retain successful items when another fails. Upload transport and limits live in the [manual import guide](../imports.md).
- Deduplicate within an owner using source identity/hash and compatible activity intervals. Filter history in SQL before applying bounded candidate limits; use the activity overlap window for partial recordings. Recheck atomically at publication so concurrent imports cannot both pass.
- Reject likely or uncertain duplicates with matching activities and understandable reasons. Normal submission accepts `allow_duplicates`, default false; it may be true initially or after rejection. Permission creates a separate activity without merging/replacing sources; retries reuse the saved decision.
- Future updates preserve omitted fields. Delete affects the Strava association; disconnect fences integration writes by generation. Independently uploaded/archive sources must survive either operation.
- APIs read saved, owner-scoped metadata with bounded pagination; GET does not parse sources or launch repair. Future screen data requires its own persisted producers.

## Verification

- Synthetic recording fixtures cover activity-scoped XML fields, ignored extensions, multiple valid laps and rejection of ambiguous lap timing; preserve FIT/TCX/GPX metadata-only extraction and type mappings.
- Workflow/decision tests cover awaited publication and explicit duplicate permission; repository tests cover bounded owner-scoped candidates, saved retries and concurrent publication. Gateway delivery tests continue to return deferred results without acquisition or publication.

## Bulk imports

- [Bulk imports](bulk-imports.md) implements Garmin and Strava archives independently of the single-upload service. Recognize provider layout/content; reject unknown or ambiguous archives rather than treating arbitrary ZIP files as supported exports.
- Retain the original upload and owner-scoped per-activity outcomes for reprocessing. Inventory activity entries before processing to establish the failure-rate denominator; unrelated archive files are not activities.
- Stop scheduling work when unprocessable activities exceed 2% of the inventoried activity count; exactly 2% is allowed. Keep activities already imported, retain failures and mark the job failed. Retries reuse completed decisions instead of creating duplicates.
- Emit failure metrics and structured logs with job/workflow IDs and failure reasons; never include recording contents or credentials.
- All inputs use the existing duplicate policy. Quality comparison, source promotion and replacement are out of scope.
