# Bulk imports

- [Business rules](specs/bulk-imports.md) · [Shared activity import](specs/source-intake.md).
- Choose **Garmin Connect export** or **Strava account export** on `/bulk-imports`. Transfer can resume; after the bytes arrive, the browser requests processing. History also offers an explicit start/retry if that request was interrupted.
- Provider selection chooses a dedicated DAG. Contents must match that provider; filenames never choose a processing path.

## Implemented DAGs

```mermaid
flowchart TD
    Garmin[bulk.garmin.import.v1] --> GInventory[Garmin uploaded-files inventory]
    Strava[bulk.strava.import.v1] --> SInventory[Strava CSV-indexed inventory]
    GInventory --> Commit[Commit the complete ordered inventory]
    SInventory --> Commit
    Commit --> Page[Read the next saved pending items]
    Page --> GSource[Provider-specific source retention]
    GSource --> Native[Await activity.import on move-activity-import]
    Native --> Decision[Commit result and next offset together]
    Decision -->|More than 2% unprocessable| Stop[Fail job; retain successful imports]
    Decision -->|More pending items| Page
    Decision -->|Finished| Complete[Complete job]
    Decision -->|128 items in this run| Continue[Continue as new with the same attempt ID]
    Continue --> Page
```

- `workers/bulk/workflows/{garmin,strava}.go` declares each provider's inventory and retention Activities. Their shared DAG handles ordered publication, checkpoint commits, the failure limit and continuation.
- Inventories use stable archive-member/CSV-row order and stable item IDs. Saved batches advance their scan offset in the same transaction as item insertion. Item decisions and the next processing offset also commit together.
- The complete inventory fixes the failure-rate denominator. Only permanent activity-format failures count as unprocessable; infrastructure failures leave the current item pending.
- Workflow history carries references, decisions and the attempt ID. Directory/CSV reads, decompression, hashes, randomness, wall-clock time and persistence run in Activities. Native children are awaited before checkpointing or continuing.
- A new explicit retry resets failed items and starts at the earliest remaining item. Completed import decisions retain their source/command identity. The attempt ID fences stale Activity writes after a timeout and stays stable across Continue-As-New.

## Runtime

- Enable `BULK_ENABLED`; set `BULK_DIRECTORY` to persistent archive storage. Bulk has its own tables, archive transport and `move-bulk-import` task queue; it does not call the single-upload service or use upload jobs.
- Run `cmd/bulk-worker` and the existing native import worker. `UPLOAD_DIRECTORY` is the existing native importer's retained-source directory and must refer to the same persistent location for both workers. Bulk archives stay in `BULK_DIRECTORY`.
- `mise run serve:bulk-worker` runs the worker. The API image includes its executable. The Compose `bulk` profile starts both workers and Temporal; enable the API's bulk feature separately.
- Bulk worker metrics listen on `BULK_METRICS_ADDR` (default `:3024`). Failure logs identify job, item/workflow and reason, without source contents or credentials.
- Limits: 2 GiB archive, 100,000 inventory entries, 32 MiB ZIP directory/Strava index, 8 GiB expanded archive/source budget and 128 MiB per native activity. ZIP/gzip expansion is bounded; paths and duplicate ZIP names are rejected before inventory.
- Garmin supports the observed `DI_CONNECT/DI-Connect-Uploaded-Files` and `DI_CONNECT/DI-Connect-Fitness-Uploaded-Files` layouts, optionally under one export directory. Strava requires one `activities.csv` under the export root or one wrapper directory. The original archive is retained for reprocessing.
