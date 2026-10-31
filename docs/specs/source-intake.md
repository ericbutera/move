# Activity intake

- Move owns retained originals, duplicate detection and saved activities across intake modes. [Delivery status](../TODO.md) · [Manual uploads](one-off-uploads.md) · [Upload operation](../imports.md).

## Implemented manual flow

```mermaid
flowchart TD
    Upload["Signed-in user uploads an activity"] --> Retain["Keep the immutable original"]
    Retain --> Read["Read activity metadata"]
    Read --> Duplicate{"Matching saved activity for this user?"}
    Duplicate -->|Yes| Ignore["Ignore this upload; show the existing activity"]
    Duplicate -->|No| Save["Save the new activity"]
    Save --> List["Show the activity in the user's list"]
    Ignore -.-> Delete["Planned: erase the activity and all retained data"]
    List -.-> Delete
    Delete -.-> Upload
```

## Shared rules

- Isolate every user's originals and saved data. Identical bytes reuse the first retained original for that user, including its filename and location. Retrying an interrupted retention must recover the same original. Keep each activity’s recorded date in its saved metadata.
- Publish title, UTC start time, city/state and canonical activity type. Preserve supplied timezone and raw type; never guess missing timing or classification. Samples and screen projections are separate slices.
- Use activity-scoped XML fields: GPX track title/type and timed trackpoints, or TCX activity identity/sport and lap/trackpoint timing. Extensions cannot replace activity metadata. Every TCX lap needs its own timezone-qualified start.
- Detect duplicates from identical source bytes or compatible overlapping activity intervals within the same user. Ignore duplicates with matching activities and reasons. There is no override, quality selection or automatic replacement.
- Check duplicates and save atomically so concurrent uploads cannot create two copies. A processing retry returns its saved attempt outcome.
- [Planned activity erasure](activity-erasure.md) permanently removes the activity, originals and linked processing data. Reprocessing after deletion requires a fresh upload; erased sources and outcomes cannot be reused.
- Every accepted submission has one attempt identity. Required processing must finish before reporting import success; viewing progress cannot start or repair processing.
- User-scoped APIs read saved metadata with bounded pagination. New screen data requires its own saved producers.

## Planned provider and bulk flows

- Garmin/Strava bulk archives and live Strava activity imports remain separate changes. All use these duplicate rules.
- Recognize archive provider content/layout; reject unknown or ambiguous archives. Inventory activities before processing, keep per-activity outcomes and resume completed work.
- Stop above 2% unprocessable activities; exactly 2% is allowed. Keep successful imports and retained originals when the batch fails. Report per-activity failures and failure metrics without logging source contents.
- Standalone strava-integration owns provider authorization, credentials and acquisition. Move validates the confirmed app/user/link/generation before consuming a delivery. Receipt acceptance alone does not mean the activity was imported.
- Planned provider updates preserve omitted fields. Provider deletion/disconnect cannot remove independent manual or archive originals.
