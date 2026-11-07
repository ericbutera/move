# Move observability

Move exports process and application metrics at the API's internal `/metrics` endpoint. Import and archive workers expose `/metrics`, `/health` and `/ready` on `WORKER_METRICS_ADDR` (default `:9090`) after their Temporal worker starts. A listener failure fails the worker. Preview activities share the import-worker process and metrics; their Temporal task queue remains independently labeled.

The infrastructure repository provisions the Move health, ingestion, Strava, database/I/O and authentication dashboards, plus Brevard PostgreSQL monitoring. Dashboards use the existing `prometheus`, `loki` and `tempo` data sources. Application and infrastructure releases are both required before these new signals are available. Deployment acceptance is tracked in the infrastructure backlog under MOVE07 and PGOBS01.

## Ingestion and DAG timing

The native Temporal OpenTelemetry metrics handler exports monotonic attempt counters and histograms with workflow type, activity type and task queue. The SDK suppresses replay metrics. `upload.manual`, `upload.bulk.garmin`, `upload.bulk.strava` and `strava.*` retain their current DAGs and replay history. No instrumentation commands or synthetic activities are added to workflows.

`move_temporal_workflow_endtoend_latency_seconds` includes durable waiting, retries and child workflows. `move_temporal_activity_execution_latency_seconds` measures an activity attempt; scheduled-to-start latency isolates queue waiting. The duration buckets extend from one millisecond to one day. Heatmaps and p50/p95/p99 graphs use these histograms, never sampled span counts. Failed attempts and retry-related metrics must not be interpreted as unique imports.

`move_activities{source}` is the current saved activity inventory, excluding soft-deleted activities. File-based manual and archive imports share `file`; workflow type distinguishes their intake paths. Collection uses one grouped Ent query with a two-second deadline. `move_activity_counts_scrape_success=0` reports inventory read failure; absent counts must not be converted into zero.

## Database and I/O

The existing `otelpgx` tracer records query, batch, COPY, acquire and connection spans. Its native operation-duration/error metrics and connection-pool statistics now export through the same metrics endpoint. Query text stays in traces; parameters are not enabled and neither SQL nor user/activity IDs become metric labels. Slow SQL tables show retained query spans and their duration. PostgreSQL statement statistics complement sampling with cumulative cost by query ID.

HTTP clients use the existing OpenTelemetry transport in both API and workers. Map-renderer and Strava gateway gRPC clients/servers already propagate trace context. Original reads, archive materialization and bounded original/artifact writes now emit storage spans around their actual I/O, including failures, without recording paths, filenames or object bytes.

Temporal's supported tracing interceptor remains responsible for workflow and activity spans and their propagation into PostgreSQL, storage and network calls. Trace tables are sampled diagnostic evidence, not complete workload totals. Brevard currently retains metrics for seven days, logs for three days and traces for one day. A long DAG may outlive the retained start of its trace.

## HTTP, sessions and health

API request counters and duration histograms retain method, registered route and status code. Dashboards group 2xx/3xx/4xx/5xx responses without replacing the underlying status. Health and metrics requests do not pollute application totals. OAuth2 Proxy owns login and refresh. Its native metrics expose request codes and latency; native AuthSuccess/AuthFailure and refresh logs provide session investigation. A refresh attempt is not proof that a new token was issued. Move continues to own route access and bearer-token validation.

Health combines Kubernetes desired/available replicas, pod readiness/restarts, scrape availability, map-renderer metrics and PVC usage. Missing telemetry is unknown, not healthy. OIDC is the shared Authentik service; its health/log panels are explicitly shared. PostgreSQL/PVC panels describe shared platform resources.
