# Explicit import recovery

Retained original bytes and SHA-256 identify the input. Recording IDs and selected checksums identify saved observations and their owned outputs. Recovery uses the existing workflows and these concrete references. Do not create a new capture version, repair ledger, reconciliation job or automatic archive replay.

## What an outcome establishes

| Outcome | Saved data and next action |
| --- | --- |
| Completed or partial archive | Every enumerated entry settled and the enclosing finalizer returned successfully. Partial means at most 2% of candidate files failed. Saved-source success does not claim that every optional analysis output is ready; inspect its independent status. |
| Failed archive | Successfully saved activities remain. Known complete batch counts survive a finalizer/cleanup failure. Read the error and the existing permanent report for file failures. Fitness or segment achievements may still need publication. |
| Cancelled archive/backfill | Cancellation stops remaining work and skips the enclosing finalizer. Saved activities remain. The current interrupted batch has no complete report/counts; already completed archive reports remain retained. Do not infer zero imports from an absent summary. |
| Terminated execution | Workflow cleanup code does not run. Stop/settle its children before an explicit rerun or owner finalization. An operator must remove only that execution's abandoned extraction workspace; preserve all originals and other active workspaces. |
| Temporal history expired | The ZIP remains available and the UI reports retained. Previous execution status/counts are unknown. No GET reconstructs or restarts the import. |

## Archive retry

Open the owner-scoped import page and choose **Rerun retained ZIP**. The existing POST `/api/uploads/archives/{id}/retry` uses the retained owner/hash source; it does not require uploading it again. An active execution is reused. A closed execution starts a fresh pass with its own extraction workspace. Each entry follows the common ActivityImport DAG; same-source completed recordings are reused, missing work is retried, and the enclosing batch publishes owner fitness and segment aggregates once after children settle. Permanent invalid files may fail again and remain explicit outcomes.

This does not replace previously decoded recordings merely because code changed. For an existing activity, **Rebuild analysis** uses its saved observations. **Reprocess original** explicitly decodes its exact selected original and publishes only if that recording/checksum is still selected. Both operations use the existing aggregate finalizer. Deleted activities remain deleted and user edits remain separate.

## Strava backfill and retained deliveries

The first-connect execution is `strava/backfill/{link-id}`, workflow type `strava.backfill`. Read its original `Connection` input and its capture/delivery children. Preserve the exact owner, accepted link and fixed `Before` bound. A failed item is recorded by its child execution; the backfill failure carries the bounded failure count. Gateway credentials, quotas and provider access remain in strava-integration.

Prefer retrying the known failed capture/delivery from its retained capture or receipt identity. If an operator explicitly reruns the whole closed backfill, start the existing backfill type with the original owner/link/window, page 1 and failure count 0 under a new execution ID. Stable capture request IDs reuse the accepted capture identity. Do not reconnect the account or advance the time window as a repair shortcut. Do not reset a pending flag to create unattended replay.

A direct per-capture import produces activity facts only. Once all explicitly retried children settle, run one `import.finalize` for that owner, or let the enclosing rerun do it. Never finalize once per captured activity. Single live deliveries and the normal per-activity rebuild entry points already own their finalizer.

## Publication-only recovery

If retained-source processing, selected observations and matching/load facts are complete, and only the finalizer failed or was skipped, explicitly run `import.finalize` with that owner UUID after all children have settled. It starts fitness publication and segment analytics independently. It does not re-decode originals or repair missing segment matches. Rebuild known incomplete activity analyses first, or use the source rerun when the affected set is unknown. Daily fitness repair does not repair segment history.

