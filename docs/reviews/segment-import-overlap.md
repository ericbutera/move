# Segment uploads during an archive import

The live production inspection found 17 segment rebuild roots and 17 paged-history children, alongside one advancing Strava archive. These are durable workflow executions, not 34 worker processes. The observed archive had 629 processed entries and zero failures; there were no blocked database sessions or worker restarts.

Each definition needs to match activities that existed before it was uploaded. Incoming activities match the current definitions through the normal ActivityImport DAG. Those paths can meet on the same recording/definition pair. Previously, targeted backfill always loaded the recording, deleted/recreated efforts and regenerated completed playback, even when that pair already had a completed result.

Automatic backfill now reuses the existing segment_match_results identity, including a completed zero-effort result. Publication rechecks that identity under the existing recording/definition fences before writing, so concurrent work cannot replace an already completed pair. Playback reads only efforts missing their completed saved view. Explicit segment rebuilds select the rematch activity; ordinary activity analysis retains its full matching behavior. Route replacement still clears only its definition-owned outputs through the existing cascade.

There is no new table, capture version, coordinator, timer, worker queue or workflow type. Ordinary backfill history commands retain their existing payloads. Explicit rematching is a named operation option carried through the current workflow and its continuations. A runtime replay of retained production histories is required before releasing this change to active imports.

The initial update-counter interpretation was corrected: each newly inserted match result receives two normal publication updates. The counter alone does not measure duplicate matching. The overlap issue is established by the unconditional targeted producer and preserved by separate mocked workflow tests and RAM-backed SQL cases for result/view reuse.

Native Temporal replay passed for both the retained production segment root and its paged-history workflow against this code, including the pre-existing three-argument continuation input. The replay used read-only service calls and did not cancel or restart the import.

## Live completion

After the fix merged and the current API/import/archive worker images became ready, the production Strava archive completed 1,132 entries with zero failures. It left 1,111 unique activities, all 17 uploaded segments ready and both saved previews for all 1,035 routed activities. The namespace had no running workflows at the final observation. The investigation did not cancel or restart the user's import. These completion counts establish that the overlapping work drained; they do not claim a controlled before/after throughput benchmark.
