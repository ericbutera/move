# Administration

Move provides administrator-only Segments, Users, Feature Flags, Integrations, Activities and Workflow runs pages under `/admin`. The navigation entry is visible to administrators. Every Go route independently authenticates the request, resolves an enabled Move user and requires administrator access. The UI guard is a presentation boundary.

## Presentation

The screens follow Bike's administration layout using Move's existing cards, DataGrid, menus, dialogs and activity-edit form fields. GenericList composes a ListCard, shared filter toolbar and numbered pagination. Search applies the entered filters; Clear removes them; Refresh follows Search/Clear. Filters and page numbers are in the URL.

Every grid orders ordinary data first, dates next and actions at the far right. Row actions open from a gear button. List explanations appear in a help tooltip beside the title. The grids scroll horizontally at narrow widths. Editing uses a dialog with the same fields and Save/Cancel footer as activity editing. Any embedded list/filter form belongs inside its card.

## Users

Search by name, email or public ID, and filter active/disabled accounts. The row menu shows details, edits administrator/disabled state, and links to that user's activities, integration deliveries and existing account reprocessing screen. Name and email remain owned by the sign-in provider. Administrators cannot disable themselves or remove their own access.

## Feature flags

The additive feature-flags migration creates an empty table. There are no seeded flags, creation endpoint or product features enabled by this change. Administrators can search and toggle only existing flags. Updating an unknown key returns not found.

## Activities

Search saved activities by resolved title or exact activity ID, and filter by owner, source or sport. The User column links to the filtered users page. Deleted activities are excluded. Row actions inspect saved metadata, reprocess the retained original, rebuild analysis or queue deletion through Move's existing activity-job service and workflows. The service resolves the stored owner before scheduling work. The screens do not introduce alternate import workflows or provider resync operations.

## Integrations and Strava

Integration events display Move's `strava_receipts`, scoped to the configured application. Filters select owner and pending/accepted delivery status. Inspect shows receipt, event, delivery and workflow references without loading provider payloads into the grid. Accepted means handed to processing, not a completed import.

The Strava page lists `strava_connections` with connected users, athlete IDs, first-import dispatch state and connection time. Its disconnect confirmation calls the existing account service and authenticated gateway contract. Disconnect preserves saved activities and already accepted imports. No provider credentials or provider tables are copied into Move.

## Server boundaries

Huma controllers adapt request/response models and errors. Shared authentication middleware enforces administrator access. The administration service owns access-change rules and dispatches existing domain actions. The repository uses bounded Ent queries and the [shared numbered request/response contract](pagination.md). Related user and recording fields are loaded in batches, without per-row queries or a reporting join graph.

The schema change is additive; normal deployment migration handling remains necessary. This feature does not reset or backfill populated data.

## Workflow runs

The [execution history page](admin-workflows.md) lists retained import and reprocessing runs directly from Temporal with shared filters, numbered cursor pagination, exact run details and child history. Optional user/provider indexes apply to new root starts after explicit namespace setup.

## Rerun failed integration imports

The integration event gear menu offers **Rerun**. Its confirmation reads the current processing status separately from delivery acceptance, and enables rerun only for failed or timed-out imports. Running, completed, deliberately stopped and expired executions cannot be rerun from this action. Status lookup failures leave the action disabled and visible as an error.

The administrator-only endpoint resolves the application-scoped receipt and its recorded owner and delivery. Confirmation names the inspected run; the server rechecks that run and uses Temporal's failed-only reuse and conflict policy to prevent duplicate active or completed imports. A rerun keeps the original workflow identity, immutable receipt, acknowledgment and retained-source references, then follows the existing delivery/import/finalization workflows. It does not reconnect Strava, reset receipt acceptance or request a new provider event. Temporal outages return unavailable without changing the receipt.

## Segment effort regeneration

At **Admin → Segments**, choose a source user and **Load segments**. The existing saved-segment selector supports individual checkboxes, **Select all** across every loaded page and **Clear selection**. **Regenerate efforts** queues the exact selected saved IDs. Export and import remain available on the same page.

The administrator-only POST to `/admin/users/{id}/segments/regenerate` accepts 1–1000 distinct segment IDs. The server resolves the complete selection with its stored owner/source/creation guards before queueing; a missing or foreign ID rejects the entire request. The accepted response names the task and selected count. The requesting administrator is retained separately from the target owner.

One durable `segments.regenerate-efforts` task per owner processes the selection one segment at a time through `segments.regenerate-history`. New uploads and the single-segment rebuild action use this same history engine. Each page freezes up to 25 current recording references before any writes. Geographically distant rides receive private/global zero completions together without loading samples; nearby rides and prior positive results use the source-guarded matcher. Existing positive results are replaced normally, including removing stale matches. A retry reuses its frozen page even when newly written zero markers remove those rides from the next candidate query.

Matching, matching-readiness and effort-view writes are page activities. Readiness publication groups mixed-owner pages by rider. A failed readiness publication does not prevent independent effort-view production. Zero-only pages skip effort views and the second readiness publication. Personal standings, splits and awards publish once per affected rider after the complete segment history; overall standings publish once afterward. One `segments.regenerate-highlights` child refreshes affected riders’ activity highlights after all selected segments settle, including partially successful batches. History and highlight workflows continue as new after ten pages rather than every page. Originals, activities, segment identities and all-time leaderboards remain retained. Closing the browser or restarting a worker does not discard accepted work.

A second batch for the same owner returns conflict while the first is active. A segment already being rebuilt under its stable workflow ID is reported as failed for this batch rather than starting another rebuild; other selected segments still run. Failed segments are counted, with at most twenty detailed errors retained in the task result, and the final batch reports failure when any segment failed. Inspect failed child tasks before retrying. Cancellation stops the current child and prevents later segments from starting; completed results remain saved.

Task progress distinguishes processing, final publication and completion. A final highlight-publication failure fails the task and remains retryable through the explicit admin action. Forced termination can interrupt publication; queue the selected definitions again after resolving the interruption.

The acknowledgment links to **Workflow runs**, where the **Segment regeneration** category shows progress, completion/failure and child history. This is an explicit queued operation. Deployment alone does not rebuild saved efforts, and read requests do not schedule regeneration.
