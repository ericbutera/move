# Database

- One Goose baseline, internal/migration/migrations/202610310001_initial.sql, creates users and the Activity index in a fresh database, including fresh Goose history.
- Activity rows track the user, SHA-256, storage_uri, original_filename, title, start_at, geographic location and creation date. A unique user/SHA-256 index prevents duplicate rows when ingestion is enqueued again for the same RawActivity.
- storage_uri is the object storage reference. location is an optional geographic locality (city/region/country), and start_at is the optional recorded start time. Unknown values stay NULL; creation time is not a substitute for recorded start time.
- title is required; SaveActivity will use the recorded title or fall back to original_filename. The filename is optional for providers that supply no filename. Parsing and SaveActivity remain unimplemented.
- Single uploads keep original_filename in object metadata, the workflow payload and download Content-Disposition, independently of the hashed key.
- Single uploads save RawActivity; Activity persistence is unimplemented. The bucket key is `<user>/<first two SHA-256 characters>/<full SHA-256>.<supported extension>`; a UUID is never its filename.
- RawActivity will be kept forever. An untransformed Activity will identify the same RawActivity URI; no copy-only step is planned.
- Rewrite the baseline while resetting this schema. Recreate only Move's application database when an actual reset is authorized; keep the identity provider, other databases, Temporal and bucket data.
