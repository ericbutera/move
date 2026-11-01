# Move

- Implemented: site shell, OIDC account and Add activity for a single FIT/GPX/TCX original.
- Single upload enqueues the manual workflow and shared activity import, saves the original in object storage and creates a minimal activity record.
- Wired only: bulk upload dispatch, separate Garmin/Strava full account export workflows and Strava JSON intake.
- Wired only: Strava connect, disconnect and upsert workflows.
- Deferred: archive extraction, provider I/O, parsing and activity presentation.
