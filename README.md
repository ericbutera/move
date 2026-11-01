# Move

- A site shell, OIDC user accounts and original activity-file intake using Go, Huma/Echo, Ent, Temporal and Next.js.
- [Current scope](docs/TODO.md) · [Database](docs/database.md) · [Authentication gateway](services/auth-gateway/README.md).

## Intake

- Manual single upload: Add activity → upload → manual workflow → shared activity import → save original in object storage → create activity record.
- Bulk upload: full account export ZIP → bulk workflow → Garmin or Strava workflow → shared activity import for each extracted file. Extraction is not implemented.
- Strava integration: fetch activity JSON workflow → shared activity import. Fetching and connect/disconnect/upsert operations are placeholders.
- Originals are retained for future reprocessing. Files are staged durably before enqueueing so file bytes never enter Temporal history.
- No parsing, activity views, import outcomes or import history are implemented.

## Development

- Configure OIDC issuer, audience and gateway credentials, then start the local stack with the installed Docker CLI:

```sh
docker volume create move-build-storage
docker compose run --rm --no-deps devtools mise run dev:prepare
docker compose --profile app up -d
```

- Open http://localhost:3021. Use Add activity to upload one FIT, GPX or TCX file smaller than 50 MB.
- Run development tools inside Docker through the tasks in mise.toml and ui/mise.toml. Compose, image builds and CI select `MISE_ENV=docker` to load tool pins and build-storage paths from mise.docker.toml; entering the source directory on the host leaves its shell environment alone.
- Stop the stack with docker compose --profile app down; persistent account, upload and Temporal data are preserved.
