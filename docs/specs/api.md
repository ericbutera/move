# API behavior

- Route registrations and [generated OpenAPI](../../contracts/openapi/openapi.json) own the HTTP contract. Feature specs define behavior; [TODO](../TODO.md) tracks delivery.
- Scope: personal screens first; global standings second. Restore each UI with its API slice.

## Shared contract

- Domain routes require access tokens; derive the user from verified identity, never a supplied user ID.
- Global standings expose permitted athlete summaries; they do not grant access to another user's activities, notes or samples.
- GET reads typed saved rows; never reparses sources, ranks history, enqueues repairs or rebuilds analysis.
- Downloads stream the authorized original; map images/tiles may render from saved geometry. Neither performs ingestion.
- Bound lists, routes, charts and samples with cursor/limit contracts; cap selected effort counts too.
- Activity order: started_at descending, ID descending. Sample order: activity index; repeated efforts retain distinct IDs.
- Share sport/subtype/workout enums through generated contracts; do not infer mountain bike from generic ride or GPS shape.
- Use SI values, UTC timestamps and explicit IANA timezone/date filters; missing sensors stay null, not zero.
- Return readiness per output, including missing prerequisites/failure reasons. Ready with no results differs from not built.
- A missing effort blocks only its dependent result; preserve the activity and unrelated efforts/results.
- Async commands return an accepted run/import ID; accepted is not ready. Retries must not duplicate activities or results.
- Finalize field schemas, supported filters, limits and errors in the owning feature spec before implementation.

## System and identity

- Existing system/identity operations are defined in [generated OpenAPI](../../contracts/openapi/openapi.json).
- Planned preferences reads/writes provide saved units, timezone, FTP, heart-rate zones and training targets; writes explicitly invalidate affected training outputs.
- OIDC hub login/callback/logout and browser cookies remain gateway routes, outside the Go API. UI probes remain separate from API probes.

## Activities — list and detail

- The existing metadata list/filter/pagination contract is generated from the API; [activity-list](activity-list.md) owns its screen behavior. [Activity detail](activity-detail.md) owns the richer saved-data requirements.

- [List spec](activity-list.md) · [Detail spec](activity-detail.md).

## Strava integration

- Account connection and disconnect use the implemented [account contract](account.md) and generated OpenAPI; do not introduce alternate Strava account routes.
- Move consumes the gateway-owned typed contract; see [activity intake](source-intake.md). Provider OAuth, credentials, public webhooks and acquisition belong exclusively to strava-integration.

## Intake — uploads, archives and live Strava

- Intake records transport (upload/archive/live integration), provider (Garmin/Strava/unknown), provider activity ID and file format separately.
- A FIT/GPX extension identifies a format, not the integration that delivered it.
- One canonical activity may retain several source activities; selection uses explicit available detail/granularity and records its reason.
- Archive and live paths converge on the same identity, parser and publication rules; Garmin live integration is not required for archive support.
- Gateway delivery authentication and user binding follow [source-intake](source-intake.md); public provider callbacks/webhooks are not Move endpoints.
- The [intake contract](source-intake.md) owns shared import behavior; the [manual import guide](../imports.md) documents current upload/status/retry operations. Archive and live adapters remain future work.

## Segments — personal history before global standings

- Global podium places never supply personal attempt places; publish both standings separately.
- Activity-earned awards remain saved historical facts; current leaderboards reflect current eligible results.
- Comparison and race viewer share the same sample contract; no separate server playback/session service.
- Initial playback is personal; another athlete's public ranking does not authorize their private samples.
- [List](segment-list.md) · [Detail](segment-detail.md) · [Race](race-viewer.md) · [Analysis](segment-analysis.md) · [Progress](segment-progress.md).

## Maps and training

- Rebuild outcomes identify included, excluded, unchanged and failed activities; exclusions carry reasons.
- Date moves, source changes, deletion and training-setting changes refresh their affected saved outputs.
- Rest days require scheduled training refresh; opening a page never advances fitness calculations.
- [Maps spec](maps.md) · [Fitness spec](fitness-freshness.md); define XC/DH feature specs before implementation.

## Saved outputs

| Producer | Must save | Consumers |
| --- | --- | --- |
| Intake / activity selection | User/source identity, retained-input reference, candidates, chosen activity/reason, import/run outcomes. | Imports, sources, processing status. |
| Parsing / normalization | Typed activity summary/classification, ordered samples, route/chart points, laps and sensor availability. | Activity list/detail, charts/maps, segment builder. |
| Activity calculations | Zones, climbs and activity load. | Detail, fitness and training inputs. |
| Segment matching / results | Stable repeated-effort IDs/bounds, effort samples/splits, personal/global ranks, activity-earned awards, section analysis and yearly bests. | Segment screens, comparison/race, analysis/progress. |
| Athlete training refresh | Daily load/fitness/fatigue/freshness, XC/DH summaries, calculation inputs and readiness. | Fitness, XC and DH. |
| Heatmap preparation | Eligible geometry, per-activity inclusion/exclusion reasons and dataset revision. | Heatmap metadata, zones and tiles. |

- These are data requirements; choose Ent tables/migrations inside each slice, not by copying Bike's database.
- Deferred: admin user/feature-flag dashboards, generic Temporal task controls, arbitrary archive-URL fetching and legacy compatibility aliases.
