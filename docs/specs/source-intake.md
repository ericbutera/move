# Source intake before activity persistence

- Status: design boundary only; fetching, source retention, activity writes and deletion are deferred.
- Keep acquisition method separate from integration and recording device; a manually uploaded Garmin FIT is a raw upload.

| Intake | Integration | Planned source input |
| --- | --- | --- |
| Garmin archive | Garmin | Original recording plus Connect summary metadata |
| Strava archive | Strava | Export metadata plus referenced original recording, when supplied |
| Strava sync/webhook | Strava | Activity detail and available time-series streams |
| Raw upload | None unless explicitly established | Original FIT/GPX/TCX and available metadata |

- All paths converge on one shared importer after source retention; adapters identify sources, while the importer owns parsing, type mapping, source selection and publication.
- Before saving activities, agree owner identity, stable source/revision identity, duplicate matching, preferred recording selection and metadata precedence across every row above.
- Preserve unknown types and missing sensors/recordings explicitly; archive summaries are not proof that every activity has a recording.
- A provider delete targets its source association; decide canonical activity behavior when another archive/upload still supplies the same activity.
- Define update ordering, deletion/privacy handling and reprocessing before enabling live data mutation.
- Current workflow results are `deferred`; no-op execution proves neither retention nor import/publication.
- Metrics, unknown-type alerts and inspection remain [planned](activity-types.md#planned-ingestion-diagnostics).
- Acceptance now: fixture-backed workflow routing returns deferred with no provider/API calls or activity writes.
