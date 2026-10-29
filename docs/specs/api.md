# API endpoint plan

- [x] Existing in Move source; [ ] planned. Planned paths are proposals, not implemented contracts.
- Prefix: `/api`, except `/metrics`. IDs below identify saved resources.
- Scope: personal screens first; global standings second. Restore each UI with its API slice.
- Basis: Bike's [registered routes](https://github.com/ericbutera/bike/blob/1fc2d49dab74f84c1f7a510a15772ffd081238ea/bike-rs/api/src/controllers/mod.rs) and [UI queries](https://github.com/ericbutera/bike/blob/1fc2d49dab74f84c1f7a510a15772ffd081238ea/bike-ui/lib/queries.ts); simplify rather than promise route compatibility.

## Shared contract

- Domain routes require access tokens; derive the owner from verified identity, never a supplied user ID.
- Global standings expose permitted athlete summaries; they do not grant access to another owner's recordings, notes or samples.
- GET reads typed saved rows; never reparses sources, ranks history, enqueues repairs or rebuilds analysis.
- Downloads stream the authorized original; map images/tiles may render from saved geometry. Neither performs ingestion.
- Bound lists, routes, charts and samples with cursor/limit contracts; cap selected effort counts too.
- Activity order: started_at descending, ID descending. Sample order: recording index; repeated efforts retain distinct IDs.
- Share sport/subtype/workout enums through generated contracts; do not infer mountain bike from generic ride or GPS shape.
- Use SI values, UTC timestamps and explicit IANA timezone/date filters; missing sensors stay null, not zero.
- Return readiness per output, including missing prerequisites/failure reasons. Ready with no results differs from not built.
- A missing effort blocks only its dependent result; preserve the activity and unrelated efforts/results.
- Async commands return an accepted run/import ID; accepted is not ready. Retries must not duplicate activities or results.
- Finalize field schemas, supported filters, limits and errors in the owning feature spec before implementation.

## System and identity

| State | Endpoint | Supplies |
| --- | --- | --- |
| [x] | `GET /health` | Process liveness. |
| [x] | `GET /ready` | Database-backed readiness. |
| [x] | `GET /version` | Service/build identity. |
| [x] | `GET /metrics` (no prefix) | Prometheus scrape; infrastructure access. |
| [x] | `GET /auth/current` | Existing owner profile; no provisioning. |
| [x] | `POST /auth/identity` | Explicit profile synchronization from verified identity. |
| [ ] | `GET /preferences` | Saved units, timezone, FTP, heart-rate zones and training targets. |
| [ ] | `PUT /preferences` | Update preferences; explicitly invalidate dependent training outputs. |

- OIDC hub login/callback/logout and browser cookies remain gateway routes, outside the Go API.
- UI health/readiness routes remain separate from API probes.

## Activities — list and detail

| State | Endpoint | Saved data / behavior |
| --- | --- | --- |
| [ ] | `GET /activities` | Owner cards: identity, title, sport/type, source, times, metrics, awards and readiness; date/sport/source filters. |
| [ ] | `GET /activities/{id}` | Summary, provenance, selected recording, laps, zones, climbs, awards and output availability; large collections stay paged. |
| [ ] | `GET /activities/{id}/route-points` | Ordered saved GPS geometry; bounded windows for maps and segment builder. |
| [ ] | `GET /activities/{id}/chart-points` | Saved time/distance/sensor series; bounded chart windows. |
| [ ] | `GET /activities/{id}/climbs/{number}/points` | Saved climb bounds and ordered profile points. |
| [ ] | `GET /activities/{id}/segment-efforts` | Every saved traversal, including repeats; exact segment/effort IDs and earned awards. |
| [ ] | `GET /activities/{id}/map-image` | Card/detail preview from prepared geometry; variant/style selection. |
| [ ] | `GET /activities/{id}/sources` | Source candidates, capabilities, selected recording and selection reason. |
| [ ] | `GET /activities/{id}/source-file` | Owner download of the selected retained original. |
| [ ] | `PATCH /activities/{id}` | Editable metadata/classification; schedule affected derived work explicitly. |
| [ ] | `DELETE /activities/{id}` | Remove owner activity and invalidate dependent rankings, training and maps. |
| [ ] | `POST /activities/{id}/reprocess` | Reprocess retained input; return the tracked processing run. |

- [List spec](activity-list.md) · [Detail spec](activity-detail.md).