For a changed segment matcher, use the [selected-segment regeneration task](#rebuild-selected-segments-against-existing-rides). It replaces matches and effort views from saved current recordings, then publishes each definition once. Use retained-original reprocessing only when native decoding changed.

To publish matching/playback readiness for already processed history, explicitly start `activity.refresh-matching-summaries` with the owner UUID and an empty page cursor (`00000000-0000-0000-0000-000000000000`). It reads selected history in pages of 25 and publishes only saved match/view metadata. Missing matches or views remain pending; this operation does not rematch, regenerate playback, publish awards or rebuild fitness. Use it after the matching-summary migration for existing history, or after an interrupted metadata publication. Definition deletion starts this refresh automatically.

Activity selection initializes its heatmap contribution as pending or ineligible. The existing map rebuild action republishes heatmap geometry and preview images in bounded selected-history pages. Its workflow carries the owner, page cursor and accumulated output-failure count; a failed preview or heatmap does not stop other outputs. After all pages settle, any failed outputs leave the workflow failed rather than reporting complete success. Use the ordinary per-activity analysis rebuild for a specific activity. These map stages do not decode retained originals or finalize fitness; the per-activity analysis rebuild retains its normal enclosing finalizer.

Before reporting recovery, record the source SHA, selected recording/checksum, attempted operation, resulting workflow outcome and exact saved/API changes. Unit mocks establish dispatch and ownership; they do not establish a live restart or repaired production history. Deployment and historical data mutation require their separate authorization.

Climb analysis is part of the existing per-activity analysis rebuild. It consumes saved observations and does not require native reprocessing. Completed results include empty and unavailable input outcomes; its failure is shown independently of charts and matches. Rebuilding an activity republishes that recording's climb windows, complete source sizes and overlays atomically. Existing unavailable overlays have unknown source sizes until this explicit rebuild; display availability remains preserved.

Heart-rate setting changes do not rewrite completed activity results. Save the effective UTC date and ceilings on the account page, then use the existing activity analysis rebuild for historical results that should use the changed setting. No original decoding is needed for this calculation. Missing thresholds or usable sensor intervals remain unavailable.

## Rebuild achievements for one user

Use `achievements.rebuild-user` to reconstruct earned exact personal top-ten history from the selected user's saved timed segment efforts, then republish that user's activity highlights. This is the explicit repair operation for missing or previously mutable achievements. It does not require re-importing or reprocessing activity files. Normal imports retain their incremental award comparison.

Start it through `workflowclient.Activities.RebuildAchievements(owner)` or the Temporal UI. The workflow uses the `activity-ingestion` task queue and two positional JSON inputs: the user UUID and the empty segment cursor. Use the stable workflow ID `achievements-rebuild:<user UUID>` to reuse an active execution for that user.

For the committed local Temporal service:

```sh
docker compose exec temporal temporal workflow start \
  --address temporal:7233 --namespace move \
  --task-queue activity-ingestion \
  --type achievements.rebuild-user \
  --id-conflict-policy UseExisting --id-reuse-policy AllowDuplicate \
  --workflow-id 'achievements-rebuild:<user UUID>' \
  --input '"<user UUID>"' \
  --input '"00000000-0000-0000-0000-000000000000"'
```

Replace the user placeholder with the intended owner UUID. The workflow reconstructs earned history in exact recorded effort-time order, processes 25 definitions per execution and continues as new until complete. Only after those repairs succeed does it clear that user's highlight summaries and invoke the existing activity publisher. Other users, source files, recording selections, matching, maps and fitness are unchanged. A failed definition repair leaves existing highlight summaries available; retry the failed execution or explicitly restart the user repair. Completion establishes repaired saved awards and summaries, not a full activity re-import.

## Admin: reprocess every activity for a user

Open Admin from the account menu, enter the Move user UUID, and choose **Load account**. **Reprocess all activities** starts an explicit full pass over that user's retained current activities. This is native original reprocessing followed by saved analysis, rather than only fitness publication. The page and API require the existing administrator role; this operation does not grant that role.

Use **Refresh** to read the latest retained run. An already running operation for the same target user is reused. Counts and the first 20 failed activity IDs come from Temporal. Complete means the selected activity outputs and final account publication settled; partial means activity failures remain after aggregate publication. New imports are outside the run's fixed creation cutoff. Originals, manual edits, deleted activity tombstones and immutable segment definitions remain preserved.

Inspect failed activity child executions before retrying. Starting another pass reprocesses all activities again. Cancel through the named Temporal execution if necessary; cancellation retains completed changes and can leave aggregates needing an explicit import.finalize after children settle. A missing retained run is not evidence that reprocessing never occurred. Deployment and initiating a populated production account pass remain separately authorized operations.

## Rebuild selected segments against existing rides

Use **Admin → Segments**, select the source user, **Load segments**, select individual definitions or **Select all**, then **Regenerate efforts**. The durable task checks saved current activities across every rider. Newly imported definitions use the same paged engine automatically. Future matching fixes require explicitly queueing the affected definitions; deploying code alone does not change saved efforts.

Inspect the root task’s processing/publication progress and its per-segment history children under **Workflow runs**. One batch runs per source owner; each segment retains its stable exclusion ID so an overlapping single rebuild cannot run concurrently. Normal cancellation stops the active child and retains completed writes. Forced termination may leave publication incomplete: after the old executions stop, queue the same selection again. Frozen pages, guarded zero markers and ordinary positive replacement make this an idempotent retained-recording rebuild. Original files and activity/segment IDs remain saved.

The bulk root is `segments.regenerate-efforts`, single-definition entry is `segments.rebuild-efforts`, and shared children are `segments.regenerate-history` and `segments.regenerate-highlights`. Stop old `segments.regenerate`, `segments.rebuild` and `segments.rebuild-pages` executions before switching workers: those retired DAGs are not registered by the new release. The terminated historical runs remain readable in the admin history.
