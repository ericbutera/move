# Move

- Personal activity tracking with Go, Huma/Echo, Ent, Temporal and Next.js.
- [Progress](docs/TODO.md) · [Specs](docs/specs/README.md) · [Architecture](docs/specs/architecture.md) · [Imports](docs/imports.md).

## Development

- From this directory, with Docker running and [authentication settings](docs/specs/authentication.md#provider-configuration) configured:

```sh
mise run compose:up
```

- Open http://localhost:3021. The task prepares Move storage and starts the application, PostgreSQL, migrations, Temporal and import-worker with uploads enabled.
- Stop the stack with `mise run compose:down`; persistent PostgreSQL, upload and Temporal data are preserved. Strava intake remains separate and opt-in.
- These host launchers use the installed Docker CLI. All development tools, dependencies and builds run in containers; host tool installation stays disabled.
- For other development tasks, enter the tooling container:

```sh
docker compose run --rm --no-deps devtools bash
# Inside the container:
mise tasks
```

- Task descriptions and options live in [mise.toml](mise.toml) and [ui/mise.toml](ui/mise.toml).
- Use Move-owned storage; PostgreSQL and uploads remain separate from disposable build caches. The [initial database baseline](docs/database.md) requires a fresh database.
