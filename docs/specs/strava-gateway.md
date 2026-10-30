# Strava integration consumer

- Gateway owns the [versioned app contract](https://github.com/ericbutera/strava-integration/blob/feat/typed-activity-delivery/docs/specs/app-delivery.md); vendor its exact protobufs and generate local Go bindings. See [contract provenance](../../contracts/strava/gateway/v1/README.md).
- Move implements ActivityDeliveryService.UpsertActivity, DeleteActivity and Disconnect with distinct generated requests/responses. Configure the gateway app with typed_delivery=true; Move does not register the legacy opaque-envelope receiver.
- Receiver remains disabled by default; source reads/import and activity/deauthorization mutation remain deferred.

## Message and handler flow

- Strava POST /webhooks/strava -> gateway HTTP handler -> saved inbox/capture/outbox -> gateway Temporal delivery -> Move's typed gRPC method.
- [Server registration](../../internal/integrations/stravagateway/server.go) -> [named handlers](../../internal/integrations/stravagateway/delivery_handler.go) -> [typed validation/mapping](../../internal/integrations/stravagateway/delivery_request.go) -> DeliveryService.AcceptDelivery -> receipt repository and Temporal.
- Upsert carries activity identity, create/update aspect, optional title/type/privacy values and named activity/streams/recording source references. Changed fields come from typed presence; raw provider JSON is retained provenance.
- Delete carries activity identity; disconnect carries athlete identity. Their request types have no upsert/source fields. The RPC method determines the normalized operation.
- Shared context preserves delivery/event/binding identity, authority, exact provider/received/first-delivery timestamps and subscription identity. Attempt metadata is separate from the immutable domain message.
- [Message inventory](../tests/messages.md) links synthetic provider, typed receiver, workflow and source-state examples.

## Saved data and durable acceptance

- gateway_connections stores established app/Move owner/link/connection/athlete/generation mappings. Incoming deliveries never provision or change mappings.
- gateway_receipts stores unique delivery identity, the type-qualified serialized immutable domain message, its receiver-local SHA-256, stable workflow identity and saved acknowledgment.
- Authenticate TLS 1.3 and exactly the configured gateway URI SAN; validate recipient app, IDs, timestamps, source kinds and owner binding before accepting new work.
- Compute the receipt fingerprint locally from the typed domain message; do not require identical protobuf reserialization hashes between languages. Unknown protobuf fields remain saved. Attempt changes do not change receipt identity.
- Equal redelivery returns the original response before requiring a still-present connection. Reusing a delivery identity for different content fails without replacing saved input.
- Commit pending receipt/input before Temporal submission. Use a stable workflow identity; uncertain submission/response storage stays retryable and resumes the pending receipt.
- Return DEFERRED only after Temporal acknowledges durable start and the acknowledgment is saved. Typed responses preserve receipt/delivery/event/workflow identity, disposition and original acceptance time.
- Gateway retains its own original source snapshot/hash separately. Its active legacy consumer remains on an explicitly selected legacy contract; protocol choice is pinned when a delivery is first prepared, with no runtime fallback.

## Workflow and source boundary

- [WebhookWorkflow](../../internal/integrations/strava/workflow_webhook.go) routes normalized upsert/delete/disconnect into existing deferred children.
- Workflow history carries compact owner/receipt/event/binding references, timestamps and changed-field names. Complete provider JSON, source bytes and credentials stay outside workflow history.
- Ready activity-plus-streams, explicit no-streams, not-required, deferred and failed source states remain distinct. Both unverified and provider-confirmed operations remain deferred.
- No source client/importer is constructed. Future mutation needs authority/generation fences and the [shared source-intake design](source-intake.md).

## Runtime and verification

- Receiver runs with the Strava worker/Temporal client. Enabled settings require database URL, gateway app/principal, certificate/key/client-CA files and listen address.
- Reuse database tracing, Temporal tracing, gRPC OpenTelemetry instrumentation, typed settings and centralized authentication/error middleware.
- Apply Goose migrations and provision established owner mappings through an authenticated connection flow before activation. External configuration owns registrations and certificates.
- Central synthetic fixtures, shared Testify mocks and focused tests cover typed methods, optional values, source states/kinds, original JSON/precision, equal redelivery, uncertain handoff, identity/binding security and mTLS/app authorization.
- PostgreSQL proof covers migration-backed typed-request persistence and saved acknowledgment replay after unlink. Acceptance establishes handoff only; deferred completion establishes no import/publication.
