# Activity uploads

- [Upload behavior](specs/one-off-uploads.md) · [History behavior](specs/upload-history.md) · [Generated API contract](../contracts/openapi/openapi.json).
- PR #37 merged the shared workflow and attempt/history model; #39 made originals content-addressed and removed API parsing. PR #38 consolidates the API and upload UI. Bulk archives and Strava intake remain separate work.

## Before: initial PR #37 draft (never merged)

```mermaid
flowchart TD
    Client["Client: activity file"] --> API["API: inspect date + store original"]
    API --> Job["Create upload_jobs row"]
    Job --> Parent["Upload DAG: resolve file reference"]
    Parent --> Processing["Write upload_jobs: processing"]
    Processing --> Child["Child import DAG: parse file"]
    Child --> Save["Save activity + activity_imports outcome"]
    Save --> Finish["Write upload_jobs: completed + counters"]
    Finish --> UI["Client: separate upload status and history reads"]
    click Job href "https://github.com/ericbutera/move/blob/729aa78188f6b050513986902bbde4bc76bd545d/internal/uploads/service.go" "Separate job creation"
    click Parent href "https://github.com/ericbutera/move/blob/729aa78188f6b050513986902bbde4bc76bd545d/workers/activities/workflows/uploads/activity.go" "Parent and child processing with extra status writes"
    click Save href "https://github.com/ericbutera/move/blob/729aa78188f6b050513986902bbde4bc76bd545d/internal/storage/activities/repository.go" "Shared activity persistence"
```

