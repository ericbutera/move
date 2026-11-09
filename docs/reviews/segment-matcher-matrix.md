# Reviewed segment matcher matrix

The matrix in `data/segment-matches.json` covers ten Move recordings against all 18 fixed definitions. Every pair is explicit, including empty results. Positive entries pin ordered, inclusive native sample indexes; tests compare durations against the original timestamps. The existing recording manifest verifies exact source bytes and ordered samples before matching. The geometry manifest independently pins each definition's full curve. These are repository fixtures, not production import acceptance.

The strict matrix includes known historical false negatives. The [owner-confirmed positive corpus](../testing/segment-effort-references.md) is the required product acceptance reference for ING-33; current empty results for -g and Jam Sesh are not negative product examples.

## Source correspondence with Bike

Bike's reference is `bike-rs/api/tests/fixtures/segment_matching/README.md`. Move's `chickenleg_5.fit` is byte-identical to Bike's `city_02.fit` (SHA-256 `3cd41734031bc63a0d8edffc5c7c62e20b37a6cfbd2431fd2d389bc2f3773190`). Both unmarked recordings also have identical bytes across the repositories. Move's City Climbing recording is different from Bike's city_01; Bike's commons_01 has no identical Move recording. Do not infer correspondence from similar ride names.

## Restored and rejected pairs

| Recording / definition | Reviewed result and reason |
| --- | --- |
| chickenleg / Breakin The Law | Two windows: 6249–6337 and 16576–16646. Corresponding-distance comparison rejected maximum errors of 56.5 and 50.8 m. Independent nearest-polyline measurements put the recorded points within 33.0 and 31.7 m of the fixed curve. Ordered alignment accepts both under the unchanged limits. |
| unmarked_01 / Not-So Holy Grail | Window 5093–5368. Old mean error was 32.7 m because the cumulative lengths drifted. Ordered alignment mean is about 6.9 m; recorded points remain within 20.4 m of the definition. The later end visit is an overlong detour and stays rejected. |
| unmarked_02 / VST Clockwise | Window 6874–7651. Old maximum error was 72.3 m. Ordered alignment mean is about 10.9 m, and recorded points remain within 28.7 m of the curve. The earlier start visit includes a prelude; the closest valid endpoint pair selects the actual traversal. |
| unmarked_02 / Rally Back | Window 12820–13087. An earlier end visit is 35.5 m from the endpoint; the retained end is 3.7 m away. Both curves fit, so endpoint quality preserves timing rather than favoring the earlier window's slightly lower mean error. |
| chickenleg / -g | No match: the nearest start is 41.3 m away, beyond the existing 40 m limit. Do not silently broaden the endpoint rule to satisfy Bike's more permissive expectation. |
| unmarked_01 / Jam Sesh | Current matcher returns no match because the candidate is 133.3% of the fixed route length and differs from the narrow curve corridor. The owner supplied this exact ride as the 5:04 Strava personal best; it is a known false negative tracked by ING-33, not evidence of correct product behavior. See the [historical reference corpus](../testing/segment-effort-references.md). |
| unmarked_01 / Holy Grail Single Track | No match: the recorded path has an approximately 70.3 m excursion near sample 6553, outside the 50 m corridor. Ordered alignment still rejects it. |
| VST Saplings trophy / VST Clockwise | No verified match: incoming progress at samples 1870 and 2013 is speed-estimated. Nearby geometry cannot make those intervals verified evidence. |
| Lumberjack, Marquette, Palmer | No matches against these definitions. Their native observations remain valid input; no local definition should manufacture a traversal in a different area. |

Unchanged positives include F-BOMB IN/OUT, Adderall, Country Club Boys, East Side Flow, Hickory Hills, Hick's Descent, FMR and the local connector. Repeated efforts are pinned individually. The TCX recording supplies ten traversals; City Climbing supplies seventeen. City Climbing's separate SQL fixture checks the same matrix through saved API reads and retry replacement.

Bike's nearby-connector negative fixture was inspected directly through Move's normalization and matcher and returned no match. The committed synthetic cases cover wrong curves, interior detours, reverse direction, shortcuts, gaps, estimated progress and repeated laps without adding another private original.

## Matching contract

Keep the endpoint, route-distance, mean-error and maximum-error limits in the [segment specification](../specs/segments.md). Align samples monotonically in source order instead of forcing equal distance fractions to correspond. Every paired point stays within the existing maximum; averaging cannot excuse a remote excursion. Select the closest endpoints among valid overlapping windows and retain adjacent lap boundaries. Geometry and source observations are never stretched or rewritten.

This is a reviewed regression contract, not a generator that automatically blesses new output. Changing an expected window requires reviewing native endpoints, continuity and geometry. Native parser changes still require the separate recording-fidelity contract. Rebuild existing saved segment matches explicitly; the fixture results do not establish that deployed history has been repaired.
