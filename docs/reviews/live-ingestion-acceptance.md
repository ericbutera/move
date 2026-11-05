# Live ingestion acceptance

This record separates actual retained-source → Temporal DAG → PostgreSQL → API evidence from unit fixtures and presentation checks. It does not establish full-history ingestion or visual identity with Bike.

## Environment and scope

The 2026-11-04/05 run used Move `03cf9a9` in an isolated Compose stack, the current fresh-install schema, the committed PostgreSQL 17/PostGIS 3.6 image with a 512 MiB RAM filesystem, a separate Temporal namespace/server and separate uploads/archive storage. The real local map renderer and local OIDC provider were used. The ordinary local application database and the owner's private archive directories were untouched.

All ten owner-approved originals under `data/rides` and all 18 definitions under `data/segments` entered through authenticated HTTP uploads. Retained SHA-256 values, original bytes and sample counts were checked against the committed fixture manifest. No mocked Activity implementations or API responses were used.

## Native sources and saved outputs

| Original | Observations | Matched efforts | Climbs | Display route vertices |
| --- | --: | --: | --: | --: |
| 2020 - VST - Saplings trophy.fit | 3,159 | 0 | 0 | 3,158 |
| activity_23658767714.tcx | 6,763 | 10 | 7 | 6,763 |
| chickenleg_5.fit | 19,894 | 11 | 14 | 19,893 |
| City Climbing 5k.fit | 19,474 | 17 | 22 | 19,473 |
| Full_stop.fit | 13,114 | 9 | 12 | 13,113 |
| Lumberjack_100.fit | 35,797 | 0 | 17 | 35,794 |
| Marquette_South_II.gpx | 14,737 | 0 | 9 | 14,737 |
| Palmer.fit | 17,210 | 0 | 27 | 17,209 |
| unmarked_01.fit | 11,824 | 3 | 8 | 11,823 |
| unmarked_02.fit | 15,683 | 3 | 15 | 15,682 |

The 157,655 source observations produced all 53 expected matched windows across the 180 ride/definition pairs. Activity grouped-result and run pages agreed with the independently reviewed `data/segment-matches.json` windows. Lumberjack retained three route parts with 35,794 display vertices.

Segment effort pages exposed all 53 timed attempts with competition ranks. The saved comparison endpoint supplied 9,639 playback points with ordered time/progress, exact start/end progress and duration, the per-effort point bound and caller selection order preserved. A separate chronological running-best calculation agreed with all 24 saved awards: 15 first efforts, seven personal bests and two matched bests. Exact-time tie ordering and deletion still require their separate acceptance cases.

Both workers were stopped and all ten analysis responses and all 53 comparison reads remained usable. Serving those outputs did not need an active producer.

## Durable handoff and retained-source reruns

- Renaming City Climbing and uploading it while both workers were stopped created a durable queued receipt. Restarting the API preserved the receipt; starting the workers completed it without creating a second activity or recording.
- Explicitly reprocessing the retained City source replaced its selected recording while preserving activity identity, SHA-256, summary metrics, 17 matched efforts and 22 climbs. The other nine selected recordings were unchanged.
- Explicit test heart-rate thresholds made City's zone output ready on reprocessing. Before thresholds were configured, unavailable zones were the expected result.
- A generated Strava-shaped archive with 1,000 distinct, two-sample, GPS-free TCX originals was uploaded through tus. An API restart between the two PATCH requests preserved the exact saved offset, and completion started the real bulk DAG. This is synthetic batch/publication evidence, not a full-history or native-file throughput benchmark.

## Batch publication and actual database work

The 1,000-item Strava-shaped archive completed with 1,000 processed, zero failed and zero skipped items in 1,704 seconds on the local isolated stack. Every original remained readable with its expected SHA-256 after the extraction workspace was removed. The selected rows contained 1,000 distinct sources, 2,000 observations, the expected 1,000 m / 60 s native totals and completed empty matching results for every item.

Temporal execution histories showed:

