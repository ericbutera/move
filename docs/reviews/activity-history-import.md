# Activity history import findings

This is a dated inspection report. The [current contract](../specs/activity-ingestion.md) owns runtime behavior, [TODO](../TODO.md) owns unresolved work, and the [ingestion spec](../specs/activity-ingestion.md) shows the transforms. Counts below describe the inspected inputs at the recorded parser revision; this documentation consolidation does not rerun the history scan.

Inspected on 2026-11-02 against PR 48 parser revision `4012a5d6410d24b93da79fcf97b9bc07ed92b3ea`, using the owner's extracted `2026 strava export_35999641` and `2026-10-29 Garmin export`. This report changes no parser, metric, classification or filtering behavior. Archive ingestion itself is still unimplemented.

## What was inspected

The audit decompressed Strava originals and read entries from Garmin's five uploaded-file ZIPs, then called the production `fit.Decode`, `gpx.Decode` and `tcx.Decode` functions. FIT headers identified non-activity files before full decoding. Repeated original payloads were cached by SHA-256 after decompression. Additional inspection used raw FIT messages, Strava's activity CSV and Garmin's activity-summary JSON. It did not run the upload workflow, publish rows to PostgreSQL or call a provider.

| Input | Files/entries | Successfully decoded activity entries | Rejected or unsupported activity entries |
| --- | --: | --: | --: |
| Strava originals | 1,127: 1,003 FIT, 70 TCX, 52 GPX, 2 JSON | 1,088 | 39 |
| Garmin uploaded-file ZIPs | 35,561: 35,533 FIT, 26 TCX, 2 GPX | 1,081 | 3 |

Garmin has **34,477 non-activity FIT entries**. Monitoring, settings, segments and other records must not become activity imports. Unrecognized FIT file-type enum values alone do not establish corruption. Strava's CSV contains 1,132 activities, including five rows without an original filename; Garmin's summary files contain 1,095 activities. These inventories describe different things and should not be forced to have equal counts.

Across the successful decodes there are **1,288 distinct original payloads and 6,049,349 sample rows**. These are byte-based counts, not distinct real-world activity counts: different exports of the same activity can have different bytes. **871 original payload hashes occur in both archives**, including some rejected inputs. Neither archive should be imported as entirely new activities simply because its container or filename differs.

Only aggregate findings and source file identifiers are saved here. The archives, account data, coordinates and temporary audit outputs are not committed.

## 1. Missing FIT session counter rejects valid single-session files

**Confirmed parser defect: 25 Strava FIT files.** Each contains exactly one actual Session message, but its Activity message has `NumSessions = 65535`, the SDK's missing-value sentinel. The decoder currently requires this optional counter to equal one whenever an Activity message exists, so it reports `expected one recorded FIT session`.

Examples: `8398454463.fit` has 7,852 records, one session and one lap; `3485659829.fit` has 785 records, one session and five laps; `6454064898.fit` has 17,924 records and one session. Direct SDK decoding produces no diagnostics for these cases.

Fix the [FIT validation](../../internal/recording/fit/decode.go) to distinguish an absent counter from a recorded count. Keep the actual session-message count check and rejection of a conflicting, supplied count. Add a synthetic missing-counter regression alongside the existing multisession rejection test.

Affected Strava files: `2457476361.fit`, `2575904607.fit`, `2917437950.fit`, `2956052215.fit`, `3485659829.fit`, `3709178532.fit`, `5458629366.fit`, `6444395060.fit`, `6449297250.fit`, `6454064898.fit`, `6454065064.fit`, `6458194358.fit`, `6463413681.fit`, `7453783986.fit`, `7460220132.fit`, `7470900753.fit`, `7486809471.fit`, `7486809804.fit`, `7705778644.fit`, `8009207136.fit`, `8009381900.fit`, `8398454463.fit`, `8398454924.fit`, `8584724535.fit`, `8821772240.fit`.

## 2. A supplied FIT end timestamp can be unusable

**Confirmed summary defect: 178 distinct successful payloads save `ended_at == started_at` despite a recorded elapsed duration greater than 60 seconds.** The [FIT summary](../../internal/recording/fit/decode.go) trusts `Session.Timestamp`; the [fallback](../../internal/recording/summary.go) only replaces a missing end, so a supplied but implausible value survives.

For example, Garmin Part 5 `497496439236.fit` saves both timestamps as `2026-10-24T15:01:11Z`, even though its last sample is `16:08:52Z` and its recorded elapsed duration is 4,061.061 seconds.

A broader consistency screen finds 498 payloads where the saved start/end span differs from recorded elapsed time by more than `max(5 seconds, 1%)`, and 273 where the saved end is over 60 seconds after the last sample. Those broader counts identify conflicts to inspect; they do not prove every supplied timestamp should be replaced. Late finalization and incomplete samples require separate handling.

Validate recorded timing against available session fields and sample bounds. Define a narrow fallback for an impossible end, retain the original field and the chosen time's provenance, and keep elapsed, timer and moving duration separate. Do not manufacture timing for route-only GPX or assume timer duration includes pauses.

## 3. GPS discontinuities reach route geometry and recorded distance

