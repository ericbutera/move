# Activity uploads

- Upload one FIT, TCX or GPX file smaller than 50 MB (50,000,000 bytes). A transfer uses one binary request and starts again if interrupted. [Upload behavior](specs/one-off-uploads.md) · [Generated contract](../contracts/openapi/openapi.json).
- Retain originals, await the shared activity importer and expose processing status. New attempts reuse the retained original; duplicates are ignored with a notice.
- Bulk archives and Strava integration changes are separate PRs. Their intended behavior remains in the [intake design](specs/source-intake.md).

## Implemented REST flow

```mermaid
flowchart TD
    Upload["POST /api/uploads/activities?filename=ride.gpx<br/>One complete binary request; under 50 MB"] --> Retain["Retain immutable original"]
    Retain --> Import["Await shared activity importer<br/>Extract metadata; save duplicate/import decision"]
    Import --> Status["GET /api/activity-imports/{id}<br/>Read saved result"]
    Status -->|Retry retained source| Retry["POST /api/activity-imports"]
    Retry --> Import
```

- The upload response means processing was accepted. The worker owns processing after the browser leaves; status reads never enqueue or repair work.
- Each submission creates one attempt. Duplicate outcomes name the existing activity; delete that activity before reprocessing.

## Operation

- Originals use Go CDK’s local file bucket at `UPLOAD_DIRECTORY`, addressed by `<owner UUID>/<activity UTC year>/<SHA-256>`. Inspect the activity date before the first write; identical bytes reuse the original source and object key for that owner. Originals never move or change during processing. PostgreSQL saves the object key, original filename, size and hash; DAGs pass compact source references, never file bytes. Existing flat originals remain readable. API and worker must use the same persistent bucket.
- Enable the API with `IMPORTS_ENABLED=true`, `UPLOAD_DIRECTORY`, `TEMPORAL_ADDRESS` and `TEMPORAL_NAMESPACE`; configure `TEMPORAL_TLS`/`TEMPORAL_API_KEY` as needed. The import worker shares persistent uploads and PostgreSQL. Infrastructure activation belongs to the external deployment repository.
- Compose provides the `imports` profile and `import-worker` service. Use `mise run serve:import-worker` inside the Move Docker environment.
- Permit the single-request size through ingress/auth gateway. Retained originals stay outside disposable build storage. Sealing makes originals read-only; parsing verifies saved size/hash.
- Incomplete transfers cannot create activities. Existing pre-change upload workflows preserve their retained-source/child sequence.
- Abandoned originals are not automatically purged; define retention and operational disk limits before public activation.
