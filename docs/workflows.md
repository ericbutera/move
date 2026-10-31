# Activity workflows

- `workers/activities/workflows/activity.go`: shared activity import DAG; read and verify the original source → extract metadata → save the activity using the common duplicate rules.
- `workers/activities/workflows/uploads/activity.go`: resolve the retained source reference → await the shared activity import DAG. Originals are immutable; workflow history carries object references and metadata, never file bytes.
