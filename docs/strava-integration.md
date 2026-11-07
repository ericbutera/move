# Strava integration

The separate strava-integration service fetches activities. Move retains their bytes and passes them into the regular ActivityImport DAG. OAuth, provider tokens, subscriptions and quotas stay in the integration service.

## Connect and import

The account profile starts browser-bound OAuth confirmation. A confirmed connection enqueues a 30-day backfill. Its workflow requests bounded pages and retained captures from the gateway, then uses the same ActivityImport source DAG and analysis workflows as file uploads.

Activity rows have a source and optional source ID. For example, source `strava` and source ID `12345` identify one owner's Strava activity across updates. Native files default to source `file` and retain content-based identity. Shared import data contains source information and retained-file references, without gateway link or delivery state.

Create/update notifications enqueue imports using immutable delivery receipts and stable Temporal workflow IDs. Retries of the same receipt reuse that workflow. An update uses ordinary activity persistence to replace the selected recording while preserving user edits. There is no event-time ordering table, latest-publication query or Strava-specific branch in shared persistence.

## Disconnect

Disconnect unlinks the account for future synchronization. Saved activities stay visible. Already queued backfills, captures, deliveries and imports continue using their accepted owner/link and retained-source references. They do not consult the current profile connection. The gateway still checks the recorded app and owner when serving retained bytes.

Confirmed provider deauthorization updates account connection status. Activity deletion uses the normal owner/source-scoped delete operation after the gateway confirms the activity is missing; it does not introduce a separate hidden-activity state or event-ordering policy.

## Retained data and configuration

Move verifies source length, chunk offsets and SHA-256, retains exact provider activity/stream bytes and uses the Strava JSON adapter in the shared DAG. File bytes and sample arrays stay out of Temporal history. Provider UTC offsets accept integer or decimal JSON numbers representing whole seconds. Manual activities without streams retain their declared summaries without requiring GPS or inventing samples.

Enable STRAVA_INTEGRATION_ENABLED only with the compatible gateway contract and API/import-worker configuration. Configure app ID, gateway endpoint/server name and principal, mTLS files, registered HTTPS return/site origins and receiver address externally. The API owns the authenticated receiver; shared import workers process accepted deliveries and first-connect backfills.

The [pinned protobuf source](../contracts/strava/README.md) owns wire compatibility. Unit fixtures and hook results do not establish real consent, migrations or live import acceptance.
