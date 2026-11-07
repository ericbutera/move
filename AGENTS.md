# Move

- Read docs/TODO.md for current scope and docs/specs/activity-ingestion.md for the ingestion design.
- Treat warnings and notices as errors. Reuse existing components and services; keep functions cohesive and within the committed lint limits.
- Put business logic in server-side Go code. Keep validation, authorization, calculations, ranking/award policy and lifecycle decisions in the owning domain or service; use Ent for ordinary persistence.
- Never use SQL triggers or stored procedures. Do not implement application behavior in custom database functions. SQL may express data access, migrations, indexes and declarative constraints.
- Run development tools through mise inside Docker, using Move-owned build storage. Keep databases and uploaded data outside disposable build storage.
- Preserve unrelated changes and user data. Keep the primary host checkout on main; agent checkouts belong on Docker storage.
- Keep UI copy and public API descriptions free of internal implementation terminology.
- Keep HTTP requests, response envelopes and cursor serialization under internal/api/models, using the shared internal/api/pagination helpers. Use these same request models through handlers, services and repositories; do not create parallel ListQuery/UploadQuery DTOs or keep HTTP requests in domain packages. Keep domain data independent of API imports.
- All list pages use the shared numbered pagination control, including cursor-backed pages. Activity and admin lists share numbered API request parameters and response metadata. Reuse the shared pagination hook and helpers instead of page-specific navigation logic.
- Use one current Temporal DAG and preserve replay safety for active executions. Do not add legacy workflow branches, GetVersion gates or retired activity registrations. Manual uploads always require durable receipt tracking.
- Do not add manual parser, schema, normalization or projection version counters. Use retained-source identity, saved checksums and concrete completion/ownership guards. Database migration history and native format schema declarations remain authoritative.
- Regenerate contracts and models instead of editing generated files.
- Never commit private activity data, archives, database dumps or secrets.
- Follow the workspace policy for publishing draft PRs, checks and handoff. Run Go unit tests with `go test ./...`.
- Unit tests use mocked repository/database boundaries and small shared fixture/assertion helpers. Keep all tests that query a database under `tests/integration/` with the `integration` build tag; their database helpers belong under `tests/integration/internal/`. `test:go` and normal hooks never enable database tests based on environment variables. Run SQL cases separately with `test:integration` against the committed RAM-backed `test-postgres` service.
- Use Conventional Commits without scopes and linear history. Merge and deployment require user authorization.
- Remove task-owned containers and disposable scratch before handoff; preserve shared services, caches and user data.

- Move contains production data. Preserve populated databases, originals and user history. Reset only explicitly disposable development/test databases. The initial migration defines fresh installations; changes to populated environments require an explicitly authorized data-preserving rollout. Do not add speculative compatibility paths, automatic backfills or reconciliation machinery. Keep runtime retries, retained-source rebuilding and scoped replacement/deletion behavior.