- 1,000 shared `activity.import`, 1,000 enrichment and 1,000 matching executions.
- Twenty bounded archive page runs, including nineteen continue-as-new transitions.
- One `import.finalize`, one `fitness.update` and one segment-publication traversal.
- Exactly one `fitness.publish-days` Activity. Finalization did not recreate any item load and did not start `fitness.rebuild`.
- One activity-achievement traversal over the 1,010 selected activities, in 41 bounded page runs.

All batch executions reached completed or continued-as-new states. A sampled import history recorded `UnhandledCommand` when its abandoned enrichment child completed while the parent was closing; the next workflow task completed without rescheduling Activities. The run was not free of workflow-task retries.

PostgreSQL tuple counters, captured before and after the batch with no other imports or SQL suites using that database, showed:

| Table                 | Inserts | Updates | Deletes |
| --------------------- | ------: | ------: | ------: |
| activities            |   1,000 |   5,000 |       0 |
| activity_loads        |   1,000 |       0 |       0 |
| fitness_state         |       0 |   4,003 |       0 |
| fitness_daily         |     309 |       0 |     309 |
| activity_achievements |   1,000 |      10 |       0 |
| segment_match_results |  18,000 |  18,000 |       0 |
| segment_standings     |      53 |       0 |      53 |
| segment_awards        |      24 |       0 |      24 |

Fitness daily rows did not change during individual imports; the final publication replaced the 309-day affected suffix once. The resulting January 1 row counted all 1,000 activities. The counters expose actual writes; a single logical publication does not mean every write is necessary.

After the status-write correction, a fresh ten-item Strava-shaped batch against the same database completed with zero activity-row updates and three fitness-state updates, while retaining one fitness publication and ten new activity loads. This confirms the no-op write reduction through the real DAG. It is not a second 1,000-item benchmark.

A Garmin-shaped archive then replayed all ten native ride fixtures across two nested uploaded-file ZIPs. It processed ten with no failures or skips, retained all existing activity/selected-recording identities, and preserved checksums, summary metrics, all 53 efforts and all 131 climbs. City's explicit reprocessing selection survived that duplicate-source replay. This exercises Garmin's archive entry path; it does not establish private Garmin summary-metadata correctness.

## Finding and correction

Every successful view, matching, fitness, climb and heart-rate-zone stage wrote its activity error column even when the value was already null. During the batch this produced approximately five avoidable activity-row updates per item.

The existing guarded status update now adds `IS DISTINCT FROM` for the requested value. Real failure transitions and clearing a previous failure still write; repeating the current status does not write a new PostgreSQL row. The selected-recording, owner, checksum and deletion guards remain in the same statement. The focused regression belongs in the separately tagged PostgreSQL integration suite, with shared fixture setup and tuple-identity assertions.

Fitness-state creation now uses Ent’s actual `DO NOTHING` conflict action instead of `Ignore()`, which assigns existing columns to themselves. Dirty-date calculation keeps the existing owner lock but skips an update when the earliest pending date and cleared error are already correct. SQL cases cover unchanged tuple identity, an earlier boundary, clearing a failure and repeated completed publication.

The test Postgres service uses a 256 MiB WAL target and compresses full-page WAL images within its existing 512 MiB RAM filesystem. Repeated suites otherwise exhausted that filesystem under the default 1 GiB WAL budget; a 128 MiB target also caused frequent-checkpoint diagnostics. PostgreSQL documents that [WAL compression preserves recovery correctness](https://www.postgresql.org/docs/17/runtime-config-wal.html#GUC-WAL-COMPRESSION). This changes disposable test storage only.

## Still required

- Exercise the optional private Strava/Garmin archives and resolve known unsupported input shapes; neither archive belongs in Git.
- Extend the native award calculation to exact-time ties, replacement/deletion and provider-order acceptance.
- Validate actual activity detail, segment comparison and race playback in Bike's layout, both themes and responsive sizes. API correctness and the earlier synthetic browser pass do not establish that parity.
- Exercise failure/recovery boundaries beyond the API restart and stopped-worker handoff recorded here, including renderer failure and cancellation.

The owning checklist remains [docs/TODO.md](../TODO.md), particularly ING-15 through ING-25. Keep existing named stages and compact retained-source references; this evidence does not call for a coordinator, versions or background reconciliation.
