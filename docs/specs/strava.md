# Strava SDK and integration

- SDK complete; [Temporal workflow routing](strava-temporal.md) currently returns deferred before any fetching/saving. Agree [all intake sources](source-intake.md) before persistence.
- SDK package: `sdk/strava`; no direct Strava HTTP calls elsewhere.
- Freeze Bike's Strava-owned Swagger/models locally; keep OAuth/webhook additions explicit and source-linked.
- Generate native Go client/types with pinned oapi-codegen; generation must work without fetching schemas.
- Preserve optional sensors, sport_type, int64 IDs, ordered streams, HTTP status/headers and original response bytes.
- Expose activity list/detail/streams, athlete identity, OAuth exchange/refresh/deauthorize and webhook subscriptions.
- Retain original response bytes for import; never recreate source payloads from typed models because the vendor schema omits fields.
- SDK owns wire encoding/types only; no database, Temporal, refresh loops, retries or activity normalization.
- Use injected HTTP transport for tracing, timeouts and synthetic provider tests; never log tokens or recording bodies.
- Verify request encoding and meaningful payload preservation using centralized synthetic fixtures.
- Run generation freshness in CI; never edit generated bindings.

## Planned Temporal integration boundary

```mermaid
flowchart LR
    Trigger[Sync or webhook] --> Strava[Strava Temporal workflows]
    Strava --> Provider[Single Strava SDK]
    Strava --> Move[Move API client]
    Move --> Data[(Connections and retained sources)]
    Strava --> Import[Separate activity-import child workflow]
    Import --> Tables[(Typed activity tables)]
```

- Integration owns all Strava-specific logic: authorization, token rotation, scopes, pagination, quotas/retries, sync cursors and provider events.
- Move API owns persistence and tenant authorization; integration uses its typed client rather than database access.
- External calls/storage run in Temporal Activities; workflows contain deterministic orchestration only.
- List until an empty page, not a short page; bound work/history and continue as new for large histories.
- Retain source detail/streams before handoff; Temporal input/output carries owner/source IDs and durable references, never credentials or recordings.
- Activity import is a separate provider-neutral child workflow on its own task queue; Strava never parses activities or builds UI tables.
- Handoff includes owner, source identity/version and retained references; use stable workflow/idempotency IDs and await the real import result.
- Current integration workflows are explicit no-ops returning deferred; do not register an importer or claim data publication.
- Define service authentication, credential storage and internal API endpoints in the integration slice before implementation.
- Existing browser Authentik login remains gateway-owned; Strava authorization is a separate provider connection.

## Integration/client TODO

- [ ] Instrument all Strava calls through the shared SDK transport: request counts, endpoint/status, latency and rate-limit responses; exclude credentials and private activity data from metric labels.
- [ ] Enforce provider-wide overall/daily and 15-minute quotas across workers; reconcile response headers and honor retry/reset times.
- [ ] Backfill covers only the past month and has its own configurable quota allocation; regular activity updates retain reserved capacity, and both allocations obey shared provider ceilings.
- [x] Define [canonical Move types and integration mappings](activity-types.md); supported Garmin Connect keys are distinct from future FIT sport/subsport mapping.
- [ ] Consume the registry during normalization/import; retain raw types and represent unknown values explicitly.

## Progress

- [x] Generate the single Go SDK and add reproducibility checks.
- [x] Prove HTTP encoding, sport/sensor fields, ordered streams and raw-response preservation.
- [x] Define the generated Move API client contract for Strava integration.
- [ ] Implement its API endpoints and persistence in the next PR.
- [x] Register deferred Strava sync/single-activity/webhook workflows and worker; provider/API I/O remains disabled.
- [ ] Connect the separate activity-import workflow after its input/publication contract is agreed.

## Generation

- Inputs: `contracts/strava/vendor-swagger.json` and `vendor/`, copied unchanged from Bike’s 2026-10-11 [Strava snapshot](https://developers.strava.com/swagger/swagger.json).
- Supplement: typed OAuth/deauthorization and subscription operations from [authentication](https://developers.strava.com/docs/authentication/) and [webhook](https://developers.strava.com/docs/webhooks/) documentation.
- Converter: kin-openapi bundles local definitions, fixes local reference paths and separates `/api/v3` resources from root `/oauth` routes.
- Conversion explicitly preserves CSV stream keys and limits fault schemas to 4xx/5xx, so successful empty responses stay successful.
- Generator: oapi-codegen v2.7.2, pinned as a Go tool; standard templates, no generated-code patches.
- Regenerate: `mise run strava:sdk`; check committed spec/bindings: `mise run strava:sdk:check`.
- Hooks and Woodpecker use the same freshness task; generation does not fetch remote models.
- Contract tests: `mise run test:go ./sdk/strava Test`; synthetic fixtures live in `internal/test/fixtures/strava`.
- Rate-limit response preservation is tested because downstream Temporal retries need the original status/quota/retry headers.
