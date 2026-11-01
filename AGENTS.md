# Move

- Read docs/TODO.md for current scope and docs/specs/activity-ingestion.md for the ingestion design.
- Treat warnings and notices as errors. Reuse existing components and services; keep functions cohesive and within the committed lint limits.
- Run development tools through mise inside Docker, using Move-owned build storage. Keep databases and uploaded data outside disposable build storage.
- Preserve unrelated changes and user data. Keep the primary host checkout on main; agent checkouts belong on Docker storage.
- Keep UI copy and public API descriptions free of internal implementation terminology.
- Regenerate contracts and models instead of editing generated files.
- Never commit private activity data, archives, database dumps or secrets.
- Follow the workspace policy for publishing draft PRs, checks and handoff. Run Go tests with `go test ./...`.
- Use Conventional Commits without scopes and linear history. Merge and deployment require user authorization.
- Remove task-owned containers and disposable scratch before handoff; preserve shared services, caches and user data.
