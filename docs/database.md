# Database

- One Goose baseline, internal/migration/migrations/202610310001_initial.sql, creates users and minimal activity records. It requires a fresh database, including fresh Goose migration history.
- While resetting this unreleased schema, rewrite the baseline instead of adding table-drop or compatibility migrations.
- Recreate only Move's application database before using this baseline. Preserve the identity provider, other databases, Temporal and object storage. The next OIDC sign-in creates a new Move profile.
- Activity records retain user ownership, the original filename, object key, byte size and creation time. No parsed data or import outcomes are persisted.
- Originals remain in persistent object storage for future processing.
