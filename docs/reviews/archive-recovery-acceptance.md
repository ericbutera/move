# Native archive recovery acceptance

The isolated 2026-11-05 run uses the complete Strava activity history: all 1,127 exact originals and the complete activity CSV from the owner-supplied extracted export. Non-activity account data is outside this history ZIP. All 18 owner-approved segment definitions entered through the ordinary API. Private source bytes and detailed reports remain outside Git. The normal local database is untouched.

The fresh stack uses the committed Compose service images and current schema, with an isolated 8 GiB RAM-backed PostgreSQL filesystem and separate Temporal/upload/archive storage. This is connected acceptance of the requested import/recovery behavior, separate from mocked unit tests and the ordinary SQL suite.

## Preview queue finding and correction

The ordinary importer selected 61 activities before an explicit cancellation. The enclosing workflow cancelled and skipped aggregate publication; fitness daily rows remained empty. Abandoned enrichment children continued their accepted work. The serialized renderer accumulated concurrent preview RPCs; measured RPC duration grew beyond 70 seconds while individual snapshots took roughly four seconds. Its first 106 snapshots accumulated 8,502.87 seconds of queue wait. No preview deadline failure was observed in this prefix.

The existing preview Activity now runs on a dedicated Temporal task queue with one execution slot per import-worker process. Both ordinary enrichment and explicit map rebuilds use it. Queued work waits durably before its execution timeout begins. The import DAG, independent output stages and single enclosing finalizer remain unchanged.

The candidate's retained-ZIP retry produced another 176 snapshots while renderer queue depth stayed zero at the sampled observations, with one render in flight. Their cumulative renderer queue wait was under 0.01 seconds. Temporal held the excess work: 195 pending previews with approximately nine minutes of backlog age at the later observation. Individual snapshot RPCs stayed near their four-second render duration. This bounds concurrency per worker process; multiple import-worker replicas would each supply one slot.

## Recovery evidence

- Cancellation reached a terminal cancelled state, removed its exact extraction workspace, retained the source ZIP and skipped the enclosing aggregate publication. Accepted enrichment children drained.
- The ordinary retained-source retry endpoint started a new run under the same archive workflow identity.
- All 61 previously selected activity IDs, recording IDs, complete recording headers, sample counts, observation digests and raw route digests remained unchanged after replay.
- A separate reader verified 281 completed sources against the exact retained bytes and linked metadata: 2,175,669 observations, 260 sessions, 345 laps and 4,120 events. It checked source hashes, saved recording checksums and fresh decoder-to-storage equality. This is storage/replay evidence using the production decoders, not an independent proof of decoder arithmetic.
- A graceful import-worker restart with the durable preview backlog preserved both queues and resumed ingestion and rendering without restarting the archive.

## Full core import result

The retained-ZIP retry finished with an explicit partial result: 1,132 entries, 1,130 processed, two failed and none skipped. Twenty-one processed entries repeated native content, leaving 1,109 unique activities. The two older FIT failures remain unsupported malformed field-width inputs; they were reported individually, not silently accepted. The exact retained ZIP checksum was unchanged, and the completed run removed its extraction workspace.

Fresh decoding of every completed retained source and its linked metadata matched the saved checksum, summary, type fields and full observations: 4,895,737 observations, 1,003 sessions, 3,547 laps and 9,358 events. This verifies decoder-to-storage fidelity; the native SDK fixtures and reviewed matching matrix remain the separate arithmetic/matching references.

Independent SQL window calculations matched all 1,036 saved standings and 138 chronological awards, including their denormalized owner/activity/recording/timing facts. Segment totals, best times and activity achievement totals matched the generated facts. All selected recordings had completed matching/playback summaries and saved signal, climb and heart-rate-zone completion rows; unavailable inputs retain their own availability states.

Temporal recorded one completed import finalizer and one fitness update, with exactly one scheduled fitness publication and no fitness rebuild workflow. PostgreSQL recorded 2,930 inserts into daily fitness, with zero updates and zero deletes. Independent daily aggregation and recurrence calculations matched every saved day, including rest days and activity/estimated counts. Optional previews had 676 saved images at this observation and continued independently.

## Still open

The preview backlog, full saved API/browser pass, Bike comparison, Garmin summary identity and malformed-FIT support remain open. The completed core import does not establish rendered-screen parity. The native run rejected two older FIT files with malformed field-width diagnostics and exposed PostgreSQL deadlocks between load publication and recording-first analysis writers. Load publication now acquires its verified recording before the selected activity, following the existing analysis writer order. The integration fixture checks that the recording is already locked when selection begins and that an altered recording checksum cannot publish a load. The remainder of the native core import completed without another observed load/analysis deadlock after the correction. The initial run also recorded workflow-task command retries; distinguish those from Activity failures.

Finish the preview drain, saved API/browser reads, input gaps and Bike comparison before closing the full-history checkpoint.

The related sport-edit interleaving now has an integration fixture: an edit completes while climb publication holds its recording guard but has not yet locked the selection. The stale climb calculation is discarded. All derived writers use the same no-key-update lock strength, preserving writer serialization while allowing foreign-key reference checks. This deterministic SQL concurrency fixture supplements the native core-import evidence above.

## Native map-style finding

A later native preview failed because the dark basemap referenced `circle-11`, which is absent from its configured OpenFreeMap sprite sheet. The sheet supplies `circle_11`. Move now uses that existing symbol and packages its own light/dark style files in the renderer image, so snapshots and interactive maps use the same assets. Browser warnings remain fatal. The candidate renderer image reproduced the exact failed native route through the existing preview producer. Both 2000 by 600 images were saved and read with the import worker stopped: 158,337 bytes in light mode and 274,492 in dark mode. Authenticated image endpoints returned byte-identical saved PNGs. Visual inspection confirmed the route and basemap in both themes, with no browser diagnostics or renderer errors. This focused producer rerun closes the sprite defect; the archive workflow's queued preview retry and full backlog still need to settle.

The previously failed dark preview also completed through its queued Temporal retry after the sprite correction. The original enrichment execution is now completed, in addition to the earlier focused renderer/read proof. This confirms recovery of that failure; the remaining full-history preview backlog still needs to drain.
