# Authentication

- Browser -> separate oauth2-proxy gateway -> UI/API; the OIDC login hub is deployment configuration.
- Gateway owns authorization-code + PKCE, state/nonce, Secure HttpOnly cookie, token refresh and logout.
- Gateway forwards access tokens in X-Forwarded-Access-Token; APIs also accept standard Authorization: Bearer.
- APIs accept access tokens only; verify JWKS signature, issuer, audience, expiry and move:api scope.
- Health/readiness/version remain public; protected endpoints return 401 without a valid token.
- POST /api/auth/identity explicitly creates or updates the issuer + subject profile through Ent.
- GET /api/auth/current reads the existing profile; GET never provisions or repairs data.
- Keep owner identity explicit in services/repositories; no email account linking.
- Current deployment permits Eric and move-test; no test-user administrator grants.
- No browser-session storage, OIDC login callback, client secret or refresh tokens in Go APIs.
- Initial users migration includes OIDC issuer/subject and their unique index; bootstrap never creates browser sessions.
- Unit tests cover profile synchronization and separate owner identities; live acceptance covers login/reload/logout and cookie-only API rejection.
- No activity importer in this slice.
- See the gateway [browser flow and appearance options](../../services/auth-gateway/README.md#browser-flow).

## Provider configuration

- Keep one trusted OIDC hub per deployment; configure multiple upstream sign-in methods in that hub, without Move provider adapters.
- Any compatible hub may replace the current deployment’s Authentik; Google and other sign-in choices belong to hub configuration.
- API trust: `OIDC_ISSUER_URL`, `OIDC_AUDIENCE`, `OIDC_REQUIRED_SCOPE`.
- Gateway registration: `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET`, `OIDC_SCOPES`; callback is `/oauth2/callback`.
- Public UI/gateway label: `OIDC_PROVIDER_NAME`; an unset label uses generic sign-in text.
- Hub must issue RS256 JWT access tokens for the configured API audience/scope, with subject, email and verified-email claims; API tokens are not external provider tokens or ID tokens.
- OAuth2 Proxy’s [multi-provider support is incomplete](https://oauth2-proxy.github.io/oauth2-proxy/configuration/providers/); keep upstream provider selection at the hub.
- Google user access tokens are [opaque](https://docs.cloud.google.com/docs/authentication/token-types#user_access_tokens); a hub issues the JWT accepted by Move after Google sign-in.
- Verify generic/configured login labels and owning UI/Compose gates; live hub/provider setup requires its own credentials.