## Internal Strava worker — client contract only

- Server endpoints/storage remain planned; see the [workflow spec](strava-temporal.md).
- Require a worker OIDC service principal and exact owner/connection binding.

| State | Endpoint | Supplies |
| --- | --- | --- |
| [ ] | `move.v1.StravaWorkerService/GetCredentials` | Private worker credentials for the requested owner. |
| [ ] | `move.v1.StravaWorkerService/GetCapture` | Existing immutable source reference, or an explicit miss. |
| [ ] | `move.v1.StravaWorkerService/SaveCapture` | Idempotent retention of original provider bytes and availability. |

- Internal worker methods use protobuf/gRPC; browser endpoints below remain REST.

## Intake — uploads, archives and live Strava

| State | Endpoint | Saved data / behavior |
| --- | --- | --- |
| [ ] | `POST /activity-imports` | Submit a recording or Garmin/Strava archive; retain intake provenance and return an import ID. |
| [ ] | `GET /activity-imports` | Owner import history and outcome counts. |
| [ ] | `GET /activity-imports/{id}` | Batch/file state; discovered, imported, duplicate, excluded and failed counts. |
| [ ] | `GET /activity-imports/{id}/items` | Paged member outcomes, activity links and exact failure/exclusion reasons. |
| [ ] | `POST /activity-imports/{id}/retry` | Retry unfinished/failed members without duplicating successful imports. |
| [ ] | `GET /processing-runs/{id}` | Owner-visible saved stage outcomes, missing prerequisites and publication results. |
| [ ] | `GET /strava/connection` | Saved connection/scopes and latest sync status; never tokens. |
| [ ] | `POST /strava/connect` | Start provider authorization for the current owner. |
| [ ] | `GET /strava/callback` | Validate provider state/code and persist the owner's connection. |
| [ ] | `DELETE /strava/connection` | Disconnect provider access; retain imported history. |
| [ ] | `POST /strava/sync` | Queue incremental or explicit historical-range sync. |
| [ ] | `GET /strava/events` | Paged owner integration/sync history. |
| [ ] | `GET /webhooks/strava` | Provider subscription verification. |
| [ ] | `POST /webhooks/strava` | Verified provider event intake; resolve owner from saved connection, deduplicate and queue work. |

- Intake records transport (upload/archive/live integration), provider (Garmin/Strava/unknown), provider activity ID and file format separately.
- A FIT/GPX extension identifies a format, not the integration that delivered it.
- One canonical activity may retain several source recordings; selection uses explicit available detail/granularity and records its reason.
- Archive and live paths converge on the same identity, parser and publication rules; Garmin live integration is not required for archive support.
- Provider callback/webhooks use their own verification, not browser API authentication; ownership never comes from an arbitrary request user ID.
- Import design remains pending discussion; no archive ingestion in this planning slice.

## Segments — personal history before global standings

| State | Endpoint | Saved data / behavior |
| --- | --- | --- |
| [ ] | `GET /segments` | Visible segment definitions and personal summaries; sport/mode/star filters. |
| [ ] | `GET /segments/{id}` | Fixed geometry metadata, distance, mode, personal best/count and availability. |
| [ ] | `GET /segments/{id}/route-points` | Bounded saved fixed segment route. |
| [ ] | `POST /segments` | Create definition from an uploaded route; return processing status. |
| [ ] | `POST /segments/from-activity` | Create definition from an authorized saved recording window. |
| [ ] | `PATCH /segments/{id}` | Authorized definition edits; invalidate affected matching/results. |
| [ ] | `DELETE /segments/{id}` | Authorized definition removal and dependent-output cleanup. |
| [ ] | `PUT /segments/{id}/preferences` | Owner's starred state; separate from shared definition edits. |
| [ ] | `GET /segments/{id}/efforts` | Paged personal attempt metadata and sample availability; selection by exact effort ID. |
| [ ] | `GET /segments/{id}/leaderboards/personal` | Every personal attempt with saved place; repeated attempts and ties preserved. |
| [ ] | `GET /segments/{id}/leaderboards/global` | One best eligible effort per athlete, saved places and the viewer's position. |
| [ ] | `GET /segments/{id}/comparison` | Selected authorized effort summaries, saved splits and readiness; preserve selection order. |
| [ ] | `GET /segments/{id}/efforts/{effort_id}/points` | Bounded ordered elapsed-time/distance/route-position/sensor samples; shared by comparison and race playback. |
| [ ] | `GET /segments/{id}/effort-analysis` | Saved section results for selected efforts and a supported split configuration; report missing prerequisites. |
| [ ] | `GET /segments/{id}/yearly-bests` | Saved personal yearly bests/trends and exact effort/activity links. |

