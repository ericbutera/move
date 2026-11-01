# Move UI

- Homepage, configurable OIDC sign-in/out, identity display and theme controls.
- Health/readiness routes support Kubernetes probes.
- Import each Bike feature screen only with its saved-data/API slice.
- [Current scope](../docs/TODO.md): shell, account and Add activity for a single original file.
- Run dependencies, checks and builds through Docker/mise.
- Use `useApi()` for typed `useQuery`, `useInfiniteQuery` and `useMutation` calls backed by the generated OpenAPI contract; keep the raw transport inside `lib/apiClient.ts`.
- Invalidate affected reads with the client’s `queryOptions` so filters and pages share the same operation key.
- The shared `app/template.tsx` requires authentication by default; `lib/routeAccess.ts` declares Home, login and logout public. New pages inherit the guard automatically. Feature screens do not repeat auth checks or receive user IDs.
- `UserDataBoundary` in `Providers` cancels and clears private queries before showing a different account. Public pages remain usable while identity loads; the router template remounts page controls on navigation.
- Route groups organize public and personal screens without changing URLs. API middleware owns API authentication; the gateway handles OIDC sessions and token forwarding without page/API access rules.
- Identity synchronization remains a cached POST query with automatic retries disabled; refresh it through `CURRENT_USER_QUERY_KEY`.
- `ErrorNotifications` in `Providers` hosts React Hot Toast; shared query/mutation callbacks render `ApiErrorMessage`, including field validation details. Keep request errors out of page markup; keep successful upload confirmation local to the form.
