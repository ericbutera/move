# Reviewed segment matcher matrix

The matrix in `data/segment-matches.json` covers ten Move recordings against all 18 fixed definitions. Every pair is explicit, including empty results. Positive entries pin ordered, inclusive native sample indexes; tests compare durations against the original timestamps. The existing recording manifest verifies exact source bytes and ordered samples before matching. The geometry manifest independently pins each definition's full curve. These are repository fixtures, not production import acceptance.

The strict matrix includes known historical false negatives. The [owner-confirmed positive corpus](../testing/segment-effort-references.md) is the required product acceptance reference for ING-33; the earlier empty results for -g and Jam Sesh are not negative product examples.

## Source correspondence with Bike

Bike's reference is `bike-rs/api/tests/fixtures/segment_matching/README.md`. Move's `chickenleg_5.fit` is byte-identical to Bike's `city_02.fit` (SHA-256 `3cd41734031bc63a0d8edffc5c7c62e20b37a6cfbd2431fd2d389bc2f3773190`). Both unmarked recordings also have identical bytes across the repositories. Move's City Climbing recording is different from Bike's city_01; Bike's commons_01 has no identical Move recording. Do not infer correspondence from similar ride names.

## Restored and rejected pairs

| Recording / definition | Reviewed result and reason |
| --- | --- |
| chickenleg / Breakin The Law | Two windows: 6249–6337 and 16576–16646. Corresponding-distance comparison rejected maximum errors of 56.5 and 50.8 m. Independent nearest-polyline measurements put the recorded points within 33.0 and 31.7 m of the fixed curve. Ordered alignment accepts both under the unchanged limits. |
| unmarked_01 / Not-So Holy Grail | Window 5093–5368. Old mean error was 32.7 m because the cumulative lengths drifted. Ordered alignment mean is about 6.9 m; recorded points remain within 20.4 m of the definition. The later end visit is an overlong detour and stays rejected. |
| unmarked_02 / VST Clockwise | Window 6874–7651. Old maximum error was 72.3 m. Ordered alignment mean is about 10.9 m, and recorded points remain within 28.7 m of the curve. The earlier start visit includes a prelude; the closest valid endpoint pair selects the actual traversal. |
| unmarked_02 / Rally Back | Window 12820–13087. An earlier end visit is 35.5 m from the endpoint; the retained end is 3.7 m away. Both curves fit, so endpoint quality preserves timing rather than favoring the earlier window's slightly lower mean error. |
| chickenleg / -g | Two owner-confirmed traversals: 6526–6641 (115 seconds) and 16762–16858 (96 seconds). The supplied Strava results independently identify both efforts. The former 40 m endpoint gate rejected the nearest start at 41.3 m before evaluating the complete curve. Endpoints now use the existing whole-curve maximum corridor, capped at 50 m; ordered shape, distance, direction and continuity checks remain required. |
| unmarked_01 / Jam Sesh | Required match at 4071–4375 (304 seconds), alongside unmarked_02 at 4759–5173 (414 seconds). The former 120% length ceiling and absolute corridor veto were false negatives for the owner-confirmed historical course. See the [historical reference corpus](../testing/segment-effort-references.md). |
| unmarked_01 / Holy Grail Single Track | The earlier strict algorithm rejected an approximately 70.3 m excursion near sample 6553. That alone is not independent wrong-course evidence; local departures now undergo bidirectional coverage and ordered alignment. |
| VST Saplings trophy / VST Clockwise | Incoming distance estimates at samples 1870 and 2013 do not veto accepted GPS traversal. Playback still retains those progress gaps. |
| Lumberjack, Marquette, Palmer | No matches against these definitions. Their native observations remain valid input; no local definition should manufacture a traversal in a different area. |

The same endpoint correction restores -g in Full_stop (2337–2455, 118 seconds) and City Climbing (2636–2759, 123 seconds), also present in the supplied Strava results. The TCX FMR Full fixture gains its second traversal at 5378–5427 (49 seconds): its endpoint distances are 3.7/28.2 m and its recorded distance is 338.3 m against the 340.5 m definition. The former 27.2 m endpoint gate rejected that finish even though it fits the existing whole-curve corridor. All previously pinned windows remain unchanged.

