# Activity imports

- [Upload behavior](specs/one-off-uploads.md) · [History behavior](specs/upload-history.md) · [Activity vocabulary](specs/source-intake.md#activity-vocabulary) · [Generated browser contract](../contracts/openapi/openapi.json).
- Manual FIT/TCX/GPX uploads and Strava activity deliveries use ActivityFile → ParsedActivity → Activity. Garmin and Strava archive adapters remain separate planned work.

## Implemented flow

```mermaid
flowchart TD
    Upload["One FIT / TCX / GPX file"] --> Validate["Validate filename and size under 50 MB"]
    Validate --> Original["Store or reuse immutable ActivityFile"]
    Delivery["Readable Strava activity delivery"] --> Prepare["Read and verify activity JSON"]
    Prepare --> Original
    Original --> Attempt["Create activity_imports attempt"]
    Attempt --> Parse["Shared importer: parse ActivityFile into ParsedActivity"]
    Parse --> Save["Atomic duplicate check and saved outcome"]
    Save --> Result["Imported: save Activity<br/>Ignored: link existing Activity"]
    Attempt -. "Accepted attempt ID" .-> Detail["Import history and detail"]
    Result --> Detail
    Parse -->|Processing error| Failed["Save failed attempt"]
    Save -->|Processing error| Failed
    Failed --> Detail
    Detail -->|Explicit retry using the same ActivityFile| Attempt
```

- The shared importer has two normal Temporal Activities: parse and save. Failure recording runs on an error path.
- The API validates filename/size and stores the original before submission. The worker verifies its size/hash and parses it; unchanged invalid bytes cannot be repaired by retrying.
- Identical uploads reuse the saved ActivityFile. If an object write succeeded before its database save was interrupted, storage verifies the object and recovers its original filename.
- Duplicate check, Activity write and imported/ignored outcome commit together. Concurrent matching attempts cannot both import; retries within an attempt return its committed result.
- Accepted Strava deliveries are queued; the receipt does not claim a saved Activity. Its workflow waits for the shared importer result.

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
- `activity_imports` stores each attempt with `activity_file_id`, optional `parsed_activity`, status, error and outcome. `activities` stores saved Activities for downstream consumers.
- A retry creates a new attempt for the same ActivityFile. An ignored duplicate creates no Activity. The browser request and generated client use `activity_file_id` too.
- History/detail read saved outcomes and consult Temporal only for pending attempts. Reads never enqueue or repair work.
- One upload form starts the transfer; one detail screen owns the result and retry. [Activity erasure](specs/activity-erasure.md) remains separate work.

## Operation

- API and workers share the persistent bucket at `UPLOAD_DIRECTORY`. Enable imports with `IMPORTS_ENABLED=true`, `TEMPORAL_ADDRESS` and `TEMPORAL_NAMESPACE`; configure Temporal TLS/API keys as needed.
- Compose provides the `imports` profile and `import-worker` service. Run the existing mise tasks inside Move's Docker environment.
- Permit complete uploads through ingress/auth gateway. Originals remain outside disposable build storage. Define cleanup and disk limits before public activation.
- Database and workflow names are corrected directly during this unreleased stage. Reset the application database using the [baseline procedure](database.md); old upload workflows and historical-name aliases are removed.

## Strava boundary

- Strava implementation and matching fixtures/helpers live under `internal/integrations/strava` and `internal/test`. Deliveries belong to `activities`; `files/client.go` reads ActivityFiles, `files/parser.go` parses them and `worker/processor.go` prepares them for import.
- Typed protobuf provider event/source names remain at the external boundary. Move has no second event/message/source model.
- Deliveries are capped at 64 KiB and contain at most three file descriptors. Activity JSON must declare `application/json` and fit within 4 MiB; reads are bounded to 64 KiB. Verify hash/size before saving the original.
- The shared parsers validate JSON, FIT and XML contents. GPS-free Strava activities need no streams; manual uploads accept FIT/TCX/GPX only.
- Configure delivery reception with `STRAVA_ACTIVITIES_*` and file reads with `STRAVA_FILES_*`. Account authorization and activity delivery use `STRAVA_APP_ID`. Keep the opt-in Strava worker inactive until authenticated configuration is supplied.
- Missing activity data, deletion and provider deauthorization remain unsupported. Historical backfill is separate work owned by strava-integration. Account connect/callback/disconnect stay in the integration's account service.
