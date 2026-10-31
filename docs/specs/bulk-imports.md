# Bulk activity imports

- Signed-in users select Garmin or Strava and transfer one export archive up to 2 GiB. Bulk importing has its own screen, saved jobs and resumable transfer, independent of single-activity uploads.
- Verify the selected provider from archive contents, regardless of filename. Reject unknown, mixed or ambiguous layouts; never fall back to a single-activity import.
- Garmin exports contain activity files or nested ZIPs under the observed DI_CONNECT uploaded-files directories. Strava exports contain one activities.csv index with Activity ID and Filename columns; its rows identify activities, including missing files. Ignore unrelated export files.
- Import FIT, TCX and GPX activities, including gzip-compressed files. Strava phone activity JSON uses its supplied metadata and canonical Strava activity-type mapping. Never invent missing time or sport.
- Inventory all activities before importing any of them. Retain the archive and extracted originals; bound archive expansion and per-activity size.
- Show the provider, saved inventory/processing progress, per-activity results and useful errors. Keep all data private to its owner; reading progress never starts work.
- Send every activity through the normal activity-import flow and await its committed result. Preserve the existing duplicate policy; bulk import never replaces or automatically approves another activity.
- Resume interrupted transfers by selecting the same archive. Explicit processing retries resume saved scan/item offsets and reuse successful decisions, including when publication succeeded before progress was saved.
- Stop scheduling when unprocessable activities exceed 2% of the complete inventory; exactly 2% is allowed. Preserve successful imports and failed item results. Infrastructure failures stop the job without counting the current activity as unprocessable.
- Reject a retry while a previous execution is still open or closing, without overwriting saved status. Keep provider selection and item identity stable across retries.

## Implemented flow

```mermaid
flowchart TD
    Select[Select Garmin or Strava] --> Transfer[Resume archive transfer]
    Transfer --> Inspect[Verify provider and complete inventory]
    Inspect -->|Garmin| Garmin[Garmin activity entries]
    Inspect -->|Strava| Strava[Strava indexed activities]
    Inspect -->|Unknown or mixed| Reject[Reject archive]
    Garmin --> Import[Normal activity import and duplicate decision]
    Strava --> Import
    Import --> Save[Save item result and next offset]
    Save --> Limit{More than 2% unprocessable?}
    Limit -->|Yes| Stop[Stop and retain successful imports]
    Limit -->|No, more entries| Import
    Limit -->|No, finished| Complete[Save completed result]
```
