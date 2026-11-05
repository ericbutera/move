# Current ingestion acceptance

The isolated fresh-schema run uses the retained Strava history and the supplied `data/rides` and `data/segments` files. Private archives, credentials, browser state and screenshots remain outside Git. This record supplements the earlier acceptance records; it does not claim a fresh Bike history import.

## Sources and publication

The retained archive retry completed all 1,132 entries with zero failures or skipped entries. Repeated content leaves 1,111 unique archive activities. Both formerly rejected compact FIT inputs now save complete recordings with matching original hashes, 3,768/3,604 observations, one session each and no analysis-stage errors. The enclosing Temporal execution schedules one import finalizer, which schedules one fitness update and one segment-analytics refresh; neither history contains a failure event.

Eight of the ten committed ride originals occur byte-identically in that archive. The remaining TCX and GPX entered through ordinary manual uploads, saving 6,763 and 14,737 observations. Explicit GPX reprocessing selected a new recording with the same normalized checksum. Deleting that newly created fixture activity twice succeeded; its two normalized snapshots remain retained while its efforts, map images and heatmap contribution are absent. The normal local account and production activity history were not used for these mutations.

## Saved calculations and screens

FMR now has completed yearly and 5/10/20 split publications. Its yearly winners are 97 seconds in 2024, 21 in 2025 and 20 in 2026. The saved theoretical times are approximately 16.4482, 15.9397 and 15.2621 seconds. The selected 20-second effort exposes corresponding saved available times. All-time fitness returns 2,930 daily points with no pending publication. Adding the independent TCX fixture produces 779 eligible heatmap routes with none pending.

Lumberjack's original SHA matches `data/rides/Lumberjack_100.fit`. Its native metrics, 17 climbs, multipart route, lap details, signals and comparison/race interactions load from saved data. A deliberately synthetic profile of 120/140/160/180 bpm, effective 1900-01-01, was applied only to this isolated acceptance account. Explicit analysis rebuilding saves five zone rows, their applied ceilings and classified/unclassified observed time; the saved load uses the heart-rate-zones method. These are fixture thresholds, not verified athlete settings.

Pinned Docker Chromium passed the unchanged critical screens at desktop/light and mobile/dark sizes, and the main pages at both widths in both themes, without diagnostics. The focused final pass also passed Segment Analysis and Progress in all four combinations, including 5/10/20 selection, the yearly summary/table and configured-zone rendering. It exposed a heatmap filter transition that unmounted the map and closed its controls. The correction retains the prior filtered snapshot during loading and updates tiles/overview together; the focused native flow now passes date presets and Full zoom with the same mounted canvas, settled camera, selected pink palette and open filter controls, without browser diagnostics.

## Remaining limits

The fresh run now has both previews for all 1,036 routed activities, including the extra manual TCX fixture. The native replay exposed unnecessary rerendering of already saved images. With the selection/checksum cache guard deployed to the isolated worker, the remaining 924 enrichment workflows drained to zero. After the old worker stopped, database counters advanced from 2,070 to 2,072 image inserts with no additional updates: only the missing light/dark pair was generated. Explicit map rebuilds retain their force-render stage on the same queue. Native builder API acceptance on the existing five-ride local fixture account created a crop from City Climbing, replaced it while preserving its definition ID, reopened the new saved origin and read all 101 ordered route points. The task-owned definition was then deleted. Browser builder/download interactions and the full page-by-page visual comparison with Bike remain separate acceptance work.

The read-only Bike comparison found no original artifact with Lumberjack's exact source SHA, so its existing production rows cannot establish same-input arithmetic parity. A fresh Bike import of the supplied history remains open. Garmin originals import, but the supplied summaries still have no verified original/provider identity relation; no timestamp or filename-stem association has been invented.

Main's checks and release passed after the ingestion quality repairs and compact FIT fix. The live empty application schema was then initialized from the canonical current schema in a guarded transaction: the existing account and PostGIS stayed intact, all application tables were confirmed empty, and all 564 columns matched a fresh schema afterward. Readiness returns HTTP 200. This is schema/readiness evidence, not an authenticated production history import.

The SQL pass exposed a direct segment foreign key on per-effort split facts that made effort-view publication wait on a shared definition lock. The fresh schema now relies on the existing effort-owned cascade and retains the indexed segment identity. The original five-second lock-isolation test stays unchanged; no timeout or check was relaxed.
