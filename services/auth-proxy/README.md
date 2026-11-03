# Authentication proxy

- Pinned OAuth2 Proxy owns OIDC login, PKCE/state/nonce, browser cookies, refresh and logout.
- Application requests pass through with or without a session. Forward an available access token in X-Forwarded-Access-Token; preserve client-supplied bearer tokens for API middleware.
- The UI router owns page access. API middleware independently validates JWT signature, issuer, audience, expiry and scope; it never authenticates browser cookies.
- Keep page allowlists and API authentication enforcement out of the authentication proxy. Compose and deployment settings must preserve this separation.
- UI and API have private upstreams; the authentication proxy remains the browser entrypoint.
- Native /ping and /ready are auth-proxy probes. Credentials arrive through environment secrets.
- Compose defaults to the [local test issuer](../local-oidc/README.md) with working development client/session values. Deployed environments provide their registered issuer, client ID, client secret, scopes, display name and cookie secret.

## Implemented browser flow

```mermaid
flowchart TD
    Browser["Browser"] --> Proxy{"Login, callback or logout?"}
    Proxy -->|"Yes"| Session["OAuth2 Proxy: OIDC and browser session"]
    Session --> Hub["Configured OIDC hub"]
    Hub -->|"Callback and session cookie"| Browser
    Proxy -->|"Application request"| Forward["Forward request and available access token"]
    Forward --> Route{"UI or API?"}
    Route -->|"UI"| Router{"Public route or signed in?"}
    Router -->|"Yes"| Page["Render page"]
    Router -->|"No"| Login["UI login page"]
    Login -->|"User chooses sign in"| Session
    Route -->|"API"| Middleware{"Valid access token and permitted user?"}
    Middleware -->|"Yes"| API["Run API handler"]
    Middleware -->|"No"| Denied["API authentication or authorization error"]
```

- The authentication proxy loads and refreshes a session when one exists; absence of a session does not block an application request.
- Use the pinned native configuration and validate it with the native binary when changing proxy settings.

## Appearance

- The OIDC hub owns provider selection and sign-in branding; Move contains no provider-specific auth adapters.
- Proxy branding options: `custom_sign_in_logo`, `banner`, `footer` and `custom_templates_dir`; see [page template options](https://oauth2-proxy.github.io/oauth2-proxy/configuration/overview/#page-template-options).
