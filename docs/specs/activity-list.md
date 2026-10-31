# Activity list

- Slice: one-off FIT/TCX/GPX upload -> retained original -> native Temporal importer -> saved metadata -> activity screen at `/activities`.
- Saved data/API: reuse owner-scoped title, UTC start, locality and canonical type; newest first with bounded cursor pagination and sport filtering. GET never parses sources or starts work.
- UI: loading, empty, error/retry and load-more states; show unavailable locality explicitly. Only published rows appear. Duration, distance, routes, date filtering and detail links require later slices.
- Uploads: choose a single FIT/TCX/GPX activity smaller than 50 MB. Originals remain available for processing retries; see [single uploads](one-off-uploads.md).
- Import UI: distinguish uploading, processing, imported, ignored and failed/cancelled states. Ignore duplicates with a notice and matching activities; no override is offered. Retry failed processing from its retained original.
- Duplicate notices link to the saved activities. Delete the specific saved activity before reprocessing its original.
- Owner changes unmount upload controls, abort in-flight requests/uploads and isolate owner-scoped query and mutation state. No activities enter browser persistence.
- Verification: synthetic typed fixtures; focused list/pagination/filter, upload adapter, submission/status/retry and ignored-duplicate units; existing hooks cover formatting, lint, types and contracts. Runtime importer activation is separate deployment work.
- Presentation: copy Bike's recent-activity card layout, sport icons/filter and upload shortcut; retain Move's cursor-based load-more behavior. Missing routes and metrics use Bike's empty presentation, without inventing saved values or detail links.
- Navigation: Activities opens `/activities`; its upload shortcut opens `/upload`. The upload page copies Bike's file picker, selected-file summary and processing panel for one activity at a time; Uploads history retains single and archive results, counts, errors and explicit retry actions.

- Planned [activity erasure](activity-erasure.md) permanently removes the selected activity and all of its retained data; it does not keep originals or previous outcomes for reprocessing.
