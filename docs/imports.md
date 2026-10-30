# Manual recording imports

- First slice: resumable FIT/TCX/GPX recordings, retained originals, native Temporal metadata publication and owner-scoped reads. [Design](specs/source-intake.md).
- Enable the API with `IMPORTS_ENABLED=true`, `UPLOAD_DIRECTORY`, `TEMPORAL_ADDRESS` and `TEMPORAL_NAMESPACE`; configure `TEMPORAL_TLS`/`TEMPORAL_API_KEY` when needed. The separate import worker shares the same persistent upload directory and database.
- Compose provides the `imports` profile, the `import-worker` service and a persistent `upload_data` volume. Enter the normal Move Docker environment and use `mise run serve:import-worker` for the worker.
- Infrastructure changes remain in the external deployment repository; this PR does not activate production uploads.
- Manual recordings currently have a 128 MiB limit. Archive upload limits and archive adapters will be introduced together; raising this limit alone does not provide archive support.

## REST flow

```mermaid
flowchart TD
    Auth["OIDC access token + enabled Move profile"] --> Create["POST /api/uploads/"]
    Create --> Patch["PATCH returned Location<br/>Send bounded chunks at acknowledged offset"]
    Patch --> Complete{"Transfer complete?"}
    Complete -->|No / interrupted| Head["HEAD Location<br/>Read acknowledged offset"]
    Head --> Patch
    Complete -->|Yes| Submit["POST /api/uploads/{id}/import<br/>Optional allow_duplicates boolean"]
    Submit --> Seal["Seal completed original<br/>Retain size and hash"]
    Seal --> Start{"Temporal accepts stable workflow?"}
    Start -->|No: retry submission| Submit
    Start -->|Yes: HTTP 202| Poll["GET /api/uploads/{id}/import<br/>Match the submitted duplicate choice"]
    Poll --> State{"Import state"}
    State -->|processing| Poll
    State -->|imported| List["GET /api/activities<br/>Read saved metadata"]
    State -->|rejected_duplicate| Review["Show matching activities and reasons"]
    Review -->|User allows duplicates| Allow["POST same import endpoint<br/>allow_duplicates: true"]
    Allow --> Seal
    State -->|failed / cancelled / not_submitted| Explain["Show saved state"]
```

| Request | tus headers |
| --- | --- |
| All transfer requests | `Tus-Resumable: 1.0.0` |
| Create | `Upload-Length`; base64 filename in `Upload-Metadata` |
| PATCH | `Upload-Offset`; `Content-Type: application/offset+octet-stream` |

- Huma middleware and typed request DTOs assign the trusted owner and upload ID before handlers run; clients never choose the owner.
- `allow_duplicates` defaults to false and may be true on the first submission. Poll that choice with `?allow_duplicates=true`; retries reuse the source/flag identity and create at most one activity for that choice.
- Activity pages expose ID, title, start timestamp, text location and type; empty location means unavailable. Follow `next_cursor` with `?cursor=...`; at most 50 rows, ordered by start time and ID.
- Browser upload controls and activity screens remain planned.

## Operation

- Permit tus methods and headers through ingress and the auth gateway; keep every chunk below the smallest request-size limit and disable proxy request buffering. A resumable protocol does not bypass an intermediary's body/time limits.
- Use a tus client with an explicit chunk size; a suggested starting point is 4 MiB, subject to the actual ingress configuration and upload speed.
- Original bytes and tus transfer metadata remain on persistent storage; they are not a build cache. The worker resolves only UUID object names.
- Sealing makes completed files read-only, records their size/hash and prevents another owner from reading or submitting them. The parser verifies the retained size/hash before publication.
- This first slice does not expire abandoned transfers or purge retained originals automatically. Define retention and operational disk limits before enabling public uploads.
