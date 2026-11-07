# Admin workflow runs

`/admin/workflows` reads Move's configured Temporal namespace directly. The Huma controller only adapts requests and responses. The application service validates filters and batches user names through Ent. The Temporal adapter reads execution state, progress and event history; there is no local task ledger or new schema.

The default list contains `upload.bulk`, `strava.backfill`, `strava.delivery` and `activities.reprocess-user`. Include child runs to inspect activity processing. Filters cover category, status, exact workflow ID and start time bounds. Numbered pages retain native continuation tokens, bound to the namespace, filters, page size and next page. Changing filters starts a fresh cursor history. Totals are not invented. Visibility is eventually consistent and only includes retained executions. Details describe the exact selected run. Missing or expired runs return 404; outages return 503 rather than empty lists.

Details display existing archive/reprocessing query counters or typed completed results when available. Strava runs display native execution status; they do not invent progress counts. Event history has its own bounded numbered pagination, including links to child executions. Parent and active child links navigate to exact run IDs. Raw workflow inputs, results and failure payloads are not exposed. There are no cancel, terminate, retry or restart actions.

## Optional execution links

Set `TEMPORAL_UI_URL` on the API to the absolute HTTP(S) base URL of your Temporal UI. Execution links include the namespace, workflow ID and run ID. Leave it empty to omit external links. This setting does not change Temporal authentication.

## Owner and provider indexing

Every new root start records opaque user UUID and provider in native Memo. Historical bulk import and account reprocessing IDs also identify their owner. Historical Strava runs without metadata show an unknown owner. User names are looked up in one bounded Ent query per page. No workflow history is scanned for owner enrichment.

Custom search attributes must exist before a client emits them:

1. With the target API environment loaded, run `mise run temporal:attributes` inside the owning Docker tools container. This explicitly registers missing `MoveUserId` and `MoveProvider` as Keyword attributes in `TEMPORAL_NAMESPACE`, verifying existing definitions. The account needs operator permissions.
2. Set `TEMPORAL_WORKFLOW_SEARCH_ATTRIBUTES=true` for the API and deploy through the normal authorized process.
3. User/provider filters now search new indexed root starts. Existing executions are not backfilled. Disable these filters to find older executions.

The setting defaults to false so deploying this page does not make import starts fail in namespaces without custom indexes. Index setup is an explicit operation; API startup never mutates namespace configuration. No workflow commands, child options or replay version gates are changed. Continued executions retain native metadata according to Temporal's behavior.
