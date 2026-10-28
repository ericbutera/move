# Test support

- Keep meaningful happy-path tests focused on one behavior.
- Use Testify assertions and standard `httptest`; keep repeated endpoint setup local to its test package.
- Build seeded synthetic users through `fixtures.New(seed).User(...)`.
- Override fields with fixture options; add activity builders with the activity model.
- Do not test observability, entry points, invalid configuration or framework CRUD.