- Global podium places never supply personal attempt places; publish both standings separately.
- Activity-earned awards remain saved historical facts; current leaderboards reflect current eligible results.
- Comparison and race viewer share the same sample contract; no separate server playback/session service.
- Initial playback is personal; another athlete's public ranking does not authorize their private samples.
- [List](segment-list.md) · [Detail](segment-detail.md) · [Race](race-viewer.md) · [Analysis](segment-analysis.md) · [Progress](segment-progress.md).

## Maps and training

| State | Endpoint | Saved data / behavior |
| --- | --- | --- |
| [ ] | `GET /maps/heatmap` | Filtered dataset bounds, revision and ready/excluded/pending/failed counts. |
| [ ] | `GET /maps/heatmap/zones` | Bounded viewport zone/cluster inputs from eligible prepared routes. |
| [ ] | `GET /maps/heatmap/tiles/{z}/{x}/{y}` | Tiles from owner-scoped prepared geometry; consistent sport/date/timezone filters. |
| [ ] | `GET /fitness` | Saved daily load, fitness, fatigue, freshness and seven-day load; disclose missing/estimated inputs. |
| [ ] | `GET /training/xc-progress` | Saved personal endurance/climbing/Z2 trends, goal readiness and recommendations. |
| [ ] | `GET /training/dh-progress` | Saved personal DH session/segment consistency, repeat fade and progress. |
| [ ] | `POST /rebuilds` | Explicit owner-scoped rebuild of selected maps/training/segment outputs; return a tracked run, not a completion claim. |

- Rebuild outcomes identify included, excluded, unchanged and failed activities; exclusions carry reasons.
- Date moves, source changes, deletion and training-setting changes refresh their affected saved outputs.
- Rest days require scheduled training refresh; opening a page never advances fitness calculations.
- [Maps spec](maps.md) · [Fitness spec](fitness-freshness.md); define XC/DH feature specs before implementing those endpoints.

## Producer → saved rows → endpoints

| Producer | Must save | Consumers |
| --- | --- | --- |
| Intake / recording selection | Owner/source identity, retained-input reference, candidates, chosen recording/reason, import/run outcomes. | Imports, sources, processing status. |
| Parsing / normalization | Typed activity summary/classification, ordered samples, route/chart points, laps and sensor availability. | Activity list/detail, charts/maps, segment builder. |
| Activity calculations | Zones, climbs and activity load. | Detail, fitness and training inputs. |
| Segment matching / results | Stable repeated-effort IDs/bounds, effort samples/splits, personal/global ranks, activity-earned awards, section analysis and yearly bests. | Segment screens, comparison/race, analysis/progress. |
| Athlete training refresh | Daily load/fitness/fatigue/freshness, XC/DH summaries, calculation inputs and readiness. | Fitness, XC and DH. |
| Heatmap preparation | Eligible geometry, per-activity inclusion/exclusion reasons and dataset revision. | Heatmap metadata, zones and tiles. |

- These are data requirements; choose Ent tables/migrations inside each slice, not by copying Bike's database.
- Generated OpenAPI/TypeScript contracts belong to each implemented slice; this file is the endpoint checklist.
- Deferred: admin user/feature-flag dashboards, generic Temporal task controls, arbitrary archive-URL fetching and legacy compatibility aliases.

## Implementation order

- [x] Inventory screen endpoints and saved-data requirements.
- [ ] Agree intake identity, duplicate/source selection and retained-input rules before writing import code.
- [ ] Slice 1: one approved 1671/synthetic recording → Ent summary/sample/route/chart rows → activity list/detail reads.
- [ ] Prove ordered values, GPS-free/missing-sensor behavior and owner isolation; replay without duplicates.
- [ ] Wire only the activity list/detail UI to the proven endpoints.
- [ ] Extend intake to uploads, archive batches and live Strava using the same processing path.
- [ ] Add segments/personal ranks → comparison/race → analysis/progress → global standings.
- [ ] Add saved fitness/XC/DH and heatmaps; reconcile full private history separately.
