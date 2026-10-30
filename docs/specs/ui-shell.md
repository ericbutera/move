# UI shell

- Pages: Home, Account, login and gateway logout redirect. [Navigation](navigation.md) owns the enabled menu destinations.
- Operational routes: health and API-backed readiness.
- Retain identity display, theme controls, runtime config and request context.
- Identity comes from the existing authenticated profile endpoint; no activity API calls.
- Remove unsupported feature routes and their unused components, clients, fixtures, assets and packages.
- Pull feature UI from Bike only when its saved-data/API slice is implemented.
- Verify Move business behavior with focused units and UI gates; treat browser popovers and OIDC framework plumbing as supported library behavior.
- Centralize typed Fishery builders in `ui/tests/fixtures`; reset sequences per test and keep mocks in `ui/tests/helpers`.
- Enforce complexity <= 10, <= 40 nonblank/noncomment lines per function, <= 150 per file, nesting <= 3 and <= 3 parameters across UI TypeScript.
- Keep pages/components as composition; separate metadata, theme, HTTP errors and owner-cache lifecycle.
- Use next-themes for theme persistence, system preference and initial theme application.
- Supply API config through React context; serialize request context once; keep server environment reads in server modules.
