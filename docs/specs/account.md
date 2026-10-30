# Account

- Sign up or sign in through the configured OIDC hub (Authentik in the current deployment); the first sign-in creates the Move profile and returns to `/account`.
- `/account` shows the user's name, email and a **Connect Strava** button, or the saved connected athlete.
- **Connect Strava** opens Strava's permission screen. The authenticated API callback finishes the connection and redirects to the account page; failures offer another attempt there.
- Only the initiating user and browser can finish the connection. A short-lived Secure HttpOnly cookie binds the browser; the API still authenticates the gateway's JWT access token.
- Move saves browser attempts in `strava_user_authorizations` and confirmed links in `gateway_connections`; strava-integration owns OAuth, provider credentials and link activation.
- Registered Strava return URL: `SITE_URL` + `/api/account/strava/callback`. Connection remains unavailable until the gateway registration and mutual TLS are configured.
- Contracts: [browser API](../../contracts/openapi/openapi.json), [gateway](../../contracts/strava/gateway/v1/connections.proto). Verify Move's user/browser binding and connection decisions with mocked dependencies; trust Ent persistence and transactions.
- Open Account from the navigation's Account menu or Home shortcut. The profile comes from sign-in, and Strava is a separate connection action; no preference forms are shown without an owning API.

## Schema availability

- Account status and authorization require `gateway_connections` and `strava_user_authorizations`; API readiness must read both schemas, rather than report ready from a database ping alone.
- If a deployed database records an older migration as applied while gateway tables are absent, restore them with an additive forward migration. Preserve existing rows and version history; never rewind migration stamps or repair schema on a GET request.
