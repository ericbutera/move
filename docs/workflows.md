# Activity workflows

- `workers/activities/workflows/activity.go`: shared activity import DAG; extract metadata → save the activity using the common duplicate rules.
- `workers/activities/workflows/uploads/activity.go`: retain a completed upload → await the shared activity import DAG.