- Four tables; two workflows; five normal Temporal Activities. Upload status and import outcome were saved separately.
- The [older resumable-upload flowchart](https://github.com/ericbutera/move/blob/ed78acb704fedd4e2c01b7fd78096c7b298698d9/docs/imports.md#rest-flow) also shows the removed chunk/offset and duplicate-approval paths.

## After: implemented core in #37/#39, API/UI consolidation in #38

```mermaid
flowchart TD
    Client["Client: one FIT / TCX / GPX file"] -->|Complete request| API["API: validate filename + size under 50 MB"]
    API --> Store["Reuse original or store it once<br/>user / hash-prefix / SHA-256"]
    Store --> Start["Create activity_imports attempt<br/>Start shared activity.import DAG"]
    Start --> Parse["Parse once: read and verify the stored object"]
    Parse --> Save["Save: atomic duplicate check + activity/outcome writes"]
    Save --> Result["Imported: activity saved<br/>Ignored: link existing activity"]
    Start -. "Accepted attempt ID" .-> Detail["Client: one import history/detail view"]
    Result --> Detail
    Parse -->|Processing error| Failed["Save failed attempt"]
    Save -->|Processing error| Failed
    Failed --> Detail
    Detail -->|Explicit retry after failure: reuse original| Start
    click API href "https://github.com/ericbutera/move/blob/5b8ed636f9c198257cff8154fd79c9dc0d6fa266/internal/uploads/creation.go#L29" "Validate the upload before storage"
    click Store href "https://github.com/ericbutera/move/blob/5b8ed636f9c198257cff8154fd79c9dc0d6fa266/internal/storage/activities/files.go#L29" "Write once and preserve the original reference"
    click Start href "https://github.com/ericbutera/move/blob/5b8ed636f9c198257cff8154fd79c9dc0d6fa266/internal/uploads/service.go#L49" "Reserve an attempt and submit the shared DAG"
    click Parse href "https://github.com/ericbutera/move/blob/5b8ed636f9c198257cff8154fd79c9dc0d6fa266/workers/activities/processor.go#L31" "Verify original and extract metadata"
    click Save href "https://github.com/ericbutera/move/blob/5b8ed636f9c198257cff8154fd79c9dc0d6fa266/internal/storage/activities/repository.go#L57" "Commit duplicate decision and activity together"
    click Result href "https://github.com/ericbutera/move/blob/5b8ed636f9c198257cff8154fd79c9dc0d6fa266/internal/activities/import.go#L4" "Import or ignore policy"
    click Failed href "https://github.com/ericbutera/move/blob/5b8ed636f9c198257cff8154fd79c9dc0d6fa266/workers/activities/workflows/activity.go#L14" "Record exhausted processing failures"
    click Detail href "https://github.com/ericbutera/move/blob/32925e19affa6723f71ad51d86d3fe4455906b36/internal/uploads/history.go#L22" "Read saved detail or pending workflow status"
```

| Responsibility | Code |
| --- | --- |
| Accept a complete activity file | [UploadActivity](https://github.com/ericbutera/move/blob/5b8ed636f9c198257cff8154fd79c9dc0d6fa266/internal/uploads/creation.go#L29) |
| Store/reuse the immutable original | [ActivityFiles.Put](https://github.com/ericbutera/move/blob/5b8ed636f9c198257cff8154fd79c9dc0d6fa266/internal/storage/activities/files.go#L29) |
| Start the shared DAG with a compact file reference | [TemporalSubmitter.Start](https://github.com/ericbutera/move/blob/5b8ed636f9c198257cff8154fd79c9dc0d6fa266/internal/application/temporal.go#L21) |
| Await parse, then save; record failures | [ProcessActivity](https://github.com/ericbutera/move/blob/5b8ed636f9c198257cff8154fd79c9dc0d6fa266/workers/activities/workflows/activity.go#L14) |
| Reject duplicate imports inside the save transaction | [SaveActivity](https://github.com/ericbutera/move/blob/5b8ed636f9c198257cff8154fd79c9dc0d6fa266/internal/storage/activities/repository.go#L57) · [duplicate lookup](https://github.com/ericbutera/move/blob/5b8ed636f9c198257cff8154fd79c9dc0d6fa266/internal/storage/activities/duplicates.go#L11) |
| Read history/detail and explicitly retry | [History / Details](https://github.com/ericbutera/move/blob/32925e19affa6723f71ad51d86d3fe4455906b36/internal/uploads/history.go#L12) · [API registrations](../internal/api/routes/uploads.go) |

- Three tables; one workflow; two normal Temporal Activities: parse and save. Failure recording runs only on an error path.
- The API validates filename/size and stores or reuses the original before submitting its reference. The worker verifies and parses it once in the normal flow; Temporal retries may rerun a failed stage. Activity dates stay in saved metadata. Invalid contents leave a failed attempt without a saved activity.
- Identical uploads reuse the saved file reference without another object read or write. If the original write succeeded before its database save was interrupted, retention verifies the object and recovers its first filename.
- Duplicate check, activity write and imported/ignored outcome commit together. Concurrent matching submissions cannot both import; retries within an attempt return its committed result.
- The old upload parent remains registered for existing executions. New submissions start the shared importer directly.
- One native file form starts the transfer; one detail screen owns processing results and retries. Upload progress is indeterminate while the request runs; there is no unused percentage state or single-file queue.

## Storage

| Table | One responsibility |
| --- | --- |
| `activity_files` | Immutable original: user, object key, filename, hash and size |
| `activity_imports` | Submission/history record: status, error, parsed duplicate-comparison evidence and saved outcome |
| `activities` | Move’s saved activity for list/detail |

- A retry creates another import attempt referencing the same original. An ignored duplicate creates no additional activity.
- Filename comes from the referenced file. There is no separate `upload_jobs` table or batch progress/counter model.
- [Activity erasure](specs/activity-erasure.md) remains separate work and must remove linked originals, attempts and saved activity data.

## Status and retries

- Status/detail reads consult Temporal while a saved attempt is pending or an earlier execution has no saved outcome. Reads never enqueue or repair work.
- Earlier in-flight executions may lack a retained file reference in their status response; offer retry only when that reference is known.

## Operation

- Originals use Go CDK’s local file bucket at `UPLOAD_DIRECTORY`, addressed by `<user UUID>/<first two SHA-256 characters>/<SHA-256>`. Originals never move or change during processing. Existing flat and year-based originals retain their saved keys and remain readable. API and worker share the same persistent bucket.
- Enable the API with `IMPORTS_ENABLED=true`, `UPLOAD_DIRECTORY`, `TEMPORAL_ADDRESS` and `TEMPORAL_NAMESPACE`; configure `TEMPORAL_TLS` / `TEMPORAL_API_KEY` as needed. Infrastructure activation belongs to the external deployment repository.
- Compose provides the `imports` profile and `import-worker` service. Use `mise run serve:import-worker` inside the Move Docker environment.
- Two hexadecimal hash characters provide 256 directories per user: approximately 195 originals per directory across 50,000 activities. Activity/history reads remain paginated and duplicate candidate reads remain bounded.
- Permit the single-request size through ingress/auth gateway. Retained originals stay outside disposable build storage; incomplete transfers cannot create activities.
- Abandoned originals are not automatically purged; define retention and operational disk limits before public activation.
