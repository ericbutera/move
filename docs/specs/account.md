# Account

- Sign up or sign in through the configured OIDC hub (Authentik in the current deployment); the first sign-in creates the Move profile and returns to `/account`.
- `/account` shows the user's name, email and a **Connect Strava** button, or the saved connected athlete.
- **Connect Strava** opens Strava's permission screen. The authenticated API callback finishes the connection and redirects to the account page; failures offer another attempt there.
- Only the initiating user and browser can finish the connection. A short-lived Secure HttpOnly cookie binds the browser; the API still authenticates the gateway's JWT access token.
- Move saves browser authorization attempts separately from confirmed Strava connections; strava-integration owns OAuth, provider credentials and link activation.
- Registered Strava return URL: `SITE_URL` + `/api/account/strava/callback`. Connection remains unavailable until the strava-integration registration and mutual TLS are configured.
- Contracts: [browser API](../../contracts/openapi/openapi.json), [strava-integration](../../contracts/strava/gateway/v1/connections.proto). Verify Move's user/browser binding and connection decisions with mocked dependencies; trust Ent persistence and transactions.
- Open Account from the navigation's Account menu or Home shortcut. The profile comes from sign-in, and Strava is a separate connection action; no preference forms are shown without an owning API.

## Availability

- Account status and authorization remain unavailable when their required storage is missing. Status reads never repair storage or activate a connection.

## Disconnect Strava

- Show **Disconnect Strava** only for a connected athlete on `/account`.
- Authenticate the user, commit local deactivation before strava-integration calls or other cleanup, and preserve that deactivation if cleanup fails. Preserve saved activity history.
- Unlink only this application's user through the existing strava-integration `UnlinkConnection` contract; Move never acquires provider credentials or calls Strava directly.
- Verify the deactivation-before-cleanup rule and failure behavior with mocked dependencies; keep UI coverage focused on the connected-only action.
- Deactivation means the user's Strava connection, not their Move login. Disable the saved Strava connection and invalidate browser authorizations in one committed transaction; existing sync connection checks reject disabled connections.
- Retain the disabled mapping while cleanup is pending. Block reconnection until cleanup succeeds; expose pending cleanup on account status and allow retry. Clear only the disabled mapping after strava-integration unlink succeeds under the existing user lock, serializing cleanup with reconnect and repeat disconnect requests. No new schema is needed.

## Implemented disconnect flow

```mermaid
flowchart TD
    Account["Account: connected athlete"] --> Disconnect["Disconnect Strava"]
    Disconnect --> Local["Authenticate user; commit disabled connection<br/>and invalidate browser authorizations"]
    Local --> Cleanup["Lock user; unlink through strava-integration"]
    Cleanup -->|Success| Complete["Remove disabled mapping; permit reconnect"]
    Cleanup -->|Failure| Pending["Keep disabled; offer cleanup retry"]
    Pending --> Cleanup
```
