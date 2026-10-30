# Manual recording imports

- Resumable FIT/TCX/GPX uploads, retained originals, server-owned Temporal processing and owner-scoped metadata reads. [Design](specs/source-intake.md) · [Upload behavior](specs/one-off-uploads.md) · [Generated endpoint schemas](../contracts/openapi/openapi.json).
- Enable the API with `IMPORTS_ENABLED=true`, `UPLOAD_DIRECTORY`, `TEMPORAL_ADDRESS` and `TEMPORAL_NAMESPACE`; configure `TEMPORAL_TLS`/`TEMPORAL_API_KEY` when needed. The separate import worker shares the persistent upload directory and database.
- Compose provides the `imports` profile, the `import-worker` service and a persistent `upload_data` volume. Enter the normal Move Docker environment and use `mise run serve:import-worker` for the worker.
- Infrastructure activation remains in the external deployment repository; this change does not enable production uploads.
- Manual recordings have a 128 MiB limit. Archive adapters and limits remain a separate slice.

## REST flow

```mermaid
flowchart TD
    Auth["OIDC access token + enabled Move profile"] --> Create["POST /api/uploads/<br/>Server reserves durable processing before accepting upload"]
    Create --> Patch["PATCH returned Location<br/>Send bounded chunks at acknowledged offset"]
    Patch --> Complete{"Upload complete?"}
    Complete -->|No / interrupted| Head["HEAD Location<br/>Read acknowledged offset"]
    Head --> Patch
    Complete -->|Yes| Worker["Server worker retains original<br/>and awaits activity import"]
    Worker --> Poll["GET /api/uploads/{id}/import<br/>Read processing status"]
    Poll --> State{"Import state<br/>Saved decision or Temporal execution state"}
    State -->|processing| Poll
    State -->|imported| List["GET /api/activities<br/>Read saved metadata"]
    State -->|rejected_duplicate| Review["Show matching activities and reasons"]
    Review -->|Explicit approval| Action["POST /api/uploads/{id}/import<br/>allow_duplicates: true"]
    State -->|failed / cancelled| Retry["Explicit POST retry<br/>Same upload and duplicate choice"]
    Action --> Poll
    Retry --> Poll
    State -->|not_submitted / unavailable| Explain["Show unavailable processing state<br/>Do not repair on GET"]
```

| Request | tus headers |
| --- | --- |
| All upload requests | `Tus-Resumable: 1.0.0` |
| Create | `Upload-Length`; base64 filename in `Upload-Metadata` |
| PATCH | `Upload-Offset`; `Content-Type: application/offset+octet-stream` |

- The server owns initial processing; no browser import POST is required. Closing the page after bytes arrive does not cancel the server workflow.
- Native retries wait up to 24 hours for complete bytes, with at most 30 seconds between attempts. Missing/incomplete uploads never reach the parser. Restarting the API does not discard queued processing.
- Upload creation fails if Temporal cannot accept the work. An interrupted creation can leave an abandoned workflow, which eventually fails at the bounded readiness timeout.
- Status reads committed imported/duplicate decisions from PostgreSQL; processing, failed, cancelled, not_submitted and unavailable come from Temporal when no decision exists. See the [implemented worker flow](specs/source-intake.md#implemented-manual-recording-flow).
- Explicit retry/duplicate approval reuses the source/flag identity. Poll that choice with `?allow_duplicates=true`; retries create at most one activity for that choice.
- Activity pages expose ID, title, start timestamp, text location and type; empty location means unavailable. Follow `next_cursor` with `?cursor=...`; at most 50 rows ordered by start time and ID.
- Browser uploads, processing status and duplicate review are available at `/activities`. Select the same file to resume an interrupted upload.

## Operation

- Permit tus methods/headers through ingress and the auth gateway; keep chunks below the smallest request-size limit and disable proxy request buffering. The browser uses 4 MiB chunks.
- Originals and tus metadata remain on persistent storage outside build caches. The worker resolves UUID object names, validates the stored owner, and waits for exact declared length before hashing and retaining the source.
- Sealing makes completed originals read-only. The parser verifies their saved size/hash before publication; recordings and credentials stay outside workflow history.
- GET/HEAD only read state. They never enqueue work, parse originals or repair missing outputs.
- Abandoned uploads/originals are not automatically purged. Define retention and operational disk limits before enabling public uploads.
