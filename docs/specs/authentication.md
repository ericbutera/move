# Authentication

- Browser -> separate oauth2-proxy gateway -> UI/API; Authentik remains the identity provider.
- Gateway owns authorization-code + PKCE, state/nonce, Secure HttpOnly cookie, token refresh and logout.
- Gateway forwards access tokens in X-Forwarded-Access-Token; APIs also accept standard Authorization: Bearer.
- APIs accept access tokens only; verify JWKS signature, issuer, audience, expiry and move:api scope.
- Health/readiness/version remain public; protected endpoints return 401 without a valid token.
- POST /api/auth/identity explicitly creates or updates the issuer + subject profile through Ent.
- GET /api/auth/current reads the existing profile; GET never provisions or repairs data.
- Keep owner identity explicit in services/repositories; no email account linking.
- Authentik Move Users permits Eric and move-test; no test-user administrator grants.
- No browser-session storage, login callback, client secret or refresh tokens in Go APIs.
- Initial users migration includes OIDC issuer/subject and their unique index; bootstrap never creates browser sessions.
- Unit tests cover profile synchronization and separate owner identities; live acceptance covers login/reload/logout and cookie-only API rejection.
- No activity importer in this slice.
- See the gateway [browser flow and appearance options](../../services/auth-gateway/README.md#browser-flow).
