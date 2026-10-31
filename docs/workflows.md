# Activity workflows

- [Upload flow and code links](imports.md): a complete upload retains its immutable original and starts the shared activity import DAG directly.
- `workers/activities/workflows/activity.go`: parse the stored object → save the activity and attempt outcome together. Record exhausted failures against the same attempt; an explicit retry creates a new attempt using the retained file.
- `workers/activities/workflows/uploads/activity.go`: compatibility parent for earlier executions only. Keep its registered identifiers and parent/child sequence stable; new submissions do not use it.
- File/database I/O runs in Temporal Activities. Workflow history contains compact file references and parsed metadata, never file bytes.
