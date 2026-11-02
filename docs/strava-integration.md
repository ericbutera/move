# Strava integration

- This is Move's implementation plan for a working Strava consumer. All unchecked items are future work; this document adds no runtime behavior or rollout authorization.
- Start with confirmed enrollment and durable deferred delivery, then add active ingestion and safe lifecycle ingestion. Deferred acceptance alone is not a working importer.
- Initial active ingestion covers future create/update events for a confirmed owner, RawActivity for activity/streams data kept forever and a Activity index. Parsing, activity views, archive ZIP extraction and historical sync remain separate work.

## Contract and ownership

- Reviewed against strava-integration revision `73638a574aeeb183dd33bffac3021fd6320bab9d`: [strava-integration service design](https://github.com/ericbutera/strava-integration/blob/73638a574aeeb183dd33bffac3021fd6320bab9d/docs/specs/gateway.md), [app delivery](https://github.com/ericbutera/strava-integration/blob/73638a574aeeb183dd33bffac3021fd6320bab9d/docs/specs/app-delivery.md), [confirmed enrollment](https://github.com/ericbutera/strava-integration/blob/73638a574aeeb183dd33bffac3021fd6320bab9d/docs/specs/oauth.md#confirmed-enrollment-contract) and [message examples](https://github.com/ericbutera/strava-integration/blob/73638a574aeeb183dd33bffac3021fd6320bab9d/docs/tests/messages.md).
- The strava-integration service owns provider OAuth, encrypted tokens/refresh, subscriptions, provider requests, shared quotas and RawActivity. Move owns authenticated users, local bindings, receipts, workflows, RawActivity and saved activities.
- Use the strava-integration service's generated `strava.gateway.v1` Go bindings from a pinned dependency. Move implements the typed service only; do not implement the legacy `AppDeliveryService.DeliverEvent` protocol.
- Configure app identity, addresses, URI SANs, TLS certificates/CA and allowed browser return URLs externally. Use TLS 1.3 and verified service identities in both directions.
- Keep all Strava-specific DAGs, implementation and registration under `internal/integrations/strava`; shared ingestion remains under `workers/ingestion`. Keep `cmd/` limited to wiring. Reuse Move's Huma/Echo API, OIDC middleware, generated browser client and shared activity importer.
- Before adding persistence, review the minimal owner-binding, enrollment-attempt, immutable receipt and provider-activity mapping design. Do not copy strava-integration service connection, authorization, token, inbox or outbox tables into Move.

## Calls and events

| Direction | Interface | Responsibility |
| --- | --- | --- |
| strava-integration service → Move | `ActivityDeliveryService.UpsertActivity` | Activity create or supported title/type/privacy update, with immutable delivery context and named RawActivity URIs. |
| strava-integration service → Move | `ActivityDeliveryService.DeleteActivity` | Activity delete/visibility-loss marker; authority must permit any destructive action. |
| strava-integration service → Move | `ActivityDeliveryService.Disconnect` | Provider deauthorization marker, distinct from a user unlinking Move. |
| Move → strava-integration service | `ConnectionService.BeginAuthorization`, `ConfirmAuthorization` | Launch enrollment and activate the link only after Move validates the returning browser/session/owner/state. |
| Move → strava-integration service | `ConnectionService.GetAuthorization`, `GetConnection` | Inspect an owner-scoped attempt or confirmed connection; polling never confirms enrollment. |
| Move → strava-integration service | `ConnectionService.UnlinkConnection` | Remove only Move's app-owner link without revoking another consumer. |
| Move → strava-integration service | `RetainedSourceService.GetCapture`, `ReadSource` | Read authorized saved activity/streams/recording bytes; neither RPC triggers a provider fetch. |
| Browser → Move | Connect, callback, connection status, disconnect | Add authenticated Huma operations and the allowlisted browser return handler; choose concrete routes in the API slice and generate OpenAPI/TypeScript contracts. |

- Wire definitions: [activity_delivery.proto](https://github.com/ericbutera/strava-integration/blob/73638a574aeeb183dd33bffac3021fd6320bab9d/contracts/strava/gateway/v1/activity_delivery.proto), [connections.proto](https://github.com/ericbutera/strava-integration/blob/73638a574aeeb183dd33bffac3021fd6320bab9d/contracts/strava/gateway/v1/connections.proto) and [sources.proto](https://github.com/ericbutera/strava-integration/blob/73638a574aeeb183dd33bffac3021fd6320bab9d/contracts/strava/gateway/v1/sources.proto). Preserve int64 activity/athlete identity and optional field presence.
- Unsupported provider event shapes are quarantined by the strava-integration service. Move rejects unsupported typed operations rather than guessing a route.

## Agreed Move wiring

- The companion [activity ingestion change](https://github.com/ericbutera/move/pull/44) defines Import in internal/activity/import.go: user ID, RawActivity bucket URI and SHA-256. RawActivity is written once at `<user>/<first two SHA-256 characters>/<full SHA-256>` and kept forever.
- The strava.activity.import workflow calls strava.fetch-raw-activity with Import and a provider activity ID, then enqueues shared activity.import ingestion. FetchRawActivity is unimplemented.
- The shared ingestion currently indexes that same URI, SHA-256, user and creation date. Content transformation is unimplemented; no extra copy is made solely to create an Activity.
- All Strava-specific workflows, ExtractActivities, operations and registration are under internal/integrations/strava. Garmin equivalents are under internal/integrations/garmin.
- Strava connect, disconnect and upsert account operations are unimplemented. Account upsert is not the external UpsertActivity method.
- External protobuf names and pinned contract URLs remain unchanged; they describe the strava-integration service's protocol, not additional Move domain models. Enqueue failures are errors; any required protocol reply must not introduce a competing local success-state model.
- Enqueue the RawActivity URI again to run the complete DAG again. Any future transformed Activity must be a distinct output with its own URI; RawActivity remains forever.
- The following checklist remains unimplemented work. Review any additional state model before implementation and keep [TODO](TODO.md) as a concise pointer.

## Implementation checklist

### 1. Contract, clients and local state

- [ ] Establish the consumer foundation.
  - [ ] Pin the authoritative strava-integration service Go module revision and use generated request/response types; refresh this document's reference when adopting a new contract.
  - [ ] Add dependency-injected connection/RawActivity clients and a separately configurable typed gRPC receiver with certificate principal validation.
  - [ ] Agree and implement the minimum local binding: authenticated Move user, configured app, strava-integration service connection/link, athlete and connection generation.
  - [ ] Agree immutable receipt/Import storage, stable workflow identity and a provider-activity-to-Move-record mapping; distinguish delivery deduplication from updates to the same activity.
  - [ ] Choose minimal enrollment browser/session state and expiry handling before adding tables or generated Ent models. Follow the current database reset/migration policy and preserve existing user data outside an explicitly approved reset.
  - [ ] Keep capture/import enablement explicit. Registration and a running receiver do not imply a confirmed athlete link or active ingestion.

### 2. Connect and confirm enrollment

- [ ] Implement the browser enrollment flow, replacing or narrowing the `strava.connect` unimplemented operation.
  - [ ] Derive `owner_id` from the signed-in Move user; generate browser-bound state and call `BeginAuthorization` with an exact registered return URL.
  - [ ] Save the expiring attempt association and return the strava-integration service's single-use start URL to the initiating browser.
  - [ ] Handle `strava_authorization`, `state` and `completion_proof` on return. Validate the original browser/session, owner, authorization ID and expiry before calling `ConfirmAuthorization`.
  - [ ] Keep the one-use completion proof out of Temporal history, logs and traces. Perform confirmation in the callback service; pass only nonsecret identifiers to any account follow-up workflow.
  - [ ] Save the confirmed connection/link/athlete/generation binding. Expose pending, connected, denied and failed status through existing API/client/UI patterns.
  - [ ] Use owner-scoped `GetAuthorization`/`GetConnection` for inspection and uncertain confirmation recovery. Never activate from a poll or associate a connection using an unverified athlete ID.
  - [ ] Cover successful confirmation plus wrong-browser/owner/state, expired/replayed proof and uncertain-response behavior with synthetic fixtures and mocked boundaries.

### 3. Durable delivery and deferred workflows

- [ ] Implement all three typed receiver methods before enabling strava-integration service delivery to Move.
  - [ ] Authenticate the configured strava-integration service principal and recipient app; validate IDs, supported enums and bounded requests.
  - [ ] Check an existing delivery receipt before requiring a still-active owner connection. An equal retry must return the original receipt, disposition, acceptance time and workflow ID even after unlink/deauthorization.
  - [ ] Exclude attempt metadata from immutable identity. Save the immutable typed domain message and a receiver-local digest; do not impose a cross-language reserialization hash contract.
  - [ ] Reject delivery-ID reuse with different content/binding as `ALREADY_EXISTS`. New deliveries must match the saved owner/link/connection/athlete/generation binding.
  - [ ] Commit immutable Import/receipt, start Temporal with a stable delivery-based ID and acknowledge only after durable start confirmation. Alternatively, explicitly implement a recoverable enqueue outbox; a receipt row alone is insufficient.
  - [ ] Route upsert, delete and provider disconnect to operation-specific deferred DAGs. Keep bytes in saved storage and pass receipt/RawActivity identifiers through histories.
  - [ ] Return terminal `DEFERRED` receipts while ingestion is deliberately disabled. Handle failed/uncertain starts as retryable without changing the accepted Import or starting duplicate work.
  - [ ] Map malformed, unauthorized, stale, conflicting and transient failures using the strava-integration service's documented gRPC statuses and bounded retry semantics.
  - [ ] Cover each typed method's happy path, equal retry, conflicting retry, lost start/acknowledgment and stale generation with mocked persistence/Temporal seams.

### 4. Activity create/update and RawActivity import

- [ ] Turn `strava.activity.import` into active strava-integration service-backed ingestion after deferred delivery is established.
  - [ ] Coordinate the strava-integration service app-contract update and consumer activation: the pinned contract currently specifies deferred Move ingestion. New active deliveries may return `ACCEPTED` after enqueue; this still does not claim import completion.
  - [ ] Extend Import to carry the saved receipt, owner binding, provider activity identity and RawActivity URIs. Replace `strava.fetch-raw-activity` with RawActivity reads, never a direct Strava SDK fallback.
  - [ ] Use `GetCapture`/`ReadSource` with the confirmed owner, bounded 1–65,536-byte chunks and checked offsets/EOF. Verify final original length and SHA-256 before handing off data.
  - [ ] Handle `READY` activity plus streams, `NO_STREAMS` activity without invented streams, and unavailable/failed capture as distinct states. A recording is optional; the API does not promise original FIT/GPX downloads.
  - [ ] Preserve exact activity JSON, streams and any supplied recording in Move object storage before creating/updating a Move record. Review the shared importer extension for multiple RawActivity and provenance; keep manual and archive ingestion distinct.
  - [ ] Reuse the shared `activity.import` DAG and worker services. Add only the provider identity/RawActivity metadata needed for ingestion; preserve existing single-file upload behavior.
  - [ ] Make repeated deliveries and worker retries idempotent. New versions update the same owner's provider activity mapping while retaining RawActivity and per-delivery provenance; do not create a new activity for each retry/update.
  - [ ] Preserve optional title/type/privacy changes and original timestamps. Agree explicit event-order/version rules, including equal timestamps, so delayed work cannot undo newer privacy/delete/reconnect decisions.
  - [ ] Replace or retire the account-only `strava.upsert` unimplemented operation; route typed activity upserts to this activity workflow rather than an invented provider account mutation.
  - [ ] Cover create, supported updates, RawActivity integrity, chunk assembly, no-streams, duplicate retry and save-original-before-record behavior with mocked strava-integration service/storage boundaries.

### 5. Activity delete and privacy lifecycle

- [ ] Add a dedicated activity-delete workflow and privacy fences.
  - [ ] Keep delete requests separate from upsert Imports and require the saved owner, provider activity and generation binding.
  - [ ] Treat `UNVERIFIED_WEBHOOK` as a marker requiring deferred verification. A visibility-loss delete shape is not proof of physical deletion.
  - [ ] Agree the strava-integration service provider-confirmation mechanism before applying destructive changes; current connection/RawActivity RPCs do not provide that verification operation.
  - [ ] Define Move's Activity visibility behavior before implementing mutation. RawActivity stays forever, including after provider deletion or disconnect.
  - [ ] Persist ordering/generation fences so delayed creates/updates and retries cannot republish hidden/deleted activity state.
  - [ ] Cover verified-delete ingestion, unverified deferral, privacy changes and delayed upsert behavior using synthetic fixtures.

### 6. User disconnect and provider deauthorization

- [ ] Implement local disconnect through the existing `strava.disconnect` flow.
  - [ ] Derive the owner from authentication, call `UnlinkConnection` and safely deactivate the local binding, including uncertain responses and repeat requests.
  - [ ] Invalidate pending enrollment and prevent new RawActivity access/import for the unlinked generation; fence already-queued work before saving output.
  - [ ] Preserve other applications' links and the strava-integration service's shared credentials. Agree Activity visibility behavior; unlink never deletes RawActivity.
- [ ] Add a separate provider-deauthorization workflow for the receiver's `Disconnect` method.
  - [ ] Preserve immutable receipts and return the original acknowledgment on replay after the binding is inactive.
  - [ ] Defer destructive changes for unverified markers until the strava-integration service confirmation/ordering contract exists. Do not confuse this event with Move's local unlink request.
  - [ ] Reject stale generation work after reconnect and establish a fresh authenticated mapping for the new generation.
  - [ ] Cover local unlink, provider marker deferral, duplicate disconnect and reconnect isolation with mocked strava-integration service/worker boundaries.

### 7. Recovery and explicit activation

- [ ] Make deferred ingestion recoverable without changing immutable receipt semantics.
  - [ ] Define an explicit Move-owned replay of saved deferred Imports once active ingestion is allowed. Keep the original receipt/disposition unchanged and link replay execution separately.
  - [ ] Recheck current binding, generation, event ordering and RawActivity authorization before replay; visibly defer inaccessible RawActivity rather than bypassing strava-integration service authorization.
  - [ ] Retry transient reads/enqueues using stable identities; keep permanent integrity/access failures inspectable without adding a general job framework or retry UI.
  - [ ] Use existing tracing/logging/metrics to distinguish receipt accepted, ingestion deferred, import complete and publication. Exclude payloads, credentials, completion proofs and private identifiers from logs/metric labels.

### 8. Working-integration acceptance

- [ ] Complete the smallest evidence-backed rollout after implementation is reviewed and deployment is authorized.
  - [ ] Provision the typed registration, mTLS identities/certificates, return URL and isolated Move Temporal/API/worker configuration through the owning infrastructure repository.
  - [ ] Run focused happy-path units with shared synthetic fixtures and mocked external seams; retain justified authorization/data-integrity cases. Add generated browser contract checks when browser APIs change.
  - [ ] Verify one real confirmed enrollment, one real newly created activity and one supported update through strava-integration service capture → typed receipt → Move workflow → exact local RawActivity → owner-scoped saved activity. Distinguish this evidence from synthetic tests.
  - [ ] Verify a real manual activity with explicit no-streams behavior and demonstrate duplicate/lost-ack retry recovery without extra Move activity records.
  - [ ] Verify local unlink/reconnect isolation; complete delete/privacy/provider-deauthorization acceptance only after their required strava-integration service authority contract is available.
  - [ ] Verify receiver/worker restart recovery without repeating accepted mutations. Record deployment/runtime evidence separately from RawActivity/unit proof.
  - [ ] Update TODO with the actual implemented boundary. Do not describe deferred delivery as imported activity or claim full lifecycle support while verified delete/deauthorization remains blocked.

## Follow-up workflows requiring strava-integration service changes

- [ ] Historical backfill / sync now: first agree a strava-integration service RPC and durable bounded enumeration with range, freshness, target scope, idempotency, checkpoints, progress/cancellation and live-traffic quota headroom; then implement the Move client/workflow.
- [ ] Historical RawActivity access for a newly linked app: define explicit strava-integration service authorization/delivery obligations. Linking the same athlete does not grant Move another app's old captures.
- [ ] Missed-event reconciliation: agree strava-integration service enumeration/checkpoint scheduling before adding a Move schedule; RawActivity-read RPCs cannot enumerate or refresh activities.
- [ ] App-to-Strava writes: require an explicit product decision, strava-integration service mutation contract, scopes, conflict rules and webhook-loop prevention before adding workflows.
- [ ] Verified destructive events: agree how the strava-integration service confirms delete/revoke authority and orders resulting notifications before finishing lifecycle mutation.

- These capabilities are absent from the pinned strava-integration service contract. Do not implement them through direct Strava calls, fabricated webhooks, shared databases/volumes or the strava-integration service's Temporal queue. They are separate from manual upload and Garmin/Strava full-account archive import.
