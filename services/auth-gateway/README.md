# Auth gateway

- Pinned OAuth2 Proxy owns Authentik login, PKCE/state/nonce, cookie, refresh and logout.
- Forwards access tokens in X-Forwarded-Access-Token; APIs independently verify signatures and ignore cookies/identity headers.
- UI and API have private upstreams; only the gateway receives browser traffic.
- Native /ping and /ready are Kubernetes liveness/readiness probes.
- Credentials arrive through environment secrets; no credentials in YAML or images.
- Use the stable native configuration; pin the image and validate upgrades with the native binary.
- See [authentication](../../docs/specs/authentication.md).

## Browser flow

```mermaid
flowchart TD
    Browser["Browser"] -->|"Request + cookie, when present"| Gateway["OAuth2 Proxy"]
    Gateway --> Session{"Usable session?"}
    Session -->|"No: UI sign-in redirect"| Authentik["Authentik login"]
    Authentik -->|"Code via /oauth2/callback"| Callback["Gateway exchanges code for tokens"]
    Callback -->|"Encrypted Secure HttpOnly cookie"| Browser
    Session -->|"Yes"| Route{"Requested upstream"}
    Route -->|"UI"| UI["Next.js UI"]
    Route -->|"API + X-Forwarded-Access-Token"| API["Go API validates JWT"]
    API -->|"Issuer + subject"| Profile["Ent / PostgreSQL profile"]
    Gateway -.->|"Refresh access token when needed"| Authentik
```

- The gateway reads the cookie; Go verifies the token signature, issuer, audience, expiry and scope.
- Protected API requests without authentication return 401; the redirect above applies to UI requests.

## Appearance

- Proxy branding: `custom_sign_in_logo`, `banner` and `footer`; custom HTML through `custom_templates_dir`. See [page template options](https://oauth2-proxy.github.io/oauth2-proxy/configuration/overview/#page-template-options).
- The username/password screen belongs to Authentik; its [branding](https://docs.goauthentik.io/customize/branding/) supports logos, backgrounds and custom CSS.
- Move can share its visual identity across both; styling is deferred.
