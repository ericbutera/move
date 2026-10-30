# Test support

- HTTP tests map parameters and responses through injected service mocks.
- Domain tests cover owned behavior using mocked repositories/clients; trust delegated implementations.
- Data tests cover custom query, mapping and transaction logic; do not test Ent inserts or generic CRUD.
- Keep seeded synthetic data in `fixtures`; reusable Testify mocks and setup belong in `helpers`.
- Keep tests short and focused; defer cross-layer scenarios to a dedicated end-to-end suite.
