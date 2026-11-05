# FIT summary intervals

Move previously treated Session/Lap Timestamp as an end and special-cased equal start/end values. Garmin's [decoding guide](https://developer.garmin.com/fit/articles/cookbook/decoding_activity_files.html) and [2023 clarification](https://forums.garmin.com/developer/fit-sdk/b/news-announcements/posts/important-fit-activity-file-message-change) define summary spans as StartTime plus TotalElapsedTime. Timestamp records when a summary message was written. Summary-first and summary-last files require the same interpretation.

The adapter now calculates session and lap ends from native millisecond elapsed duration, retaining zero and missing values. Original write timestamps remain separate typed fields in the parent timing evidence and saved session/lap rows. Parent bounds fall back to observation extrema only when native interval fields are absent. Observations outside a declared span remain unchanged and flag a conflict. Timer/moving totals and all other measurements keep their native precedence.

The owner-approved fixture catalog now distinguishes native message timestamps from declared interval ends; its independent SDK reader uses native integer elapsed milliseconds. Existing observation hashes, source hashes and measurements are unchanged.

Unit fixtures cover both message orders, early/late write timestamps, fractional elapsed, zero/missing interval fields and outside observations. Separate SQL cases cover summary-first and untimed round trips, including saved activity reads. The published draft passed the normal selected hooks (Go checks, browser contracts and documentation) and the separate RAM-backed PostgreSQL integration suite. Multisession admission and browser parity are separate unfinished work.

## Native archive inspection

The owner-supplied Garmin ZIPs and extracted Strava activities were mounted read-only as optional external inputs. The timing inspection found 1,205 distinct native FIT originals after exact-byte deduplication. Of these, 1,202 decoded, containing 5,969,265 observations and 3,467 laps. An independent native SDK reader agreed with every decoded session/lap interval and retained message timestamp; observation and lap counts also matched. This scan did not fingerprint every private observation value or run the entire history through Temporal. Repository fixture tests separately retain their exact observation fingerprints.

Message write time differed from the declared end in 1,193 decoded files. The strict bounds diagnostic flagged 626 files, including possible timestamp quantization at interval boundaries; those observations are preserved. This count does not classify those files as corrupt. Three known inputs remain unsupported: the actual twelve-session activity and two legacy files with fatal native field-width/zero-padding diagnostics. No new decoder failures appeared and no diagnostics were suppressed. Private originals and reports remain outside Git.

## Local retained-source replay

The disposable application database was recreated from the current schema, preserving the existing user identity, 18 segment definitions and all retained source files. The four existing sources (Lumberjack 100, City Climbing 5k, chickenleg 5 and a GPS-free indoor FIT) ran through the existing ActivityImport workflow, followed by one existing import finalizer. This is retained-source DAG acceptance, not a new manual-upload receipt test.

All four sources retained identical native measurements, ordered saved observation/continuity fingerprints, sample counts and full route geometry. The replay produced 28 efforts (17 City Climbing and 11 chickenleg), four saved session declarations, and the same climb counts. Lumberjack retained 35,797 observations and 35,794 route vertices across three parts. Its corrected end is 2026-06-20T21:04:42.881Z; the distinct summary-write timestamp remains 2026-06-20T21:05:59Z.

All 16 workflows completed with zero failed or timed-out activities. The histories contain exactly one import finalizer, one fitness workflow and one fitness-day publication. With both workers stopped, authenticated reads returned the corrected activity ends, complete routes, saved analysis/map layers, all three GPS activity PNG previews and two ranked FMR comparison/playback streams with heart-rate telemetry. Missing configured heart-rate thresholds correctly remain unavailable; GPS-free map/climb outputs remain empty/unavailable. Workers were restarted after those saved-read checks.

Full-history ingestion, unsupported inputs, cancellation/restart acceptance and rendered Bike parity remain open in ING-23/25 and the main screen checkpoint.
