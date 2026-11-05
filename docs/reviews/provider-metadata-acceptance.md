# Verified late provider metadata

The first committed native descriptor remains immutable. If the same original later arrives with a verified archive relation and its selected recording has no linked metadata, the shared import uses the existing replacement sample/detail/summary/route and guarded publication stages. The old recording remains retained. The replacement identity is derived from the existing selected recording and incoming metadata hash, so retries reuse it. There is no new version counter, relation ledger, reconciliation workflow or aggregate publisher.

Only a byte-identical, owner-matching source is eligible. Native measurements keep their precedence; missing moving time, title and explicit context can gain provider evidence. User edits remain separate and win. An existing linked relation keeps precedence over conflicting later metadata, whose immutable object and archive report remain retained. Expected-selection guards reject deletion or another replacement. Duplicate native imports return the actual selected recording for downstream analysis and reports.

The archive parent continues to finalize once. A later missing relation requires one retained-source reprocessing pass before analysis; it does not start the standalone reprocessing workflow or its per-operation finalizer. Ordinary first imports with already-linked metadata do not create a replacement.

## Garmin relationship evidence

The owner's explicitly supplied export was inspected read-only on 2026-11-05. Its four activity-summary files contain 1,095 summaries. Identity-like fields include `activityId`, `uuidMsb`, `uuidLsb`, `deviceId` and parent activity IDs, but no original Filename, upload ID or original-content hash relation. The five UploadedFiles ZIP central directories contain 35,533 FIT, 26 TCX and two GPX members, with no mapping manifest. The fitness backup ZIP contains one FIT member. This inventory does not establish a summary-to-original relation.

Garmin summary association remains open. Start-time agreement, route similarity, a numeric filename stem or matching durations do not authorize a join. Garmin original decoding remains available without applying unverified provider edits. Byte-identical Garmin/Strava originals can use Strava's explicit CSV Filename relation once it arrives; that proves the Strava relation, not a Garmin summary identity.

## Validation scope

Mocked unit fixtures cover verified metadata, stale/wrong-source rejection, existing-relation precedence and duplicate selection. Workflow fixtures cover the reused output ordering and one subsequent analysis. Separate RAM-backed SQL fixtures cover both archive orders, preserved native observations/metrics, user edits, conflicting metadata, stable retries and deletion guards. The normal documentation/contracts hooks passed. The affected Go hook passed formatting, lint with zero issues and the full unit suite after style corrections. The separate full SQL suite passed against the committed PostgreSQL/PostGIS service on a 512 MiB RAM filesystem after correcting a fixture field type.

The owner-supplied archives provided twelve byte-identical virtual TCX originals. Private subset ZIPs retained the exact native bytes and Strava CSV records. Both import orders ran through authenticated tus and the real archive/ActivityImport DAG in an isolated Compose stack; its RAM database and Temporal storage were reset between orders. The primary application data and source archives were unchanged. All source files, tokens and detailed comparisons stayed outside Git.

- All four initial archive runs completed twelve items with no failed or skipped entries.
- Garmin-first initially had no virtual context. The later verified Strava relation filled all twelve titles, virtual contexts and missing moving durations with explicit provenance, without changing native distance, timer, elapsed, energy, elevation totals or average speed/heart rate/power/cadence. Fingerprints compared all 39,726 saved observations, including their normalized continuity fields, between old and replacement recordings.
- Strava-first produced the same verified metadata and native measurements. Its later Garmin import reused the twelve selected recordings without replacements. Garmin-first retained twelve old and twelve enriched snapshots, with only twelve activities.
- Replaying Garmin after enrichment preserved all selected recording IDs, normalized checksums, source hashes and observation fingerprints. Saved detail, analysis and route reads remained available with both workers stopped.
- Temporal histories for both orders showed one enclosing finalizer and one fitness publication per archive, with zero Activity or workflow-task failures. The late-metadata branch created twelve replacements only in Garmin-first; it created none in Strava-first.

This is native overlap acceptance for the twelve identified TCX sources, not a full-history, browser-parity or Garmin-summary completion claim.

The final read-only identity inspection also covered 33 non-wellness JSON exports across the other supplied domains and all seven ZIPs. Device backups, personal records, workouts, LiveTrack and media records contain their own IDs but no original-file/hash relation to activity summaries. The 26 TCX and two GPX originals expose only schema/creator links, with no Garmin activity ID or summary UUID link. No additional summary association can be established from these supplied inputs.
