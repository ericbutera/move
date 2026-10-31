# Database

- The pre-release schema starts from `internal/migration/migrations/202610310001_initial.sql`. It replaces the earlier migration chain and requires a fresh Move database; it does not upgrade an old database in place.
- Future schema changes use new Goose migrations. Startup applies migrations and never automatically drops data or repairs a missing table on a read request.
- Ent schema types and generated models use the same Activity and Strava names as PostgreSQL. Retained activity sources include their object-storage key.

| Table | Purpose |
| --- | --- |
| `users` | OIDC identities and private ownership |
| `activity_sources` | Retained original activity object references and hashes |
| `activities` | Saved activity metadata |
| `activity_imports` | Saved import or duplicate decisions |
| `strava_connections` | Confirmed owner-to-Strava connection bindings |
| `strava_user_authorizations` | Pending or completed browser-bound authorization attempts |
| `strava_receipts` | Delivery deduplication and saved acknowledgments |

- Authorization attempts do not replace confirmed connections. Delivery receipts survive removal of connection records so repeated deliveries retain their acknowledgment.
- A reset removes Move profiles, connections and import decisions. The next OIDC sign-in creates a fresh profile; users reconnect Strava as needed.
- Stop Move writers before an authorized reset and rebuild only Move's application database/schema, including its Goose version history. Preserve the shared PostgreSQL service, unrelated databases, identity provider, standalone Strava integration and retained upload storage.
- Release the matching application before resuming writers. A database with the new table names cannot serve an old binary that queries the previous names.
