# Activity workflows

- [Inputs, stages and activity writes](imports.md#inputs--processing--activity-writes): a complete upload stores its immutable ActivityFile and starts the shared activity import DAG directly.
- `workers/activities/workflows/activity.go`: parse the ActivityFile → save the Activity and import activity import result together. Exhausted failures update the same attempt and delete failed file bytes unless another processing or successful attempt needs them. A new manual attempt requires a fresh upload.
- `internal/integrations/strava/workflows/activity.go`: fetch the accepted activity JSON → hand its ActivityFile to the shared activity importer and await the activity import result.
- File/database I/O runs in Temporal Activities. Workflow inputs use `user_id`, `activity_file_id`, `activity_file` and `parsed_activity`; original bytes stay outside workflow history.
- The shared steps are `activity.parse-file`, `activity.save` and `activity.fail-import`. Strava prepares files with `strava.activity.prepare-file`.
