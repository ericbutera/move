# Test support

- Keep meaningful happy-path tests focused on one behavior.
- Use Testify assertions and standard `httptest`; keep reusable mocks and endpoint setup in `internal/test/helpers`.
- Build seeded synthetic users through `fixtures.New(seed).User(...)`.
- Override fields with fixture options; add activity builders with the activity model.
- Do not test observability, entry points, invalid configuration or framework CRUD.

- Gateway mocks use Testify `mock.Mock`, explicit call expectations and automatic expectation checks in test cleanup.
- Gateway handler tests cover request validation/mapping; delivery-service tests cover receipt ordering, redelivery and retry behavior.
