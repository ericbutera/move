# Activity intake

- Move owns activity import and publication. Strava-side behavior is defined in [strava-integration](https://github.com/ericbutera/strava-integration/blob/main/docs/specs/gateway.md); consume its [delivery contract](../../contracts/strava/gateway/v1/README.md).
- Implemented: manual FIT/TCX/GPX metadata imports. Archive adapters, connect/backfill and gateway-driven activity changes remain planned. The disabled-by-default Strava receiver currently saves a receipt and returns `DEFERRED` after durable handoff.

## Target flow

```mermaid
flowchart TD
    Upload["Manual file upload<br/>Server reserves durable processing before accepting bytes"] --> Kind{"File kind?"}
    Kind -->|FIT / TCX / GPX| Import["Move activity.import<br/>Activity metadata candidate"]
    Kind -->|Garmin / Strava archive| Archive["Bounded per-activity candidates"]
    Kind -->|Unknown / ambiguous| Invalid["Reject unsupported input"]
    Archive --> Import
    Strava["Strava connect / changes"] --> Gateway["strava-integration"]
    Gateway --> Change{"Typed change"}
    Change -->|Upsert / initial import| Import
    Change -->|Delete| Delete["Remove Strava source association"]
    Change -->|Disconnect| Disconnect["Fence integration writes"]
    Import --> Duplicate{"Duplicate match for this owner?"}
    Duplicate -->|No match or explicit permission| Save["Save activity metadata"]
    Duplicate -->|Likely / uncertain without permission| Reject["Reject with matching activities and reason"]
    Reject -->|User resubmits with allow_duplicates| Import
    Save --> Read["Owner-scoped API and screens"]
```

## Move's contract

- Retain immutable originals on persistent storage; PostgreSQL stores source identity/hash, import timing and decisions. Publish only title, UTC start time, text city/state and canonical activity type. Decoded coordinates, sensor series and screen projections are outside this slice.
- Resolve locality from transient recording coordinates; GPS-free activities may have no location. Preserve supplied timezone and raw type; never guess missing timing or classification. Reuse [activity-type mappings](activity-types.md).
- Authenticate the owner before accepting uploads or gateway work. Gateway deliveries must match the established app/owner/link/connection generation; incoming messages cannot establish that binding. Saved receipts preserve immutable delivery identity across retries; `DEFERRED` confirms handoff only.
- Use native Temporal workflows with compact owner/source references and stable command identities. Await required results; original bytes and credentials stay outside workflow history. Prepared direct-provider clients remain inactive in Move.
- Detect archives from their contents and layout; bound expansion and concurrent children. Report per-activity outcomes and retain successful items when another fails. Upload transport and limits live in the [manual import guide](../imports.md).
- Deduplicate within an owner using source identity/hash and compatible activity intervals. Filter history in SQL before applying bounded candidate limits; use the activity overlap window for partial recordings. Recheck atomically at publication so concurrent imports cannot both pass.
- Reject likely or uncertain duplicates with matching activities and understandable reasons. Normal submission accepts `allow_duplicates`, default false; it may be true initially or after rejection. Permission creates a separate activity without merging/replacing sources; retries reuse the saved decision.
- Future updates preserve omitted fields. Delete affects the Strava association; disconnect fences integration writes by generation. Independently uploaded/archive sources must survive either operation.
- APIs read saved, owner-scoped metadata with bounded pagination; GET does not parse sources or launch repair. Future screen data requires its own persisted producers.