Unchanged positives include F-BOMB IN/OUT, Adderall, Country Club Boys, East Side Flow, Hickory Hills, Hick's Descent, FMR and the local connector. Repeated efforts are pinned individually. The retained TCX regression windows cover eleven traversals; City Climbing covers eighteen. City Climbing's separate SQL fixture checks the same matrix through saved API reads and retry replacement.

Bike's nearby-connector negative fixture was inspected directly through Move's normalization and matcher and returned no match. The committed synthetic cases cover wrong curves, interior detours, reverse direction, shortcuts, source breaks, GPS dropouts, independent estimated progress and repeated laps without adding another private original.

## Matching contract

The current [segment specification](../specs/segments.md) defines two acceptance profiles: the tightly supported complete curve, followed by bounded historical departures with bidirectional course coverage. Prefer the tightly supported window when both are available, then select the closest endpoints within a profile. This preserves City Climbing’s Breakin The Law 1798–1870 and FMR Full 17864–17916 windows instead of adding an endpoint loop. Keep adjacent lap boundaries and retain all source observations and geometry. Empty strict-matrix entries are unlabelled; reviewed remote routes and synthetic reverse, shortcut, partial, sustained parallel, remote-detour and source-break cases provide independent negative coverage.

This is a reviewed regression contract, not a generator that automatically blesses new output. Changing an expected window requires reviewing native endpoints, continuity and geometry. Native parser changes still require the separate recording-fidelity contract. Rebuild existing saved segment matches explicitly; the fixture results do not establish that deployed history has been repaired.

## Read-only historical replay, November 9, 2026

The updated matcher was replayed locally against saved production observations and the five exact saved segment definitions. Candidate activities were associated by segment and supplied date, with separate source windows for repeated efforts. This is date-based recognition evidence, not independently verified Strava-ID lineage for every recording. The seven committed native links additionally pin exact source identity and bounds.

| Segment | Supplied rows recognized | Exact Strava elapsed time |
| --- | --: | --: |
| -g | 43 / 43 | 37 |
| Jam Sesh | 69 / 69 | 63 |
| southerly grinder grail | 30 / 30 | 30 |
| Saplings 2.0 | 37 / 37 | 35 |
| F-BOMB OUT | 67 / 67 | 61 |
| Total | 246 / 246 | 226 |

The replay covered 258 activity/segment candidates and took approximately three seconds including local JSON decoding and pure matching. That is not a measurement of Temporal rebuild or database publication time. The database candidate pager skips completed distant zero pairs and loads no samples for remote missing completions; it retains prior positive facts, including global-only positives, for correction.

Fifteen elapsed differences are at most ten seconds. Five larger differences remain for explicit timing review; the matcher retains Move's native bounds and does not substitute provider durations:

| Segment | Supplied Strava activity | Strava seconds | Native seconds | Native window |
| --- | --- | --: | --: | --- |
| Jam Sesh | 9297590704 | 360 | 532 | 837–1075 |
| Jam Sesh | 8044699192 | 432 | 672 | 1370–1602 |
| Jam Sesh | 9209756881 | 468 | 546 | 1302–1551 |
| Saplings 2.0 | 9353819453 | 1219 | 1277 | 661–1125 |
| F-BOMB OUT | 3943155108 | 1043 | 949 | 1105–1802 |

The last previously unrecognized Jam Sesh reference, August 27, 2020 (3975499622), contains one missing GPS sample between valid fixes at samples 913 and 915, two seconds and roughly eight metres apart. Its 857–1070 traversal is 374 native seconds. The short-dropout rule recognizes it while preserving the saved GPS/playback break. Endpoint visits still split at GPS breaks, so a later nearby fix cannot merge into a previous finish visit and extend its timing.

No production facts were written, workflows triggered or private route exports committed. The disposable replay inputs are removed after verification. Recognition on this positive corpus is not evidence of comprehensive false-positive parity with Strava. ING-33 remains open for complete source-ID/timing conformance and saved-history/API verification after an authorized deployment and explicit per-segment rebuild.
