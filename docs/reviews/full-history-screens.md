# Full-history saved-screen checkpoint

The isolated Strava acceptance account contains the 1,109 unique saved activities described in [archive recovery acceptance](archive-recovery-acceptance.md). Native browser acceptance on 2026-11-05 used the pinned Docker Chromium image, local OIDC and the auth proxy on browser port 3001. API, tiles, geometry, telemetry and images were not mocked. Private archives, browser state and screenshots remain outside Git.

## Observed behavior

- Lumberjack 100 displays its saved 100-mile summary, multipart route, 17 climbs, signal series and native lap. The climb layer and speed series can be enabled, and lap details expand. Heart-rate zones explicitly remain unavailable because this account has no configured thresholds.
- FMR displays 151 efforts in 25-row pages. An effort selected on page two joins the three default attempts in the comparison workspace. Playback advances, pauses and seeks; the saved telemetry, map markers and distance chart render together.
- The fullscreen race opens with all four selected attempts and no main navigation. Removing one rider preserves the selected ten-second playback time. Map, Topo, Street and Satellite basemaps load.
- The activity, comparison and race layouts were inspected at 1440 by 1000 in light mode and at 390 by 844 in dark mode selected through the actual account control. The pages have no horizontal overflow. The completed interaction pass reported no browser warnings, console errors, failed HTTP responses or page errors.

Visual inspection found two remaining presentation defects: the activity initially selected empty Segments despite available climbs, and the shared 320-pixel chart minimum clipped the mobile signals plot inside its card. The route panel now prefers completed populated climbs only when matching completed empty; explicit tab choices and other processing states remain visible. The common chart minimum is zero, with the same initial server dimensions, so every consumer can fit its card.

The corrected critical-screen flow was then repeated with both ingestion workers stopped. Lumberjack opened directly on its 17 climbs, explicit tab selection survived map controls, and the mobile signals container and SVG both measured 284 pixels within their 284-pixel parent. The full comparison/race interaction sequence still passed without browser diagnostics.

Activities, Segments, Fitness and Maps also loaded saved results in both themes at both viewport sizes with the workers stopped and no browser diagnostics. The heatmap reported 778 eligible rides and no pending contributions; Fitness read its saved daily history through 2026-11-05. Visual inspection found Fitness missing the page gutters and width limit used by Bike; the subsequent [Fitness composition correction](navigation-parity.md#fitness-page-composition) restores its shared page container and single-card layout.

## Saved relative effort

The detail summary now includes Bike's fourth metric, relative effort, using the existing selected activity load. In the native full-history account, Lumberjack's saved value and detail API both return 699.1463792918103 points with the heart-rate-ratio method; the tile displays 699. The connected browser pass checked the value and explanatory help in both themes at 1440 by 1000 and 390 by 844, with no horizontal overflow or browser diagnostics. No source parsing, estimation or history publication runs on these reads. Separate RAM-backed SQL cases verify publication, selected-source and owner guards, saved-value preservation and sport-edit invalidation.

This is presentation parity for the current saved estimate. Bike's configured-zone weighting remains a distinct calculation gap documented in the [fitness specification](../specs/fitness-freshness.md#saved-activity-relative-effort).

## Current personal results and earned awards

The shared effort badges now show current personal results independently of chronological earned awards. Native acceptance compared all 25 rows on FMR's first fastest-efforts page with saved standings and award facts, then with the API and rendered rows. The two 20-second efforts keep rank one; the following tied 21-second efforts keep rank three. Rank-17 efforts still display their earned PR or matched-PR events without a current top-ten badge. The check passed in both themes at desktop and mobile sizes. Expanding FMR on the native activity detail also shows current PR and PR earned on the same matching run. Ingestion workers were stopped, and the browser recorded no diagnostics or document overflow.

The separate RAM-backed SQL suite covers exact-time ties in stable effort-ID order, unchanged retries, replacement and deletion, including the surviving tied effort becoming the first effort after deletion. The expanded serial suite exceeded its 90-second task deadline. With two isolated cases at a time and schema migration serialized in the shared test helper, the complete suite passed in 63 seconds under the unchanged 90-second task and 60-second package limits. Observed database filesystem use was 363 MiB during execution and 426 MiB afterward within the fixed 512 MiB tmpfs; these samples are not a measured peak. Ordinary unit hooks still use no database.

## Limits

This verifies the critical screens against the saved full-history account, not every activity or every Bike destination. Bike's current components remain the layout reference; older committed screenshots use an earlier activity-card composition and cannot establish exact current visual parity. The five missing navigation destinations, remaining segment analysis/achievement capabilities, Garmin comparison, malformed FIT inputs and complete preview drain remain on the [checklist](../TODO.md). Optional previews were still queued when the workers were stopped. Their completion remains separate from these saved screen reads.
