# Activity types

- Move owns canonical activity types and the central Move-to-provider mapping registry in `internal/activitytypes`.
- Each integration owns typed provider constants in its `activitytype` package; never compare raw vendor literals elsewhere.
- Strava constants reuse the single generated SDK’s sport constants; Garmin constants match the distinct Connect `activityType` values observed in the private archive.
- Initial support: generic/road/mountain/gravel/indoor/virtual/electric cycling, run/trail/virtual run, walk, hike, swim, workout, cyclocross, breathwork and multisport.
- Generic cycling stays generic; a Strava Ride does not prove road biking. Virtual and indoor are distinct types.
- Registry supports Move -> all matching integration types and integration type -> Move; mappings may be many-to-one and absent.
- Prefer Strava sport_type; use the provider’s type field only when sport_type is absent. Unknown specific types remain unknown instead of degrading to a broad fallback.
- Preserve raw provider values with retained sources; unsupported values resolve to explicit unknown and never guess a sport.
- Garmin constants/mappings do not implement a Garmin archive importer; FIT activities have a separate format-level mapping.
- Activity normalization uses the format-level mappings below; future archive/Strava sync adapters use the provider registry. Retained originals preserve untouched source bytes.
- Verify provider mappings, reverse lookup, precise-type precedence and unknown handling with centralized synthetic fixtures.

## Activity format evidence

- FIT mappings use the typed enums in the pinned [FIT SDK v0.28.5](https://github.com/muktihari/fit/blob/v0.28.5/profile/typedef/sport_gen.go) and its [subsport definitions](https://github.com/muktihari/fit/blob/v0.28.5/profile/typedef/sub_sport_gen.go). These are format-defined supported values, not types observed in the private Garmin archive or real activity fixtures.
- Require the cycling parent before applying mountain/road/indoor-cycling subsports. Unsupported specific pairs remain unknown.
- [TCX v2 Sport_t](https://www8.garmin.com/xmlschemas/TrainingCenterDatabasev2.xsd) defines only Running, Biking and Other; map the first two and preserve Other/unknown tokens as unknown.
- [GPX 1.1 track type](https://www.topografix.com/GPX/1/1/#type_trkType) is free text, not a sport enum. Preserve it as the raw activity type; no cycling/bike/hiking aliases are inferred without producer-specific evidence.
- Activity format cases and synthetic files live in `internal/test/fixtures`; they establish executable support, not real-data observations.

## Garmin archive evidence

- Inspected every activity summary in both summarized-activity JSON members; all summaries have a nonempty `activityType`.
- Distinct values: `breathwork`, `cycling`, `cyclocross`, `gravel_cycling`, `hiking`, `indoor_cycling`, `mountain_biking`, `multi_sport`, `road_biking`, `running`, `virtual_ride`.
- The committed fixture contains only this enum set and expected Move mappings; no activity records, counts, IDs, names, timestamps, routes or source paths.
- Use `activityType`, not broad `sportType`; broad classifications can disagree with the more specific activity type.
- Removed the unverified Garmin `walking` entry; no walking summaries were observed. Strava walking remains supported.
- Added Move cyclocross, breathwork and multisport types; map observed gravel/virtual values to existing Move types.
- This verifies the archive’s observed Connect values, not Garmin’s full catalog or numeric FIT sport/subsport enums.

## Planned ingestion diagnostics

- Implement in the shared importer for every integration and intake mode: upload, archive and live sync.
- Persist one classification outcome per retained source/revision; retries must not create duplicate classification records. Saved rows provide exact counts; distinguish source counts from distinct Move activities.
- Expose OpenTelemetry metrics by integration, intake mode, canonical Move type and known/unknown outcome; keep retry/attempt metrics separate from completed ingestion.
- Keep raw provider types, user/activity/source IDs and workflow/trace references in authorized diagnostic records, never metric labels.
- Alert when any unknown type is encountered; deduplicate repeat notifications and link to the affected diagnostic records.
- Provide an authenticated unknown-types list with integration/raw-type filters; show mapping outcome, retained source, linked Move activity when available and workflow/trace links.
- Enforce user scope for inspection and retained-source access; retain unknown sources for mapping correction and reprocessing without guessing a sport.
- These metrics, alerts and inspection paths are requirements; none are implemented by the current capture workflow.
