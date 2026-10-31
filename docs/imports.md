# Activity uploads

- [Upload behavior](specs/one-off-uploads.md) · [History behavior](specs/upload-history.md) · [Generated API contract](../contracts/openapi/openapi.json).
- PR #37 merged the shared importer and attempt/history model. New originals use content-addressed directories so only the worker parses them. Bulk archives and Strava imports remain separate work.

## Before: implemented before PR #24

- Reconstructed from [the earlier flowchart](https://github.com/ericbutera/move/blob/ed78acb704fedd4e2c01b7fd78096c7b298698d9/docs/imports.md). This is a historical comparison, not the current API.

```mermaid
flowchart TD
    Client["Client: activity file"] --> Create["API: reserve upload + start waiting workflow"]
    Create --> Chunks["Client: PATCH chunks"]
    Chunks --> Complete{"All bytes received?"}
    Complete -->|No / interrupted| Offset["HEAD: recover offset"]
    Offset --> Chunks
    Complete -->|Yes| Retain["Worker: retain original"]
    Retain --> Child["Parent workflow → shared import child"]
    Child --> Parse["Parse → duplicate decision → save outcome"]
    Parse --> Status{"Client: poll result"}
    Status -->|Imported| Activity["Saved activity"]
    Status -->|Duplicate| Approval["Review + explicit duplicate approval"]
    Approval --> Identity["Submit original + duplicate-choice identity"]
    Status -->|Failure| Identity
    Identity --> Child
    click Create href "https://github.com/ericbutera/move/blob/ed78acb704fedd4e2c01b7fd78096c7b298698d9/docs/imports.md#rest-flow" "Earlier request/worker flow"
    click Child href "https://github.com/ericbutera/move/blob/ed78acb704fedd4e2c01b7fd78096c7b298698d9/workers/activities/workflows/uploads/activity.go" "Earlier parent DAG"
    click Identity href "https://github.com/ericbutera/move/blob/ed78acb704fedd4e2c01b7fd78096c7b298698d9/contracts/activityimport/workflow.go#L34" "Earlier import contract"
```

## After: implemented single-activity flow

```mermaid
flowchart TD
    Client["Client: one FIT / TCX / GPX file"] --> API["API: validate filename + size under 50 MB"]
    API --> Store["Reuse saved original or store it once<br/>user / hash-prefix / SHA-256"]
    Store --> Start["Create activity_imports row<br/>Start shared activity.import DAG"]
    Start --> Parse["Worker: read object reference<br/>verify hash + parse metadata once"]
    Start -. "Accepted: attempt ID" .-> Detail["Client: open upload detail"]
    Parse --> Decision{"Existing activity matches?"}
    Decision -->|No| Save["Save activity + mark attempt imported<br/>One transaction"]
    Decision -->|Yes| Ignore["Mark attempt ignored<br/>Link existing activity"]
    Parse -->|Processing fails| Failure["Mark same attempt failed"]
    Save --> Records[("activities + activity_imports")]
    Ignore --> Records
    Failure --> Records
    Detail --> Read["GET detail / history<br/>Read saved attempt + outcome"]
    Records -.-> Read
    Read --> Display["Show processing / imported / ignored / failed"]
    Display -->|Explicit retry after failure| Retry["New attempt using retained original"]
    Retry --> Start
    click API href "https://github.com/ericbutera/move/blob/70001867a20c519dcb9d0ccb1f01efcef3478864/internal/uploads/creation.go#L29" "Validate upload before storage; parse in worker"
    click Store href "https://github.com/ericbutera/move/blob/70001867a20c519dcb9d0ccb1f01efcef3478864/internal/storage/activities/files.go#L29" "Idempotent object retention"
    click Start href "https://github.com/ericbutera/move/blob/70001867a20c519dcb9d0ccb1f01efcef3478864/internal/uploads/service.go#L49" "Reserve attempt and submit reference"
    click Parse href "https://github.com/ericbutera/move/blob/70001867a20c519dcb9d0ccb1f01efcef3478864/workers/activities/processor.go#L31" "Read and parse the immutable object"
    click Decision href "https://github.com/ericbutera/move/blob/70001867a20c519dcb9d0ccb1f01efcef3478864/internal/storage/activities/repository.go#L76" "Atomic duplicate decision and save"
    click Ignore href "https://github.com/ericbutera/move/blob/70001867a20c519dcb9d0ccb1f01efcef3478864/internal/activities/import.go#L4" "Ignore duplicate policy"
    click Failure href "https://github.com/ericbutera/move/blob/70001867a20c519dcb9d0ccb1f01efcef3478864/workers/activities/workflows/activity.go#L13" "Shared DAG and failure recording"
    click Read href "https://github.com/ericbutera/move/blob/70001867a20c519dcb9d0ccb1f01efcef3478864/internal/uploads/history.go#L12" "Private history/details reads"
    click Retry href "https://github.com/ericbutera/move/blob/70001867a20c519dcb9d0ccb1f01efcef3478864/internal/uploads/service.go#L39" "Resolve original for an explicit new attempt"
```

| Decision / responsibility | Code |
| --- | --- |
| Accept and store one complete file before parsing | [UploadActivity](https://github.com/ericbutera/move/blob/70001867a20c519dcb9d0ccb1f01efcef3478864/internal/uploads/creation.go#L29) |
| Preserve first filename/key and reuse identical user/hash | [ActivityFiles.Put](https://github.com/ericbutera/move/blob/70001867a20c519dcb9d0ccb1f01efcef3478864/internal/storage/activities/files.go#L29) · [NewActivityFile](https://github.com/ericbutera/move/blob/70001867a20c519dcb9d0ccb1f01efcef3478864/internal/activities/file.go#L11) |
| Submit the shared importer directly with a compact file reference | [TemporalSubmitter.Start](https://github.com/ericbutera/move/blob/70001867a20c519dcb9d0ccb1f01efcef3478864/internal/application/temporal.go#L21) |
| Await parse, then save; record exhausted processing failures | [ProcessActivity](https://github.com/ericbutera/move/blob/70001867a20c519dcb9d0ccb1f01efcef3478864/workers/activities/workflows/activity.go#L13) |
| Check duplicate and commit outcome with the activity | [Repository.SaveActivity](https://github.com/ericbutera/move/blob/70001867a20c519dcb9d0ccb1f01efcef3478864/internal/storage/activities/repository.go#L57) |
| Read history and retry from the same detail screen | [Detail](https://github.com/ericbutera/move/blob/70001867a20c519dcb9d0ccb1f01efcef3478864/ui/components/uploads/Detail.tsx) |

- New submissions have one workflow with two normal Activities: parse and save. Failure recording is an error path. The old upload parent remains registered only so earlier executions can finish; new uploads do not run it.
- The API validates filename/size and stores the original before submitting its reference. The worker parses the stored object once in the normal flow and keeps the recorded activity date in metadata; Temporal retries may rerun a failed stage. Invalid contents produce a failed attempt without a saved activity.
- Identical uploads reuse the saved file reference without reading or writing the object again. New originals are written before their file record is saved; if that save was interrupted, retention verifies the existing object and recovers its first filename. The worker still verifies bytes before parsing.
- Saved outcome retries return the committed result. Concurrent submissions serialize the duplicate decision for a user so only one matching activity is saved. Duplicate attempts remain visible as ignored.
- Import success and ignored outcomes commit in the shared save transaction; there is no separate completion counter/status write that can disagree with them.
- Status/detail reads consult Temporal for a pending or legacy execution, exposing interrupted submissions and stopped workflows without enqueueing or repairing work. History lists the saved attempt status. Explicit retries create a new attempt against the retained original.

## Data retained

| Table | Responsibility |
| --- | --- |
| `activity_files` | Immutable original’s object key, hash, size, filename and user |
| `activity_imports` | One attempt’s status, error, parsed evidence and imported/ignored outcome; also the history record |
| `activities` | Saved activity data used by the activity list/detail |

- No `upload_jobs` table, batch counters, duplicate-approval state or single-file queue. Filename comes from the referenced activity file.
- [Planned erasure](specs/activity-erasure.md) must remove the linked file, attempts and saved activity together.

## Operation

- Originals use Go CDK’s local file bucket at `UPLOAD_DIRECTORY`, addressed by `<user UUID>/<first two SHA-256 characters>/<SHA-256>`. Originals never move or change during processing. Existing flat and year-based originals retain their saved keys and remain readable. API and worker share the same persistent bucket.
- Enable the API with `IMPORTS_ENABLED=true`, `UPLOAD_DIRECTORY`, `TEMPORAL_ADDRESS` and `TEMPORAL_NAMESPACE`; configure `TEMPORAL_TLS` / `TEMPORAL_API_KEY` as needed. Infrastructure activation belongs to the external deployment repository.
- Compose provides the `imports` profile and `import-worker` service. Use `mise run serve:import-worker` inside the Move Docker environment.
- Two hexadecimal hash characters provide 256 directories per user: approximately 195 originals per directory across 50,000 activities. Activity/history reads remain paginated and duplicate candidate reads remain bounded.
- Permit the single-request size through ingress/auth gateway. Retained originals stay outside disposable build storage; incomplete transfers cannot create activities.
- Abandoned originals are not automatically purged; define retention and operational disk limits before public activation.
