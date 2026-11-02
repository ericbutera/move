# Database

## Delivery series

This branch contains step 2 of three stacked PRs. The full data flow below describes the completed stack; later-step functions and serving behavior are not present in an earlier step. Source links for later steps point at the delivery branch.

| Step | Branch | Added here |
| --- | --- | --- |
| 1 | `feat/activity-summary-delivery` | Recording types, central sport mapping, FIT/GPX/TCX decoders and fixtures. |
| 2 | `feat/activity-recording-storage` | Typed PostgreSQL/PostGIS publication, activity selection and repository reads. |
| 3 | `feat/activity-delivery` | Temporal wiring, offline place lookup, authorized API/UI and mocked workflow/API coverage. |

Only the complete third step makes manual uploads available as saved activities. No step deploys or merges the others.

One Goose baseline, `internal/migration/migrations/202610310001_initial.sql`, creates the initial Move layout. PostGIS must be available to PostgreSQL; the migration enables its extension in `public` if needed. The application tables contain no JSON, JSONB or array columns.

| Table | Stored data |
| --- | --- |
| `users` | Authenticated owner profiles. |
| `recordings` | One immutable completed recording version: original reference/hash/filename, normalized hash, format/parser versions, raw type fields, and typed summary columns. Title, UTC start/end, offset/timezone, place, normalized Move sport, independent context flags, assistance and each metric/provenance have individual columns. |
| `activity_samples` | Ordered samples keyed by recording and sample number. Nullable PostGIS `geometry(Point,4326)`, UTC time, SI elevation/distance/sensors, break flag and route part number. |
| `recording_laps` | Ordered lap boundaries, sample windows and individual metric/provenance columns. |
| `recording_events` | Ordered recorded events and their times. |
| `route_parts` | PostGIS `geometry(LineString,4326)` per uninterrupted GPS part, preserving order and duplicate points, with a GiST spatial index. Singleton points stay in samples. |
| `activities` | Stable owner/source identity, saved normalized Move sport, selected recording ID/version/hash, indexed start time, separate user edits and separate resolved place fields. A composite foreign key prevents selecting another owner's/source's recording. |

Parsed summary values are stored in typed recording columns. The activity row also stores its normalized sport explicitly; reads do not resolve a type from source strings. An activity selects its current recording through a foreign key. Owner-scoped list/detail reads eager-load only that typed header; they do not load samples, laps or events. The indexed start copy in `activities` supports keyset pagination. User title/place edits override parsed values and survive reprocessing.

`schema_version` identifies the normalized recording representation (currently 2). It is separate from Goose's database migration version. `parser_version` identifies decoder/derivation rules (currently 2). These small version checks prevent a late older run from replacing a newer selected recording; they are not an additional orchestration system.

Publication inserts the header, samples, laps, events and route parts in one transaction. Sample keys are stable; identical concurrent/retried publication returns the same content-derived recording UUID. `SaveActivity` selects only the completed recording and applies the newer-version guard. Place enrichment matches the exact selected recording before updating. Historical route versions remain retained for reprocessing; spatial reads join the current selection and exclude known indoor/virtual recordings.

SQL timestamps keep UTC instants. A separate 0–999 nanosecond remainder preserves sub-microsecond source precision through PostgreSQL's timestamp representation. Missing times, coordinates, sensors and metrics remain null. Missing GPS and explicit recording breaks split route geometry; coordinates never manufacture timing or outdoor classification.

Immutable FIT/GPX/TCX originals stay in object storage. Normalized recordings are not written as JSON objects. The normalized hash is computed from a deterministic header and ordered rows, independently of the original hash. Worker stages exchange recording IDs/versions, not sample arrays. See the [storage flow and size examples](specs/activity-storage.md).

Production and local Move application databases were explicitly reset on 2026-11-02. Identity-provider data, other application databases, shared Temporal storage and retained uploads must be preserved. Brevard's PostGIS provisioning is a separate agent's infrastructure task. Production writers remain paused until an authorized compatible release; this draft does not deploy or replay historical workflows.
