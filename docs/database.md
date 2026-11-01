# Database

- The unreleased schema has one Goose baseline: `internal/migration/migrations/202610310001_initial.sql`. Correct this baseline and reset Move's application database while it remains unreleased; do not accumulate upgrade migrations or compatibility columns.
- Ent models, PostgreSQL, browser contracts and workflow inputs share the activity vocabulary: ActivityFile → ParsedActivity → Activity.

| Table | Purpose |
| --- | --- |
| `users` | OIDC identities and private ownership |
| `activity_files` | Immutable original activity files, object keys and hashes |
| `activities` | Saved activities |
| `activity_imports` | Import attempts with `activity_file_id`, optional `parsed_activity` and saved activity import results |
| `strava_connections` | Confirmed user-to-Strava connection bindings |
| `strava_user_authorizations` | Browser-bound authorization attempts |
| `strava_receipts` | Delivery deduplication and saved acknowledgments |

- Receipts survive connection removal so repeated deliveries retain their acknowledgment. Provider event IDs describe Strava provenance only.
- Stop Move writers before an authorized reset. Drop and recreate only Move's application database, including Goose history. Preserve PostgreSQL itself, unrelated databases, the identity provider, standalone Strava integration and upload storage.
- Rebuild from the baseline and use matching application code before resuming writers. The next OIDC sign-in creates a fresh profile; users reconnect Strava as needed.
- Startup applies the baseline but never automatically drops data or repairs a missing table on a read request.
