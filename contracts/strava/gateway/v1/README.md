# Gateway-owned delivery contract

- Exact source: [delivery.proto at de989e219da27f9bf28b8ea9983e6c6a5343723a](https://github.com/ericbutera/strava-integration/blob/de989e219da27f9bf28b8ea9983e6c6a5343723a/contracts/strava/gateway/v1/delivery.proto).
- Contract owner and semantics: [gateway app-delivery spec](https://github.com/ericbutera/strava-integration/blob/de989e219da27f9bf28b8ea9983e6c6a5343723a/docs/specs/app-delivery.md).
- Consume this canonical source without local message/enum changes; coordinate changes with the gateway thread.
- Generate local Go bindings with `mise run move:sdk`; the original protobuf package and service name remain unchanged.
- Authorization consumes [connections.proto at d024d927e71e9cbf740918400f73976d5c7bfc69](https://github.com/ericbutera/strava-integration/blob/d024d927e71e9cbf740918400f73976d5c7bfc69/contracts/strava/gateway/v1/connections.proto), published in [gateway PR #16](https://github.com/ericbutera/strava-integration/pull/16). The file is unchanged; ConfirmAuthorization is required before saving an active mapping.

- Typed activity delivery adds the gateway-owned `activity_delivery.proto` contract: generated UpsertActivity/DeleteActivity/Disconnect methods with distinct request and response types. Exact source: [activity_delivery.proto at 87b9ff0ee284f38244b3fb4b7d2e98e13857e85c](https://github.com/ericbutera/strava-integration/blob/87b9ff0ee284f38244b3fb4b7d2e98e13857e85c/contracts/strava/gateway/v1/activity_delivery.proto), in gateway [PR #13](https://github.com/ericbutera/strava-integration/pull/13).

- Retained-file reads use the unchanged [sources.proto at 678c4be5c9e6c10710f362672e24b408b46d345c](https://github.com/ericbutera/strava-integration/blob/678c4be5c9e6c10710f362672e24b408b46d345c/contracts/strava/gateway/v1/sources.proto). Reads are scoped to the authenticated application and user; Move does not acquire provider data.
