# Database

- One Goose baseline, internal/migration/migrations/202610310001_initial.sql, creates the users table in a fresh database.
- Rewrite this unreleased baseline while resetting instead of adding table-drop or compatibility migrations.
- Recreate only Move's application database and Goose history. Preserve the identity provider, other databases, Temporal and object storage.
- The next OIDC sign-in creates a new Move profile.
