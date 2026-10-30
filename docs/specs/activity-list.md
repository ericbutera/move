# Activity list

- Slice: one-off FIT/TCX/GPX upload -> retained original -> native Temporal importer -> saved metadata -> activity screen at `/activities`.
- Saved data/API: reuse owner-scoped title, UTC start, locality and canonical type; newest first with bounded cursor pagination and sport filtering. GET never parses sources or starts work.
- UI: loading, empty, error/retry and load-more states; show unavailable locality explicitly. Only published rows appear. Duration, distance, routes, date filtering and detail links require later slices.
- Uploads: use tus-js-client with credentials, trace context, 4 MiB chunks and bounded retries; accept one recording up to the existing 128 MiB server limit. Resuming the same selected file uses an owner/API-scoped fingerprint; originals stay on the server.
- Import UI: distinguish upload progress, server processing, publication, duplicate rejection and failed/cancelled/unavailable states. Initial processing is server-owned; browser POST actions only retry failures or approve duplicates. Poll the selected duplicate permission. Invalidate saved activity queries only after publication.
- Duplicate review shows saved matching activities and reasons; allowing duplicates is an explicit action after rejection. Never merge or replace an activity.
- Owner changes unmount upload controls, abort in-flight requests/uploads and isolate query keys and resumable references. No recordings enter browser persistence.
- Verification: synthetic typed fixtures; focused list/pagination/filter, upload adapter, submission/status/retry and duplicate-review units; existing hooks cover formatting, lint, types and contracts. Runtime importer activation is separate deployment work.
- Presentation: copy Bike's recent-activity card layout, sport icons/filter and upload shortcut; retain Move's cursor-based load-more behavior. Missing routes and metrics use Bike's empty presentation, without inventing saved values or detail links.
- Navigation: Activities opens `/activities`; its upload shortcut opens `/upload`. The upload page copies Bike's file picker, selected-file summary and processing panel for one recording at a time; it shows only the current attempt, since upload history and archive imports are not available.
