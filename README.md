# Move

![All vibes — a mountain biker in a neon landscape](ui/public/social-preview.jpg)

Move is a Go and Next.js application with OIDC accounts and Temporal activity-import workflows. Manual FIT/GPX/TCX uploads retain their originals, decode into typed PostgreSQL/PostGIS recordings and expose saved owner-scoped summaries through list/basic detail screens.

Full-resolution observations are retained. Garmin/Strava ZIP history imports feed the same pipeline. Saved chart/lap/segment views feed the activity screens. Segment detail, comparison, race playback, personal standings, global top-ten leaderboards with KOM, earned achievements, cached previews and private heatmap tiles are described in the [surface contract](docs/specs/feature-surfaces.md). Uploaded segments are permanent; only their uploader may rename them. The [next work](docs/TODO.md) keeps implementation and rollout status distinct.

## Documentation

| Question | Source of truth |
| --- | --- |
| What works, where is data saved, and which stages come next? | [Activity ingestion contract](docs/specs/activity-ingestion.md) |
| How do maps work, and how could they scale later? | [Maps specification](docs/specs/maps.md) |
| What should happen next? | [Unfinished work](docs/TODO.md) |
| What is covered by unit tests and optional database checks? | [Activity test map](docs/testing/activity-summary.md) |
| What did the historical exports reveal? | [Dated history inspection](docs/reviews/activity-history-import.md) |
| How does session proxying work? | [Authentication proxy](services/auth-proxy/README.md) |

## Quickstart

The local stack includes a test OIDC provider and development client/session settings. No external account or credentials are required:

```sh
docker volume create move-build-storage
docker compose run --rm --no-deps devtools mise run dev:prepare
docker compose run --rm --no-deps devtools mise run maps:prepare
docker compose --profile app up -d
```

Open http://localhost:3001, choose sign in and submit any username. The local test issuer signs you in as Local Developer (developer@move.local). See [local sign-in](services/local-oidc/README.md) for issuer networking and optional external-provider settings.

Local services bind only to loopback:

| Service                  | Local address             |
| ------------------------ | ------------------------- |
| Application with sign-in | http://localhost:3001     |
| API                      | http://localhost:3020/api |
| PostgreSQL               | localhost:5432            |

PostgreSQL defaults to database move, user move and password move; POSTGRES_PASSWORD overrides the password. Open the UI on port 3001. Its API requests and sign-in use the same origin through the session proxy; the Next.js server is internal to Compose.

## Branch preview

In Woodpecker, use **ericbutera/move → Run pipeline**, select the branch and run without additional variables. Manual pipelines deploy to `https://move-preview.nibelheim.dev` after checks; main push releases deploy to production. Branches need the current release workflow. The newest open PR is also selected automatically every five minutes when its revision changes. Manual selections persist until that newest PR receives a different revision. Each deployment replaces disposable preview data; upload test rides after signing in with the existing Move account.

## Shared preview

Use [Move preview](https://move-preview.nibelheim.dev) to review changes against its persistent preview data. Every open same-repository PR revision is automatically selected through Woodpecker's trusted preview scheduler. The lightweight branch-push workflow records its provenance; the selected branch then passes the existing checks, publishes images and updates preview. The most recently updated pending PR is submitted last. Fork PRs do not deploy, and PR jobs receive no release credentials.

To deploy a branch manually, open [Move in Woodpecker](https://ci.nibelheim.dev/repos/10), choose **Run pipeline**, select the branch and run with no additional variables. Manual runs, including `main`, always target preview. They preserve its database and uploaded rides. A manual selection stays until another open PR revision is submitted. Main push releases continue targeting production.
