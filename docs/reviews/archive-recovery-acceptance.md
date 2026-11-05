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

## Still open

The full retry and optional preview backlog are still running; these prefix checks do not establish complete-history success or rendered-screen parity. The native run rejected two older FIT files with malformed field-width diagnostics and exposed PostgreSQL deadlocks between load publication and recording-first analysis writers. Load publication now acquires its verified recording before the selected activity, following the existing analysis writer order. The integration fixture checks that the recording is already locked when selection begins and that an altered recording checksum cannot publish a load. Continued native import acceptance is still required. The initial run also recorded workflow-task command retries; distinguish those from Activity failures.

Finish the complete source/outcome inventory, publication counts, lock-order correction, preview drain, saved API/browser reads and Bike comparison before closing the full-history checkpoint.

The related sport-edit interleaving now has an integration fixture: an edit completes while climb publication holds its recording guard but has not yet locked the selection. The stale climb calculation is discarded. All derived writers use the same no-key-update lock strength, preserving writer serialization while allowing foreign-key reference checks. This is deterministic SQL concurrency evidence; the full native run remains separate.

## Native map-style finding

A later native preview failed because the dark basemap referenced `circle-11`, which is absent from its configured OpenFreeMap sprite sheet. The sheet supplies `circle_11`. Move now uses that existing symbol and packages its own light/dark style files in the renderer image, so snapshots and interactive maps use the same assets. Browser warnings remain fatal. The candidate renderer image reproduced the exact failed native route through the existing preview producer. Both 2000 by 600 images were saved and read with the import worker stopped: 158,337 bytes in light mode and 274,492 in dark mode. Authenticated image endpoints returned byte-identical saved PNGs. Visual inspection confirmed the route and basemap in both themes, with no browser diagnostics or renderer errors. This focused producer rerun closes the sprite defect; the archive workflow's queued preview retry and full backlog still need to settle.
