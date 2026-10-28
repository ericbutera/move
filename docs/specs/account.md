# Account

- Page composes cards; each component owns a separate file.
- Hooks own queries, draft state and mutations; library modules own parsing and formatting.
- Share heart-rate zone definitions through `lib/trainingProfile.ts`.
- Preserve unit, FTP, zone and existing XC goal values when saving preferences.
- Keep Strava polling, terminal-status history refresh and connection actions unchanged.
- Apply the UI-wide limits: complexity <= 10, functions <= 40 lines, files <= 150 lines and one component per file.
- The committed UI lint rules cover restored features automatically.
- Verify preference payloads, zone calculations and existing Strava interaction tests.
- Move API support remains a later slice; this refactor does not establish working account endpoints.

- Deferred: account UI removed from the base; restore these patterns with the account API slice.
