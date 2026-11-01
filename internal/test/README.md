# Test support

- Test Move-owned business rules; trust frameworks, ORMs, generated clients and standard libraries.
- Skip mechanical HTTP/RPC mapping, headers, status codes and rendering/hook plumbing.
- Domain tests cover owned behavior using mocked repositories/clients; trust delegated implementations.
- Strava account and activity-delivery unit tests use the existing repository/client doubles and never open PostgreSQL. No unit test starts PostgreSQL.
- Skip transport/server wiring, TLS setup, generated-client forwarding and health/configuration probes; keep critical mappings as direct units with mocked clients.
- Strava-integration owns provider authorization tests; Move covers consumer binding and local connection persistence.
- Cover privacy and data-integrity decisions in domain units; trust SQL, ORM and transaction machinery. Future e2e tests will exercise complete persisted flows.
- Keep seeded synthetic data in `fixtures`; reusable Testify mocks and setup belong in `helpers`.
- Keep tests short, cover each rule once and avoid exhaustive permutations.
- Each test or table case has one explicit outcome assertion and a name describing that outcome.
- Reuse helpers for setup, mocks and rendering; build synthetic inputs with shared fixtures.
- Happy-path tests use `result, _ := operation()` instead of checking the unused error. Helpers may fail immediately when fixture construction cannot succeed.
- Keep assertions in the test body; helpers prepare or observe boundaries without bundling behavior checks.
- Keep fixtures limited to data the unit consumes. Mock repository operations and file-service page responses; do not reimplement database state or paging behavior in test support.
