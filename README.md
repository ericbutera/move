# Move

- Personal activity tracking with Go, Huma/Echo, Ent, Temporal and Next.js.
- [Progress](docs/TODO.md) · [Specs](docs/specs/README.md) · [Architecture](docs/specs/architecture.md) · [Imports](docs/imports.md).

## Development

- Edit source on the host; run development tools inside Move's Docker environment.

```sh
docker compose run --rm --no-deps devtools bash
# Inside the container:
mise tasks
```

- Task descriptions and options live in [mise.toml](mise.toml) and [ui/mise.toml](ui/mise.toml).
- Use Move-owned storage; PostgreSQL and uploads remain separate from disposable build caches.
- Configure authentication through [environment settings](docs/specs/authentication.md#provider-configuration); infrastructure lives outside this repository.
