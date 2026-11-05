# Segment matching status and retry acceptance

The existing segment row now saves pending, ready, failed or cancelled matching. The workflow owns status writes and guards the existing definition creation identity. Uploading a completed duplicate preserves results; repeated active requests reuse one rebuild. The existing action menu requests an explicit rebuild, and saved statistics remain visible through pending or failed work.

Native validation on 2026-11-05 used a separate fresh-schema database, the real Temporal worker, local OIDC and the pinned Docker browser through port 3001. The existing local account and its retained originals were preserved. Four owner-provided rides, the existing multisession fixture and all 18 local definitions were replayed. No API, map or image responses were mocked.

- With the worker stopped, all 18 definitions showed pending. Requesting FMR again from its action menu left the definition-workflow count at 18.
- Cancelling FMR before the worker started saved cancelled when processing resumed. Its independently completed activity results remained visible.
- The same action menu retried FMR successfully; the definition-workflow count became 19 and all 18 definitions became ready.
- Uploading the completed FMR source returned an identical saved response and did not add another workflow.
- Pending, cancelled and ready detail states passed at 1440 and 390 pixels in light and dark themes with no document overflow or browser diagnostics. Ready reads also passed with the worker stopped. Screenshots wait for theme/menu transitions to settle.
- Fresh replay retained the exact five selected recording checksums, 84,656 observations, 31 effort facts, standings and earned awards from the previous local database.

The ordinary hooks cover mocked service/client/workflow and presentation behavior. The separate RAM-backed SQL suite covers all four statuses, preserved statistics, owner isolation and deleted/recreated definition guards. Its first run lost the shared test container to a clean shutdown; the unchanged complete suite passed using the committed test-postgres service in a task-specific Compose project with the same 512 MiB tmpfs and time limits.

This closes segment processing feedback, not yearly bests, splits, theoretical best, builder/export or the remaining requested activity-detail, fitness and heatmap parity.
