# Database integration tests

Every test that queries PostgreSQL or PostGIS lives here, separate from source-adjacent unit tests. The `integration` build tag keeps this suite out of ordinary `go test ./...`, `mise run test:go`, hooks and unit CI, even when `MOVE_TEST_DATABASE_URL` is set. Pure recording identity/calculation tests stay beside their implementations; API, service and workflow units use mocked storage boundaries.

Shared database fixtures live in `internal/storage` beneath this directory. Go's internal-package boundary prevents unit packages elsewhere from importing them. The normal lint rules also reject database connection imports in unit tests and their shared helpers. Keep cases focused and reuse fixture/assertion helpers.

Run this suite on the separate SQL runner using the committed Compose `test-postgres` service. It uses pinned PostGIS and a 512 MiB tmpfs for the entire PostgreSQL data directory, with no persistent volume or published port. Start it in the same Compose project/network as the checks container, then run inside that checks container:

```sh
mise run test:integration
```

This task selects only `./tests/integration/...`, requires the test database, and runs without cached test results. Packages and cases run serially so isolated fixture schemas do not contend for the production migration lock; individual cases can still exercise concurrent transactions. The existing 90-second task deadline and 60-second per-package timeout remain unchanged. Each case uses an isolated schema and removes it afterward. Remove the test-postgres container when finished; its database disappears with the container. Application databases and uploads are never test fixtures.

Default CI remains database-free. Do not add these tests to the unit hook or substitute a disk-backed database on a runner that cannot provide tmpfs.
