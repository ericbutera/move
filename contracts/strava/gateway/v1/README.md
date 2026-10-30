# Gateway-owned delivery contract

- Exact source: [delivery.proto at de989e219da27f9bf28b8ea9983e6c6a5343723a](https://github.com/ericbutera/strava-integration/blob/de989e219da27f9bf28b8ea9983e6c6a5343723a/contracts/strava/gateway/v1/delivery.proto).
- Contract owner and semantics: [gateway app-delivery spec](https://github.com/ericbutera/strava-integration/blob/de989e219da27f9bf28b8ea9983e6c6a5343723a/docs/specs/app-delivery.md).
- Consume this canonical source without local message/enum changes; coordinate changes with the gateway thread.
- Generate local Go bindings with `mise run move:sdk`; the original protobuf package and service name remain unchanged.
- Only delivery is consumed here; connection/source RPCs stay gateway-owned and inactive in this slice.

- Typed activity delivery adds the gateway-owned `activity_delivery.proto` contract: generated UpsertActivity/DeleteActivity/Disconnect methods with distinct request and response types. Exact source: [activity_delivery.proto at 87b9ff0ee284f38244b3fb4b7d2e98e13857e85c](https://github.com/ericbutera/strava-integration/blob/87b9ff0ee284f38244b3fb4b7d2e98e13857e85c/contracts/strava/gateway/v1/activity_delivery.proto), in gateway [PR #13](https://github.com/ericbutera/strava-integration/pull/13).
