# Test support

- Test Move-owned business rules; trust frameworks, ORMs, generated clients and standard libraries.
- Skip mechanical HTTP/RPC mapping, headers, status codes and rendering/hook plumbing.
- Domain tests cover owned behavior using mocked repositories/clients; trust delegated implementations.
- Account and gateway unit tests use the existing repository/client doubles and never open PostgreSQL. Import storage tests that exercise SQL privacy, duplicate queries and locking are PostgreSQL integration tests.
- Strava-integration owns provider authorization tests; Move covers consumer binding and local connection persistence.
- Data tests cover owned privacy and atomicity rules in custom queries/transactions; skip generic CRUD.
- Keep seeded synthetic data in `fixtures`; reusable Testify mocks and setup belong in `helpers`.
- Keep tests short, cover each rule once and avoid exhaustive permutations.
