# Strava app-upload JSON acceptance

The provider adapter recognizes the inspected app-upload metadata/data shape separately from the live integration's activity/streams bundle. It supplies native observations to the existing sample stage. Detail enrichment, summary derivation, routing, matching, fitness and optional outputs use the same DAG as other inputs. There is no new workflow, capture version, source rewrite or reconciliation mechanism.

## Supported boundary

- Indexed fields are validated before rows are read. Duplicate/unknown fields, mismatched row widths, unsupported table properties and mixed app/API envelopes fail explicitly.
- Decimal Unix seconds preserve the supplied nanoseconds without passing the absolute timestamp through float64. Source order remains unchanged. Missing coordinates/measurements remain absent; negative native speed sentinels do not become zero.
- Native timer, elapsed and override-distance declarations retain strava/app-upload provenance. The shared detail stage may fill moving time from the explicitly linked CSV SI column. Timer and moving time remain distinct.
- Pause markers retain their raw codes and timestamps. Markers fence sample continuity without guessing enum semantics, inventing FIT events or recalculating moving time.
- The original JSON remains byte-for-byte retained. Unknown JSON shapes and metadata-only CSV rows remain explicit per-item failures until their own adapters exist.

## Verification

The normal Go, documentation and generated-contract hooks passed. Unit fixtures are invented and use mocked storage boundaries. The separate full SQL suite passed against the committed PostgreSQL/PostGIS service on a 512 MiB RAM filesystem; no database test was added to unit-test execution.

On 2026-11-05, a private validation ZIP was assembled from two unchanged app-upload originals and their exact matching CSV values in the owner's read-only export. The input directory was supplied explicitly. The ZIP, originals, tokens, detailed database comparisons and screenshots stayed outside Git. This was a two-item native subset, not a full-history import.

The ZIP entered through authenticated tus upload and the real archive workflow in an isolated Compose stack, with its own RAM PostgreSQL, Temporal server and upload/archive storage. Both items completed, with zero failures or skipped items. Exact source SHA-256 and retained bytes matched. An independent decimal-timestamp comparison checked every saved observation and pause event against the original tables:

| Input | Observations | Pause events | Negative speed sentinels retained as missing | Route parts | Saved climbs |
| --- | --: | --: | --: | --: | --: |
| First app recording | 3,006 | 5 | 1 | 3 | 2 |
| Second app recording | 7,350 | 3 | 80 | 2 | 1 |

All 10,356 observations preserved their exact normalized time, coordinates, elevation, distance, speed and pause boundaries. Both recordings retained native elapsed/timer/distance totals and linked CSV moving-time provenance. Saved signals, climbs and cached previews became available. Matching/playback and laps completed empty; heart-rate zones were unavailable because these sources have no heart-rate observations and no applicable thresholds were configured.

Temporal histories recorded two activity imports, one enclosing finalizer and one fitness.publish-days Activity for the initial batch. Every execution completed, with zero Activity or workflow-task failures. Retrying the retained ZIP processed both items successfully while preserving their recording IDs, original hashes and normalized checksums. With both workers stopped, detail, analysis and route API reads still matched the saved outputs.

Pinned Docker browser acceptance used local OIDC and the auth-proxy origin on port 3001, with real API, map-tile and image responses. Native details, route maps, climbs and signals rendered at 1440 by 1000 in light mode and 390 by 844 in dark mode, with no page overflow or browser warnings/errors. Visible map canvas dimensions matched their containers; the desktop route filled its 1040 by 384 area. This establishes native app-upload rendering, not completion of the broader Bike page-parity checkpoint.

ING-21 remains open for metadata-only CSV publication. Multisession files, verified Garmin metadata association and full private-history acceptance retain their separate checklist scope.