**11 distinct successful payloads contain adjacent coordinates exceeding 45 m/s**, ignoring explicit breaks and requiring positive time differences. This is a diagnostic threshold, not a proposed universal filter. The count includes differently encoded copies of the same activity.

| Source example | Sample index, zero based | Coordinate step | Additional source values |
| --- | --: | --- | --- |
| Strava `21787282632.fit.gz`; Garmin Part 5 `494914586020.fit` | 641 | 318.69 m in 2 s: 159.35 m/s | Cumulative distance increases 4,066.14 → 4,383.24 m; recorded speed is 10.049 m/s. |
| Strava `18954467483.fit.gz`; Garmin Part 5 `420998232402.fit` | 719 | 383.71 m in 2 s: 191.85 m/s | Cumulative distance increases 3,856.65 → 4,225.04 m; recorded speed is 9.825 m/s. |
| Garmin Part 2 `199182732600.fit`, mountain bike | 47 and 48 | 107.34 m in 1 s, then 84.01 m in 1 s | More than one adjacent edge is affected. |

The first two examples are hikes. Their coordinate jumps are already included in the source cumulative distance, so discarding a map edge would not repair the published distance. The Strava/Garmin pairs have matching problematic sample values but different original hashes.

The remaining flagged payloads are Garmin Part 1 `54950531652.fit`, `57834101041.fit`; Part 2 `153964587271.fit`, `174593048601_zwift-activity-1277056289460994048.fit`, `182248304265.fit`, `182081672923.fit`.

Current coordinate validation checks finite values and geographic bounds. Both ends of these jumps pass it. Current route construction connects them. PostGIS indexes geometry; it does not decide whether travel between two valid coordinates is plausible.

A strict screen for one bad point immediately returning to the previous track found no qualifying examples. A fix limited to that shape would miss these discontinuities. Preserve source samples, then apply one versioned continuity policy to derived geometry and metric calculations. Consider the recorded sport/context, elapsed interval, neighboring points, reported speed and cumulative-distance consistency. Breaking an uncertain edge is safer than inventing a connecting path. Decide separately how questionable recorded totals are displayed or corrected; do not silently replace them with a GPS total.

## 4. Time gaps become invented connecting lines and distance

**122 distinct successful payloads contain an unbroken adjacent sample gap over 60 seconds.** Two have an edge over 100 metres across such a gap:

- Strava `2005616072.gpx`, sample 1: 155.73 metres across 176 seconds.
- Strava `3022802919.gpx`, sample 1: 657.57 metres across 685 seconds.

These are not high-speed outliers. They represent missing travel detail. Neither edge is marked as a source break, so both are connected in the current route and counted by the GPX distance fallback. A speed-only filter would keep them.

Define an explicit gap policy for derived route parts, matching and heatmaps. Retain the timestamp gap and source observations; do not claim the straight line is the path actually traveled. Keep this rule consistent between geometry generation and fallback metrics.

## 5. Elevation initialization and noise inflate derived ascent

**18 distinct successful payloads change altitude by more than 100 metres within two seconds**, excluding explicit breaks. Most examples occur at sample 1. These include different exports of the same ride.

Examples: Strava `19690861164.fit.gz` rises 115 m in one second; `20322895465.fit.gz` drops 110.4 m; `20376406636.fit.gz` rises 149.8 m. The values are in the decoded source fields, rather than a metres/feet conversion error introduced by Move.

A direct fallback example is Strava `20762367320.gpx.gz`: altitude rises **146.2 m in one second** at sample 1, and Move saves **607.2 m ascent** by summing positive deltas. Garmin Part 5 `465548768883.fit` starts at the same instant and has the same initial altitude jump; its recorded session ascent is **352 m**, while its raw positive deltas sum to **639.6 m**. The GPX also has fewer samples and a long gap, so the complete difference must not be attributed to that one jump.

For FIT, preserving a recorded session ascent can prevent the raw jump from inflating the summary. It still affects raw altitude charts, and it does not protect GPX fallback ascent. Add an initialization/outlier rule and a measured noise-reduction rule for derived elevation metrics. Keep recorded ascent separate from derived ascent, with versions and provenance. Review the behavior on sustained climbs, descents and real mountain-bike jumps before adopting a threshold.

## 6. Archive metadata is required for classification and presentation

**12 Strava CSV rows labeled Virtual Ride decode from TCX as generic `ride`, with unknown virtual context.** The TCX files in these cases contain no GPS, but the missing classification is still material for filtering, training and future spatial eligibility. Example: activity `13047944482` references `activities/13914112059.tcx.gz`; another is activity `13024910451` → `13889562065.tcx.gz`.

Attach the archive metadata during import and save the normalized sport/context once using the existing [central mapping](../../internal/activity/sport.go). Keep generic Biking unknown when the native file and provider metadata do not supply a discipline. GPS presence must never establish outdoor context.

For a separate metadata comparison, 1,076 Garmin summaries matched exactly one decoded Garmin original by start second. This is a diagnostic join, not a proven provider-identity relation. Among those matches:

