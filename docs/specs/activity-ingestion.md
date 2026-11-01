# Activity ingestion

## Terms

| Term | Meaning |
| --- | --- |
| Ingestion | The complete flow from uploading RawActivity through ActivityImport and its future stages. |
| Import | The shared payload in [internal/activity/import.go](../../internal/activity/import.go): user ID, RawActivity bucket URI, SHA-256 and the original filename when available. File bytes do not enter Temporal history. |
| RawActivity | The unchanged data in the bucket, kept forever. Its location for single uploads is `<user>/<first two SHA-256 characters>/<full SHA-256>.<supported extension>`. Equal bytes with the same supported extension for one user resolve to the same URI. The original filename is saved as object metadata and download Content-Disposition, and carried separately in Import. It never enters the key. |
| Activity | A storage_uri indexed with user ID, SHA-256, original_filename, title, recorded start_at, geographic location and creation date. The schema exists; persistence and content transformation are unimplemented. No copy-only step is planned. |
| Bucket / object storage | Storage accessed through Go CDK. Single uploads use its local fileblob driver. RawActivity reading is unimplemented. |
| ActivityImport | The concrete shared Temporal workflow in [activity.go](../../workers/ingestion/workflows/activity.go), registered as activity.import. It switches on the RawActivity extension, calls LoadFIT, LoadGPX, LoadTCX or Strava LoadJSON, then calls the shared SaveActivity step. |
| ExtractActivities | The provider operation for extracting per-activity RawActivity data from a full account-export ZIP. Garmin and Strava implementations are unimplemented. |
| Enqueue | Call a workflow using Import. Failure to enqueue returns an error. Enqueue the same RawActivity URI again to run the DAG again. |
| Unimplemented | An operation marked with `// TODO: implement` that returns an error. At a Temporal boundary the error is non-retryable. |
| strava-integration service | The separate service that owns Strava OAuth, tokens, provider acquisition and quotas. Move's provider code belongs under internal/integrations/strava. |
| auth-proxy | OAuth2 Proxy for browser sign-in, cookies and access-token forwarding. |

The manual-upload file types are defined in [file_types.go](../../internal/uploads/file_types.go). Browser contract generation exports that same list to [manualUploadFileTypes.json](../../ui/lib/manualUploadFileTypes.json) for the file picker.

The user ID is the authenticated Move user UUID. SHA-256 is calculated once when a single upload is stored. Only the allowlisted, lowercase extension (.fit, .gpx or .tcx) comes from the uploaded name; path fragments and basenames are never used in storage keys. There is no filename cleanup with path.Base or separator replacement. The Activity table will keep storage_uri separate from geographic location. SaveActivity will use the recorded title or original_filename as a fallback; unknown recorded start time and geographic locality remain NULL. Load/save and download endpoints remain unimplemented. RawActivity stays available to enqueue the entire DAG again.

## Current flow

Single uploads save RawActivity at the user/hash/extension key and enqueue ManualUpload, which calls ActivityImport. ActivityImport switches on the supported extension and calls one format-specific load activity: FIT, GPX or TCX for manual files and JSON for strava-integration data. After that activity returns a bucket URI, the workflow calls SaveActivity outside the switch. LoadFIT, LoadGPX, LoadTCX, Strava LoadJSON and SaveActivity are all marked `// TODO: implement` and return non-retryable unimplemented errors.

The workflow owns the DAG. File I/O and parsing belong in the Temporal Activities. Only bucket references go through workflow history. The parser implementation and its common interface across FIT/GPX/TCX remain unimplemented; there is no ingestion service or format-handler registry.

Solid arrows show existing calls. Dotted arrows cross an unimplemented operation. HTTP success means the workflow was enqueued; it does not mean ingestion has completed. The Strava branch loads JSON; it does not use the FIT/GPX/TCX load activities. JSON loading remains unimplemented.

