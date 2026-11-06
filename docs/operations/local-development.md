# Local development recovery

The API and both Temporal worker roles use the same Air source watcher. Changes to Go sources restart each process; imports already accepted by Temporal remain durable. Compose command or environment changes require recreating the affected services. After those configuration changes, run:

```sh
docker compose --profile app up -d --force-recreate api import-worker archive-worker ui
```

## Fresh-schema changes

This section applies only to explicitly disposable local development databases. Production contains imported user data and must not be reset through these instructions. The initial schema defines fresh installations; populated environments need an explicitly authorized data-preserving rollout. Editing initial SQL does not make Goose apply it again to an existing database. A running API against an older schema can return missing-column errors; stale workers can also reject newly registered workflows.

Reset the disposable local database when adopting a changed initial schema. This removes accounts, activities and generated rows. Original uploads, archive ZIPs and Temporal history remain on their existing volumes. Record any retained source paths needed for reimport before resetting.

First let running local imports and mutations finish, or explicitly terminate their known Temporal executions. Do not replay old executions against the empty database. Inspect running executions with:

```sh
docker compose exec temporal temporal --address localhost:7233 --namespace move workflow list --query 'ExecutionStatus="Running"'
```

For the default local database configuration:

```sh
docker compose --profile app stop api import-worker archive-worker ui
docker compose exec postgres dropdb -U move move
docker compose exec postgres createdb -U move move
docker compose run --rm --no-deps migration
docker compose --profile app up -d --no-deps api import-worker archive-worker ui
```

Sign in again at http://localhost:3001 and reimport the desired sources through the normal import entry points. The new account receives a new local identity, so old activity URLs no longer refer to current records. Do not remove upload/archive volumes or reset Temporal storage to perform this database reset.

Check the real activity detail page after imports settle: saved map previews and the interactive route, segment runs, climbs, signals and laps should render. Heart-rate zones require applicable configured thresholds; missing thresholds are an unavailable result, not a failed import.
