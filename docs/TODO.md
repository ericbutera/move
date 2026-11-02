# Move

- Add transactional PostgreSQL/PostGIS publication and repository reads in the second delivery PR.
- Wire the saved-activity workflow, place resolution and authorized API/UI in the third delivery PR.
- Fix the FIT validation/timing defects and agree on geometry/elevation rules identified in the [history import findings](reviews/activity-history-import.md).
- Resolve the [lineage storage gaps](activity-data-lineage.md#duplication-audit-and-required-cleanup): filename-dependent publication, repeated source/selection metadata and version retention.
- Complete Strava JSON loading, provider acquisition and account operations.
- Implement Garmin/Strava archive upload, streaming extraction and metadata retention.
- Add map/chart/lap views, ordered segment matching, effort views, heatmaps and training analysis.
- Implement deletion/reclassification cleanup for derived outputs and aggregate history.
- Coordinate Brevard PostGIS provisioning and an authorized compatible application release.