| Available archive value | Current native-only result |
| --- | --- |
| 1,032 positive moving durations | Saved moving duration is null. |
| 1,076 provider names different from filename-derived titles | The native loader has no attached provider name. |
| 889 nonempty source place labels | Saved source place is null before geocoding. |
| Timezone ID and local/UTC start fields | Timezone identity is not retained by native parsing; a supplied FIT offset may still be present. |

The exact-start joins found no Garmin mountain-biking summary reduced to a generic native ride. Do not infer discipline from speed or route shape to solve the TCX metadata gap.

Strava activity IDs and original filename stems are also different identifiers. For example, activity `20715178259` references `activities/21877637178.fit.gz`. Import by the CSV's explicit Filename relation, not by guessing that the two numeric identifiers are equal. Garmin also needs an explicit, validated original-to-provider-ID relation before metadata can become authoritative.

## 7. Provider summaries and originals can disagree

Nine of the 1,076 Garmin start-time matches have distance differences greater than `max(100 metres, 2% of provider distance)`. Some provider summaries have zero distance where TCX has a distance, so a blanket provider-wins policy is also unsafe.

Example: Garmin activity `24760753224` and Part 5 `494914586020.fit` share the recorded start `2026-10-17T19:46:58Z`. The summary has **2,155.34 m and 2,160 seconds**; the original has **4,802.34 m and 2,849.514 timer seconds**. This could reflect cropping, another provider correction or a mismatch in the heuristic join; the archive does not by itself establish which. Reprocessing only the original could restore values the owner previously changed.

Preserve provider values and native values with their source. Validate their identity relation before choosing precedence. Keep user edits separate and avoid automatic quality-based source replacement.

Units require source-specific conversion: in the inspected Garmin summary JSON, distance and elevation gain are centimetres and durations are milliseconds; the Strava CSV also has duplicate column names, including displayed distance and SI distance. For Garmin `497496439236.fit`, summary distance `383496.99707` corresponds to native `3834.97 m`, and summary duration `4061061.035` corresponds to native `4061.061 s`. Choose columns by the export schema and position rather than allowing a duplicate CSV header to silently overwrite another field. Do not apply API units blindly to archive JSON.

## 8. Additional history shapes need explicit import policies

- **One actual 12-session FIT payload** appears once in Garmin Part 3 as `250791451050.fit` and under ten Strava filenames. All twelve sessions declare cycling/mountain. Current single-session rejection is intentional, but it excludes this history; multisession must not be assumed to mean several different sports. Decide how sessions belong to one activity before supporting it.
- **Two legacy FIT payloads**, appearing in both archives, are rejected on decoder field-width/zero-padding diagnostics: Garmin Part 4 `394489160402_Cockaleakie Sliding-251229.fit` and `393110096743_Free Ride-251224.fit`. Each actually has one session. Resolve compatibility explicitly, through decoder support or a documented repair path retaining originals; do not suppress all decoder warnings.
- **Two Strava JSON originals**, `2917437220.json` and `2956051758.json`, contain `metadata` plus `data` arrays with `fields`/`values`. They need the deferred JSON loader; assuming an activity-detail API JSON shape would not decode them.
- **Five Strava CSV activities have no source filename.** Decide how a metadata-only activity is retained instead of silently losing it during extraction.
- **105 successful distinct payloads have no GPS**, including two with no samples at all but valid session totals. Garmin Part 1 `68865621643.fit` has 27,358.85 m and 5,400 seconds; Part 3 `227684084265.fit` has 22,530.82 m and 3,600 seconds. An empty route is a valid outcome; it must not trigger endless matching retries or invalidate the summary.
- **Four successful distinct payloads have adjacent identical timestamps.** Garmin Part 3 `241806337626_zwift-activity-1566806081856897024.fit` has 377 such adjacent pairs. Keep sample order as identity; do not add a unique timestamp constraint or divide by zero when computing speed.

## Recommended implementation order

1. Fix missing FIT counters and invalid saved end times with focused synthetic regressions reproducing the original fields.
2. Agree on continuity and elevation rules using the listed source cases; preserve source rows and recorded totals. Test shared behavior for route geometry, fallback metrics and future consumers, including virtual and GPS-free inputs.
3. Implement archive extraction with file-type selection, explicit metadata relations, units and normalized classification. Handle overlapping exports without treating hashes as complete real-world activity identity.
4. Decide summary-only, multisession, legacy FIT compatibility and original-versus-provider precedence policies before claiming complete history import.

The [existing regression map](../testing/activity-summary.md) covers the implemented eight rides and 18 segments. This larger inspection exposes gaps in that selection; it is not a claim that these newly found cases are already regression tests. Small reproducible fixtures should be added with each corresponding fix rather than committing the private bulk exports.

## Additional lineage inspection

At inspection time, static tracing found filename-dependent normalized hashing that could publish another full recording for identical source bytes under another name. The current version-based identity has since changed that behavior. The [storage inventory](../specs/activity-ingestion.md#identity-reprocessing-and-repeated-storage) owns the current layout/retention inventory, and [TODO](../TODO.md) owns fix status. The [ingestion spec](../specs/activity-ingestion.md) traces the functions. This was a source-code finding, not another case exercised by the history scan.
