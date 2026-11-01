# Activity intake

- Move owns retained originals, duplicate detection and saved activities across intake modes. [Delivery status](../TODO.md) · [Manual uploads](one-off-uploads.md) · [Upload operation](../imports.md).

## Supported sources

- Manual uploads of individual GPX, FIT or TCX activity files.
- Garmin and Strava bulk export archives; archive importing remains planned.
- Activity deliveries from the Strava integration.
- Reject other input formats and unknown archive providers. Archives use a separate entrypoint from single-file uploads.

## Activity vocabulary

- ActivityFile is the immutable input: an uploaded FIT/TCX/GPX file or Strava activity JSON. The same term applies to manual uploads, Garmin/Strava archives and live Strava imports.
- An import parses an ActivityFile into a ParsedActivity (title, timing, locality and activity type), then saves an Activity, or records why that activity was ignored. Activity is the canonical saved result used by downstream consumers.
- A Strava activity delivery announces an activity available for import. Its receipt acknowledges accepted work; it is not an Activity or an import result. Provider webhook events remain owned by strava-integration.

## Implemented manual flow

```mermaid
flowchart TD
    Upload["Signed-in user uploads an activity"] --> Retain["Keep the immutable original"]
    Retain --> Read["Parse the ActivityFile"]
    Read -->|Invalid| Failed["Save the failed activity import result; delete failed file bytes"]
    Read --> Duplicate{"Matching saved activity for this user?"}
    Duplicate -->|Yes| Ignore["Ignore this upload; show the existing activity"]
    Duplicate -->|No| Save["Save the new activity"]
    Save --> List["Show the activity in the user's list"]
    Ignore -.-> Delete["Planned: erase the activity and all retained data"]
    List -.-> Delete
    Delete -.-> Upload
```

## Shared rules

- Isolate every user's originals and saved data. Identical bytes reuse the first retained original for that user, including its filename and location. Retrying an interrupted ActivityFile save must recover the same original. Keep each activity’s recorded date in its saved fields.
- Publish title, UTC start time, city/state and canonical activity type. Preserve supplied timezone and raw type; never guess missing timing or classification. Samples and screen projections are separate slices.
- Use activity-scoped XML fields: GPX track title/type and timed trackpoints, or TCX activity identity/sport and lap/trackpoint timing. Extensions cannot replace activity metadata. Every TCX lap needs its own timezone-qualified start.
- Detect duplicates from identical ActivityFile bytes or compatible overlapping activity intervals within the same user. Ignore duplicates with matching activities and reasons. There is no override, quality selection or automatic replacement.
- Check duplicates against already saved activities. Save the Activity and activity import result together without serializing unrelated imports for the user. A processing retry returns its saved activity import result.
- [Planned activity erasure](activity-erasure.md) permanently removes the activity, originals and linked processing data. Reprocessing after deletion requires a fresh upload; erased ActivityFiles and activity import results cannot be reused.
- After processing fails, keep its activity import result and error, but delete the failed file bytes. Keep a shared original only while another processing or successful import needs it. A new manual attempt requires a fresh upload.
- Every accepted submission has one attempt identity. Required processing must finish before reporting import success; viewing progress cannot start or repair processing.
- User-scoped APIs read saved activities with bounded pagination. New screen data requires its own saved producers.

## Strava activity imports

- Import newly created Strava activities through authenticated deliveries from strava-integration, which owns provider acquisition. Keep the immutable original as an ActivityFile and use the shared activity import rules and saved activity list.
- Require the confirmed application/user/connection binding before submitting new work. Accepted processing trusts that decision and the integration’s ActivityFile descriptor; do not recheck the connection or recompute its checksum. Import only application/json activity data up to 4 MiB; reject larger data before accepting an activity delivery. Never fetch directly from Strava.
- Accept a new activity delivery only after its processing workflow starts. Acceptance means queued processing; only the shared importer can report imported or ignored.
- Redelivery of the same delivery returns its original acknowledgment, without starting more work or requiring a current connection. Reject changed content under an existing delivery identity. New unsupported deliveries remain rejected.
- Validate activity content against its format; filenames and declared media types alone cannot establish valid activity data.
- Import manual activities without GPS or streams when their activity data has valid timing. Ignore existing activities using the shared duplicate rules; this slice does not overwrite their saved fields.
- Historical backfill, deletion and provider deauthorization processing remain unavailable. User-initiated account disconnect remains supported separately.

## Implemented Strava activity import flow

```mermaid
flowchart TD
    Delivered["Strava-integration reports an activity change"] --> Saved{"Saved acknowledgment for this activity delivery?"}
    Saved -->|Same content| Replay["Return the original acknowledgment"]
    Saved -->|Changed content| Collision["Reject the reused delivery identity"]
    Saved -->|No| Eligible{"Readable JSON within the size limit and current user connection?"}
    Eligible -->|No| Reject["Reject unsupported or stale message"]
    Eligible -->|Yes| Retain["Keep the user's immutable ActivityFile"]
    Retain --> Parse["Parse the ActivityFile"]
    Parse --> Duplicate{"Matching saved activity for this user?"}
    Duplicate -->|Yes| Ignore["Ignore; show the existing activity"]
    Duplicate -->|No| Save["Save to the user's activity list"]
    Parse -->|Invalid| Failed["Save the failed activity import result; delete failed file bytes"]
```

## Planned bulk flows

- Garmin/Strava bulk archives remain separate from live Strava imports. All use the shared duplicate rules.
- Recognize archive provider content/layout; reject unknown or ambiguous archives. Inventory activities before processing, keep per-activity activity import results and resume completed work.
- Stop above 2% unprocessable activities; exactly 2% is allowed. Keep successful imports and their originals when the batch fails; delete failed files. Report per-activity failures and failure metrics without logging source contents.
- Standalone strava-integration owns provider authorization, credentials and acquisition. Move validates the confirmed app/user/link/generation before consuming a activity delivery. Receipt acceptance alone does not mean the activity was imported.
- Planned provider updates preserve omitted fields. Provider deletion/disconnect cannot remove independent manual or archive originals.
