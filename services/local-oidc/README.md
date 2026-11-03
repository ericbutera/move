# Local sign-in

Compose runs a pinned [mock-oauth2-server](https://github.com/navikt/mock-oauth2-server/tree/6.1.1) for local development. It provides OIDC discovery, JWKS, signed JWTs, Authorization Code with PKCE and refresh tokens. Production deployment does not include this service.

The browser and containers use the same issuer: http://move-oidc.localhost:3022/move. Docker supplies that network alias; browsers resolve the localhost subdomain to loopback. Only loopback port 3022 is published. The API validates signatures, issuer, move-local audience, email verification and move:api scope through its existing verifier.

Open http://localhost:3001, choose sign in and submit any username on the test issuer's form. The fixture consistently represents Local Developer (developer@move.local); it requires no real provider account or password. The fixture's client/cookie values are development defaults, not production credentials.

OIDC_ISSUER_URL, OIDC_AUDIENCE, OIDC_CLIENT_ID, OIDC_CLIENT_SECRET, OIDC_SCOPES, OIDC_PROVIDER_NAME and AUTH_COOKIE_SECRET remain configurable for a separately registered provider. Use the same issuer URL from browsers and containers, include the API audience and move:api scope in access tokens, and allow http://localhost:3001/oauth2/callback on that client registration. Do not reuse the local fixture values for production.

Prepare the build-storage directories through the owning dev:prepare task before starting the stack. Compose waits for the issuer's native /isalive health endpoint before starting API/session proxy discovery.