```mermaid
flowchart TD
    U["1. Add activity: choose one FIT / GPX / TCX"] --> API["2. Authenticated upload API handler"]
    API --> UP["3. Upload service"]
    UP --> RAW["4. Save RawActivity<br/>user / sha[:2] / sha.ext"]
    RAW --> E["5. Enqueue upload.manual<br/>Import: user ID + bucket URI + SHA-256<br/>+ original filename"]
    E --> M["6. ManualUpload workflow"]
    M --> I["7. ActivityImport: switch on file type"]
    I -- .fit --> FIT["8. LoadFIT: TODO implement"]
    I -- .gpx --> GPX["9. LoadGPX: TODO implement"]
    I -- .tcx --> TCX["10. LoadTCX: TODO implement"]
    I -- .json --> JSON["11. Strava LoadJSON: TODO implement"]
    FIT -. Activity URI .-> SAVE["12. SaveActivity: TODO implement"]
    GPX -. Activity URI .-> SAVE
    TCX -. Activity URI .-> SAVE
    JSON -. Activity URI .-> SAVE
    SAVE -.-> LIST["13. Activity-list API and screen: unimplemented"]

    B["14. Bulk upload entrypoint: unimplemented"] -.-> BW["15. BulkUpload workflow"]
    BW --> G["16. Garmin archive workflow"]
    BW --> S["17. Strava archive workflow"]
    G --> GE["18. Garmin ExtractActivities: TODO implement"]
    S --> SE["19. Strava ExtractActivities: TODO implement"]
    GE -. per Import .-> I
    SE -. per Import .-> I

    SI["20. strava-integration entrypoint: unimplemented"] -.-> SW["21. Strava activity workflow"]
    SW --> SF["22. Fetch RawActivity: TODO implement"]
    SF -. JSON Import .-> I
    SI -.-> ACCOUNT["23. Connect / disconnect / upsert: TODO implement"]

    classDef unimplemented stroke-dasharray: 5 5;
    class FIT,GPX,TCX,JSON,SAVE,LIST,B,GE,SE,SI,SF,ACCOUNT unimplemented;
```

## Code links

| Step | Code |
| --- | --- |
| 1 | [Add activity](../../ui/components/AddActivity.tsx), [Activity file picker](../../ui/components/ActivityFilePicker.tsx), [upload call](../../ui/lib/useActivityUpload.ts) |
| 2 | [Upload API](../../internal/api/routes/uploads.go), [handler](../../internal/api/handlers/uploads.go), [HTTP error mapping](../../internal/api/problem/response.go) |
| 3 | [Upload service](../../internal/uploads/service.go), [manual-upload file types](../../internal/uploads/file_types.go) |
| 4 | [WriteRawActivity](../../internal/storage/bucket/raw_activity.go), [Go CDK bucket configuration](../../internal/storage/bucket/bucket.go) |
| 5 | [Enqueue](../../internal/uploads/service.go), [Import](../../internal/activity/import.go) |
| 6 | [ManualUpload](../../workers/ingestion/workflows/activity.go) |
| 7 | [ActivityImport and its file-type switch](../../workers/ingestion/workflows/activity.go) |
| 8 | [LoadFIT TODO](../../workers/ingestion/activities.go) |
| 9 | [LoadGPX TODO](../../workers/ingestion/activities.go) |
| 10 | [LoadTCX TODO](../../workers/ingestion/activities.go) |
| 11 | [Strava LoadJSON TODO](../../internal/integrations/strava/activities.go) |
| 12 | [SaveActivity TODO](../../workers/ingestion/activities.go), [Activity schema](../../internal/storage/ent/schema/activity.go) |
| 13 | Unimplemented; [current API registrations](../../internal/api/contract.go), [current navigation](../../ui/components/Navigation.tsx) |
| 14 | Unimplemented; [current upload route](../../internal/api/routes/uploads.go) |
| 15 | [BulkUpload](../../workers/ingestion/workflows/archive.go) |
| 16 | [Garmin archive workflow](../../internal/integrations/garmin/workflows/archive.go) |
| 17 | [Strava archive workflow](../../internal/integrations/strava/workflows/archive.go) |
| 18 | [Garmin ExtractActivities TODO](../../internal/integrations/garmin/activities.go) |
| 19 | [Strava ExtractActivities TODO](../../internal/integrations/strava/activities.go) |
| 20 | Unimplemented; [Strava registration](../../internal/integrations/strava/registration.go) only registers workflows and Temporal Activities |
| 21 | [Strava activity workflow](../../internal/integrations/strava/workflows/activity.go) |
| 22 | [FetchRawActivity TODO](../../internal/integrations/strava/activities.go) |
| 23 | [Strava account workflows](../../internal/integrations/strava/workflows/activity.go), [AccountOperation TODO](../../internal/integrations/strava/activities.go) |

Runtime entrypoints: [API](../../cmd/api/main.go), [ingestion worker](../../cmd/import-worker/main.go), [shared registration](../../workers/ingestion/registration.go) and [worker runtime](../../workers/ingestion/worker.go).

## Bulk archive uploads

Garmin and Strava account-export ZIPs can be several hundred MB. Stream them to object storage with a Go CDK Writer; do not buffer the entire archive into a byte slice or use WriteAll, which would risk OOM. Bulk upload and archive extraction remain unimplemented.
