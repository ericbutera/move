# Strava integration contract

Authoritative source: [ericbutera/strava-integration at 426abb6d9dc2e501e4ce1164871c45adc60dd638](https://github.com/ericbutera/strava-integration/tree/426abb6d9dc2e501e4ce1164871c45adc60dd638/contracts/strava/gateway/v1), introduced by [service PR 24](https://github.com/ericbutera/strava-integration/pull/24).

The four protobuf files are copied from that revision without consumer-owned wire changes. Generate local Go bindings with `mise run strava:generate` inside Docker; `strava:check` verifies formatting, protobuf lint and generated freshness through prek. Provider HTTP credentials and the Strava API SDK remain in the separate service.

The [integration contract](../../docs/strava-integration.md) owns Move behavior and activation requirements.
