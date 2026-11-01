# Activity imports

- [Upload behavior](specs/one-off-uploads.md) · [History behavior](specs/upload-history.md) · [Activity vocabulary](specs/source-intake.md#activity-vocabulary) · [Generated browser contract](../contracts/openapi/openapi.json).
- Manual FIT/TCX/GPX uploads and Strava activity deliveries use ActivityFile → ParsedActivity → Activity. Garmin and Strava archive adapters remain separate planned work.

## Inputs → processing → activity writes

- Solid paths are implemented. Dashed paths are planned; neither bulk archive importer exists yet.
- Every path produces an immutable ActivityFile for the same shared importer. Only the save stage writes an Activity.

```mermaid
flowchart TD
    subgraph Inputs
        Integration["strava-integration<br/>Activity JSON delivery"]
        StravaBulk["Strava bulk import<br/>Planned"]
        GarminBulk["Garmin bulk import<br/>Planned"]
        Manual["Manual activity upload<br/>FIT / TCX / GPX"]
    end

    Integration --> Receive["Authenticate and validate delivery"]
    Receive --> Receipt{"Saved matching acknowledgment?"}
    Receipt -->|Yes| Replay["Return original acknowledgment<br/>No new processing"]
    Receipt -->|No| Connection["Check eligibility and current connection once<br/>Save strava_receipts"]
    Connection --> StravaWorkflow["strava.activity.import"]
    StravaWorkflow --> Prepare["strava.activity.prepare-file<br/>Fetch the accepted activity JSON<br/>Hand ActivityFile to the shared importer"]
    Manual --> Validate["Validate filename and complete upload<br/>Under 50 MB"]
    StravaBulk -.-> Archive["Planned archive adapters<br/>Recognize provider; enumerate activities"]
    GarminBulk -.-> Archive
    Archive -. "Each activity" .-> Original
    Prepare --> Original["Store or reuse immutable ActivityFile<br/>Original bytes + activity_files row"]
    Validate --> Original
    Original --> Attempt["Create activity_imports attempt"]
    Attempt --> Shared["Shared activity.import workflow"]

    subgraph Processing["Shared processing — implemented"]
        Shared --> Parse["activity.parse-file<br/>Read the ActivityFile<br/>Parse title, timing, type and locality<br/>Return ParsedActivity"]
        Parse --> Save["activity.save<br/>Check saved duplicates; append Activity and result"]
    end

    subgraph Writes["Save stage — one database transaction"]
        Save --> Duplicate{"Existing matching Activity?"}
        Duplicate -->|No| Activity["INSERT activities<br/>Title, UTC start, location, activity type"]
        Activity --> Imported["UPDATE activity_imports<br/>ParsedActivity + imported activity import result"]
        Duplicate -->|Yes| Ignored["UPDATE activity_imports<br/>ParsedActivity + ignored activity import result<br/>Link duplicates; no new Activity"]
    end

    Parse -->|Processing fails| Failed["activity.fail-import<br/>Save failed activity import result<br/>Delete failed file bytes"]
    Save -->|Processing fails| Failed
    Failed -->|Fresh upload| Validate
```

- A Strava receipt acknowledges queued work. The Strava workflow prepares the ActivityFile, then waits for the shared workflow's saved result. Equal redelivery returns the original acknowledgment without starting another workflow.
- Parsing reads the accepted original and produces ParsedActivity; it writes no Activity. The save stage commits duplicate detection, the optional Activity insert and the import activity import result together.
- Failed imports keep their activity import result and error, then delete failed file bytes. A fresh manual upload creates a new attempt. Keep an original shared with another processing or successful attempt.
- Activity samples, maps, performance analysis, bulk archive processing, Strava backfill and provider deletion are separate work.

| Responsibility | Code |
| --- | --- |
| Store or reuse an ActivityFile | [ActivityFiles](../internal/storage/activities/files.go) |
| Submit a manual import | [Upload service](../internal/uploads/service.go) |
| Submit a Strava import | [Delivery service](../internal/integrations/strava/activities/service.go) |
| Prepare a Strava ActivityFile | [Strava processor](../internal/integrations/strava/worker/processor.go) |
| Parse then save | [Shared workflow](../workers/activities/workflows/activity.go) |
| Save the duplicate decision and Activity | [Repository](../internal/storage/activities/repository.go) |

## Storage and retries

- `activity_files` stores the immutable original's user, object key, filename, SHA-256 and size. Objects use `<user UUID>/<first two hash characters>/<SHA-256>` in the shared persistent bucket.
- `activity_imports` stores each attempt with `activity_file_id`, optional `parsed_activity`, status, error and activity import result. `activities` stores saved Activities for downstream consumers.
- A fresh upload can restore a file deleted after a failure and creates a new attempt. An ignored duplicate creates no Activity. The browser request and generated client use `activity_file_id` too.
- History/detail read saved activity import results and consult Temporal only for pending attempts. Reads never enqueue or repair work.
- One upload form starts the transfer; one detail screen owns the activity import result. [Activity erasure](specs/activity-erasure.md) remains separate work.

## Operation

- API and workers share the persistent bucket at `UPLOAD_DIRECTORY`. Enable imports with `IMPORTS_ENABLED=true`, `TEMPORAL_ADDRESS` and `TEMPORAL_NAMESPACE`; configure Temporal TLS/API keys as needed.
- Compose provides the `imports` profile and `import-worker` service. Run the existing mise tasks inside Move's Docker environment.
- Permit complete uploads through ingress/auth gateway. Originals remain outside disposable build storage. Define cleanup and disk limits before public activation.
- Database and workflow names are corrected directly during this unreleased stage. Reset the application database using the [baseline procedure](database.md); old upload workflows and historical-name aliases are removed.

## Strava boundary

- Strava implementation and matching fixtures/helpers live under `internal/integrations/strava` and `internal/test`. Deliveries belong to `activities`; `files/client.go` reads ActivityFiles, `files/parser.go` parses them and `worker/processor.go` prepares them for import.
- Typed protobuf provider event/source names remain at the external boundary. Move has no second event/message/source model.
- Deliveries are capped at 64 KiB and contain at most three file descriptors. Activity JSON must declare `application/json` and fit within 4 MiB; reads are bounded to 64 KiB. Validate eligibility before submission. Processing trusts the accepted connection and checksum descriptor; reads stay bounded.
- The shared parsers validate JSON, FIT and XML contents. GPS-free Strava activities need no streams; manual uploads accept FIT/TCX/GPX only.
- Configure delivery reception with `STRAVA_ACTIVITIES_*` and file reads with `STRAVA_FILES_*`. Account authorization and activity delivery use `STRAVA_APP_ID`. Keep the opt-in Strava worker inactive until authenticated configuration is supplied.
- Missing activity data, deletion and provider deauthorization remain unsupported. Historical backfill is separate work owned by strava-integration. Account connect/callback/disconnect stay in the integration's account service.
