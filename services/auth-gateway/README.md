# Auth gateway

- Pinned OAuth2 Proxy owns login through the configured OIDC hub, PKCE/state/nonce, cookie, refresh and logout.
- Forwards access tokens in X-Forwarded-Access-Token; APIs independently verify signatures and never authenticate session cookies or identity headers.
- UI and API have private upstreams; only the gateway receives browser traffic.
- Native /ping and /ready are Kubernetes liveness/readiness probes.
- Credentials arrive through environment secrets; no credentials in YAML or images.
- Use the stable native configuration; pin the image and validate upgrades with the native binary.
- Configure issuer, client registration, scopes and display name through environment; see [provider configuration](../../docs/specs/authentication.md#provider-configuration).
- Configure multiple upstream methods in the hub; Move contains no provider-specific auth adapters.

## Browser flow

```mermaid
flowchart TD
    Browser["Browser"] -->|"Request + cookie, when present"| Gateway["OAuth2 Proxy"]
    Gateway --> Session{"Usable session?"}
    Session -->|"No: UI sign-in redirect"| Hub["Configured OIDC login hub"]
    Hub -->|"Optional upstream sign-in"| Providers["Google / other configured providers"]
    Providers -->|"Identity"| Hub
    Hub -->|"Code via /oauth2/callback"| Callback["Gateway exchanges code for tokens"]
    Callback -->|"Encrypted Secure HttpOnly cookie"| Browser
    Session -->|"Yes"| Route{"Requested upstream"}
    Route -->|"UI"| UI["Next.js UI"]
    Route -->|"API + X-Forwarded-Access-Token"| API["Go API validates JWT"]
    API -->|"Issuer + subject"| Profile["Ent / PostgreSQL profile"]
    Gateway -.->|"Refresh access token when needed"| Hub
```

- The gateway reads the cookie; Go verifies the token signature, issuer, audience, expiry and scope.
- Protected API requests without authentication return 401; the redirect above applies to UI requests.

## Appearance

- Proxy branding: `custom_sign_in_logo`, `banner` and `footer`; custom HTML through `custom_templates_dir`. See [page template options](https://oauth2-proxy.github.io/oauth2-proxy/configuration/overview/#page-template-options).
- The hub owns provider selection and its sign-in screen; configure its branding separately.
- Move can share its visual identity across both; styling is deferred.
