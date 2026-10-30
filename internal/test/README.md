# Test support

- Test Move-owned business rules; trust frameworks, ORMs, generated clients and standard libraries.
- Skip mechanical HTTP/RPC mapping, headers, status codes and rendering/hook plumbing.
- Domain tests cover owned behavior using mocked repositories/clients; trust delegated implementations.
- Account and gateway unit tests use the existing repository/client doubles and never open PostgreSQL. No unit test starts PostgreSQL.
- Strava-integration owns provider authorization tests; Move covers consumer binding and local connection persistence.
- Cover privacy and data-integrity decisions in domain units; trust SQL, ORM and transaction machinery. Future e2e tests will exercise complete persisted flows.
- Keep seeded synthetic data in `fixtures`; reusable Testify mocks and setup belong in `helpers`.
- Keep tests short, cover each rule once and avoid exhaustive permutations.
