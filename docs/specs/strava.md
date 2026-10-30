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

- Standalone [strava-integration](https://github.com/ericbutera/strava-integration) owns provider OAuth/tokens, subscription, quotas and the single outbound SDK.
- Move consumes authenticated gRPC deliveries and routes them through its existing Strava webhook workflow; see the [consumer boundary](strava-gateway.md).
- Gateway retains provider responses; Move source identity/retention and the shared importer must be agreed before any activity writes.
- Move API owns application persistence and tenant authorization; provider integration never builds a second set of domain tables or derived outputs.
- Carry compact owner/source/revision references through Temporal; retained bytes and credentials stay outside workflow history.
- Current workflows return deferred; the prepared direct-provider SDK/API contracts remain inactive pending extraction and revision.
- Provider connection OAuth is separate from application OIDC login; infrastructure configuration registers each consumer.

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
- [ ] Revise the inactive credential/capture boundary for the standalone gateway before implementing its server/storage.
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
