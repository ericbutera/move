# Activity workflows

- [Upload flow](imports.md): a complete upload stores its immutable ActivityFile and starts the shared activity import DAG directly.
- `workers/activities/workflows/activity.go`: parse the ActivityFile → save the Activity and import outcome together. Exhausted failures update the same attempt; an explicit retry creates a new attempt using the same ActivityFile.
- `internal/integrations/strava/workflows/activity.go`: prepare the delivered ActivityFile → await the shared activity importer.
- File/database I/O runs in Temporal Activities. Workflow inputs use `user_id`, `activity_file_id`, `activity_file` and `parsed_activity`; original bytes stay outside workflow history.
- The shared steps are `activity.parse-file`, `activity.save` and `activity.fail-import`. Strava prepares files with `strava.activity.prepare-file`.
