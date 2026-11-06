# Same-source Move and Bike history comparison

The retained Strava ZIP was read back from Move's immutable object store and SHA-verified against the exact ZIP supplied to a fresh Bike import. Inputs and reports remain private and outside Git. Bike ran current Rust source 7b871c02; the saved Move baseline is the fresh-schema dataset described in [current acceptance](current-ingestion-acceptance.md). Its recording calculations are unchanged by the later route-presentation correction.

## Completion and supported inputs

Bike completed its ordinary archive/ActivityImport workflows with 1,104 activities and zero failures. Its ZIP has 1,128 members: 1,125 supported native members, two app-upload JSON files and the CSV. Move additionally supports those JSON originals and the five CSV-only activities: its same retained archive completed 1,132 entries with 1,111 unique activities. Repeated native bytes account for the remaining entry/activity difference. A separate manual TCX fixture makes the saved Move comparison dataset contain 1,112 active activities.

All 1,104 Bike originals pair to a selected Move recording by exact original SHA. The runtime comparison counted 1,125 Bike fitness workflows for this one archive. Move's enclosing archive scheduled one finalizer and one fitness publication, as verified in the current acceptance history. These are logical invocation counts; this run does not claim a controlled cross-language timing benchmark.

## Numerical differences and provenance

Native FIT measurements generally agree exactly; elapsed durations retain fractional precision in Move. The largest distance/time difference is the complete twelve-session source: Move retains all sessions and observations while Bike uses a single-session summary. Native GPX/TCX fallback distances use saved plausible intervals in Move, avoiding unsupported jumps and explicit breaks. Native heights and observations remain unchanged.

Moving time differs because Move can use the archive's verified provider moving duration where the native format has no moving declaration. Bike frequently uses timer/elapsed duration under its moving-time field. FIT end times also differ: Move follows declared start plus elapsed duration and retains summary-write time separately; see [native timing evidence](fit-summary-time.md).

TCX declared lap metrics keep precedence over sample summaries. For example, the native 3,600-second lap explicitly declares 68 bpm and its 60-second lap declares 109 bpm: Move saves their timer-weighted 68.6721 bpm, while Bike reports the sample-derived 103 bpm. Cadence differences similarly include native session declarations, fractional cadence and sample aggregation. Missing native totals can gain supported observation fallbacks with their own provenance.

The comparison exposed missing speeds in 52 GPX and 27 TCX recordings without native speed readings. The shared frame fallback now uses saved GPS/counter distance intervals for missing chart/playback speed and missing summary maximums. It preserves native values and rejects broken, untimed, long, unsupported or speed-estimated-distance intervals. All 79 originals replayed with finite maximums and saved chart speed values, with unchanged raw observation fingerprints. Fresh authenticated GPX and TCX uploads then completed their ordinary DAGs: the GPX saved 1,842 chart speeds and a 12.1201 m/s maximum; the TCX saved 1,802 chart speeds and a 6.5640 m/s maximum. Both retained exact original hashes and null raw speed fields. Mobile detail tables and speed charts rendered without browser diagnostics. The two task-created activities were deleted afterward, preserving the existing five rides and eighteen definitions.

## Matching and presentation

FMR matching totals and times intentionally differ. Bike's ordinary endpoint threshold is 50–140 m, with broader fallback rules. Move requires complete ordered shapes, supported continuity and closest endpoint anchors; a 112 m definition has an approximately 9 m endpoint radius. Three old Bike attempts have no observed point within 60 m of the definition start. Those rejected partial/remote attempts are not valid evidence for loosening Move's matcher. In paired modern recordings, Bike often starts tens of metres before the definition and produces longer times. The saved Move yearly/split/theoretical results remain tied to its own exact windows.

The presentation review used real saved data in both applications at desktop/mobile widths and both themes. Move's forty destination captures have no browser warning/error/HTTP diagnostics or overflow. Bike's reference captures exposed its own mobile Account overflow and heatmap revision conflicts during ingestion; these were not copied into Move or reported as clean Bike validation. The native builder/download and map/header corrections are detailed in [current acceptance](current-ingestion-acceptance.md). A final critical-screen pass on completed Bike history selected real efforts in comparison and fullscreen race at both widths and themes without diagnostics. The remaining mobile playback difference is corrected in the shared controls: elapsed/total stays visible, the timeline uses its own full-width mobile row, and play uses the theme primary color.

## Garmin standard export

The standard Garmin export is the supported input; no additional user mapping file is required. Its uploaded-original ZIPs are processed through the normal archive and ActivityImport workflows. The supplied full format is undergoing the final native acceptance pass. Unknown summary relations do not prevent native original ingestion or authorize timestamp/filename guesses.
