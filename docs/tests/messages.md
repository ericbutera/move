# Incoming gateway message examples

- [Provider JSON fixtures](../../internal/test/fixtures/webhooks) mirror the gateway's synthetic corpus; [typed expectations](../../internal/test/fixtures/gateway_messages.go) construct the normalized protobuf received by Move.
- Every supported row runs through [receiver examples](../../internal/integrations/stravagateway/message_examples_test.go) and [deferred workflow examples](../../internal/integrations/strava/message_examples_test.go).

| Example                         | Move operation | Changed fields       |
| ------------------------------- | -------------- | -------------------- |
| activity-create                 | Upsert         | None                 |
| activity-title-update           | Upsert         | title                |
| activity-type-update            | Upsert         | type                 |
| activity-private-update         | Upsert         | private = "true"     |
| activity-public-update          | Upsert         | private = "false"    |
| activity-combined-update        | Upsert         | private, title, type |
| activity-delete                 | Delete         | None                 |
| athlete-deauthorization         | Disconnect     | authorized = "false" |
| athlete-deauthorization-boolean | Disconnect     | authorized = false   |

- Privacy transitions with limited scope reuse delete/create shapes; a delete notification does not prove physical deletion. No destructive behavior is activated.
- Unknown provider object/aspect/athlete/update examples are gateway-only quarantine inputs. Move rejects unsupported normalized enum values in [handler tests](../../internal/integrations/stravagateway/delivery_handler_test.go).
- Assertions retain original payload/update values, exact int64 activity identity, connection generation, event/subscription identity and compact changed-field names. Workflow results remain deferred.

| Delivery variant | Focused example |
| --- | --- |
| Ready: activity plus streams | [Capture states](../../internal/integrations/stravagateway/source_states_test.go) |
| No streams: activity only | [Capture states](../../internal/integrations/stravagateway/source_states_test.go) |
| Not required: delete/disconnect marker | [Capture states](../../internal/integrations/stravagateway/source_states_test.go), lifecycle cases above |
| Deferred or failed sources | [Capture states](../../internal/integrations/stravagateway/source_states_test.go); acceptance remains deferred |
| Activity JSON, streams JSON, retained recording | [Source reference preservation](../../internal/integrations/stravagateway/source_references_test.go) |
| Provider-confirmed and unverified authority | [Source references](../../internal/integrations/stravagateway/source_references_test.go) and lifecycle examples |
| Receipt, retry and redelivery | [Delivery service](../../internal/integrations/stravagateway/delivery_service_test.go), [PostgreSQL persistence](../../internal/storage/gateway/receipts_test.go) |
| Authenticated transport and recipient app | [Server examples](../../internal/integrations/stravagateway/server_test.go) |

- Source reads/import are deferred; no source-streaming client or new activity API is claimed by these examples.
- Move consumes generated UpsertActivity/DeleteActivity/Disconnect requests. The gateway maintains its existing legacy contract only for registrations that have not selected typed delivery.
- Fixture shapes follow [Strava's webhook reference](https://developers.strava.com/docs/webhooks/); boolean deauthorization is explicitly additional tolerated input.
