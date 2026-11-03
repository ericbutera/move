# Activity normalization validation

Date: 2026-11-03. Audited implementation: 6660b7212aebabea23793c099b2111b16d4484cc, parser/schema 6, continuity policy 1. This report supplements the [earlier source inspection](activity-history-import.md); its old parser counts do not describe this revision. The [ingestion spec](../specs/activity-ingestion.md) remains the current contract.

This is the version 1 baseline. The follow-up implementation is parser/schema 8 and continuity/progress version 2, documented in the [shared normalization policy](../specs/activity-ingestion.md#shared-normalization-and-progress-policy-version-2). The follow-up below confirms the route fix and records the remaining uncertainty; this baseline is not silently rewritten as a passing result.

## Verdict

The narrow FIT timing repair works on this export corpus, and the adopted GPS thresholds are being applied consistently through saved route generation. **Continuity is not yet sufficient for the activity screens:** twelve FIT originals lose every route edge because GPS and sensor fields arrive in separate rows at the same instant. Fix that handling before treating version 1 as ready for these histories. Keep the approved numerical thresholds while addressing that structural problem.

Elevation correction remains deliberately unimplemented. The current fallback can include obvious initialization artifacts and must not be advertised as corrected ascent or used to claim validated climb production. Chart/sensor gap handling and overlap metadata also need the explicit decisions below. These exports supply evidence, not geographic ground truth or knowledge of Strava's private algorithms.

## Inputs and method

The owner supplied the local 2026 Strava export and 2026-10-29 Garmin account export. Both folders were mounted read-only into the committed Move checks image. Only native activity originals, Strava activities.csv and Garmin activity summary JSON were inspected; unrelated health/account data was excluded. Private originals, source identifiers, detailed audit output and database contents were not added to Git.

- Visit all 1,127 Strava originals and all 35,561 entries in Garmin's five UploadedFiles archives. Use the production FIT header reader to exclude non-activity files, unwrap gzip, then hash the uncompressed native bytes. Decode each distinct payload once with the production FIT/GPX/TCX DecodeSamples functions. Byte equality establishes source reuse, not equivalence of different recordings of a ride.
- Preserve a fingerprint of every ordered decoded sample and each supplied metric. Run the production continuity classifier once, then SummarizeSaved with those decisions. Check accepted route parts against the documented thresholds, source breaks, timestamp direction and intervening source indexes. Compare summary-only fallbacks against source-break-only aggregation; that comparison uses the newly decoded timing on both sides.
- Read Strava metadata through the exact CSV Filename relation and its SI block after Filename. Exercise production enrichment on each decoded original. Compare Garmin summary distance using centimetres-to-metres conversion only for unique start-second candidates. That heuristic is diagnostic and does not authorize linking or replacing data.
- Run ten representative originals through CreateSamples -> SaveDetail -> SaveSummary -> SaveRoute -> selection -> repository reads in an isolated RAM-backed PostGIS database. Compare every source sample, timing field/provenance, summary and saved continuity decision. Compare every stored route vertex with the accepted source observations in that part. Include repeated timestamps/interleaved fields, multiple GPS spikes, both retained and split gaps, elevation initialization, equal FIT bounds, an untimed route and two summary-only FITs.

The corpus scan and database exercise completed without a decoding warning being suppressed. Ten database cases matched the calculated outputs exactly, including the undesirable empty route for the interleaved case. This is direct decoder/repository evidence, not a Temporal execution, object-retention test, HTTP/browser acceptance, deployed import or full-history replay. Detailed scratch output is disposable; repeat the method against the named revision and the retained originals when validating an adjustment.

## Corpus results

| Measure                          | Strava | Garmin |
| -------------------------------- | -----: | -----: |
| Native activity candidates       |  1,127 |  1,084 |
| Successfully decoded originals   |  1,113 |  1,081 |
| Explicitly rejected originals    |     14 |      3 |
| Non-activity FIT entries skipped |    n/a | 34,477 |

There are 1,318 distinct native payloads, including five distinct unsupported/invalid payloads; 1,313 decode successfully. Of those, 868 exact payloads appear in both exports. Different hashes can still describe overlapping activities, so these are source counts, not deduplicated ride counts.

Successful payloads retain 6,309,899 samples, including 5,890,896 valid GPS pairs. There are 105 GPS-free recordings, one 51-point untimed route, and two valid sample-free native summaries. The one untimed route and two sample-free summaries account for three recordings with no timed sample; sample-free native sessions can still have valid session times. No decoded source observation or supplied metric changed during continuity classification and aggregation.

Remaining failures comprise one actual multisession FIT payload, two malformed historical FIT payloads with field-width/padding diagnostics, and two app-upload JSON payloads. Repeated occurrences explain the larger per-export rejection counts. Five further Strava CSV rows have no original filename; those metadata-only rows are outside the 1,127-original scan. These remain explicit unsupported shapes under the existing spec.

## Timing

All 179 distinct FIT payloads with exactly equal native bounds and positive recorded elapsed received a supported later end; 178 had elapsed over a minute. Of these, 113 use start plus recorded elapsed and 66 use the last observed sample because the elapsed candidate does not contain the observations. All repaired selected bounds contain the timed observations. Native start/end, recorded elapsed/timer values and repair/conflict provenance remain retained.

Two other sources still have a sample one second outside supplied bounds: one begins a second before session start, and one ends a second after session end. These bounds are not equal, so the narrow repair correctly leaves them alone. There are 326 selected-span versus recorded-elapsed discrepancies exceeding the earlier diagnostic screen of max(5 seconds, 1 percent). That is not evidence that 326 sessions should be rewritten: finalization, pauses and source duration conventions differ. Likewise, 140 sources declare timer longer than elapsed, but the largest difference is only 1.901 seconds; preserve those distinct native values rather than imposing a new ordering constraint.

**Recommendation:** keep the narrow repair. Before CreateActivityViews, define handling of negative/pre-start offsets, trailing samples, repeated timestamps and reversed source time. Preserve source order and distinguish chart wall-clock offsets from recorded elapsed, timer and moving totals. Do not solve display conflicts by clamping, sorting away observations, stretching the timeline or broadly rewriting session bounds.

## GPS thresholds and recorded measurements

Current decisions reject 21 GPS endpoints across eleven distinct decoded sources, split one long-gap edge, and preserve nine time-reversal boundaries. No output edge violates the documented policy, bridges an explicit source break or skips an intervening source index. This invariant check proves consistent implementation; it does not establish that every retained path represents real travel. No distance-only or antimeridian condition was exercised by this corpus; synthetic boundary tests remain necessary.

The rejected edges include 318.694 metres in two seconds while recorded speed is 10.049 m/s and the cumulative distance increases 317.10 metres. Another covers 383.708 metres in two seconds with recorded speed 9.825 m/s and a counter increase of 368.39 metres. Low recorded speed cannot make those GPS edges valid, and the cumulative counter can carry the same error. The nearest rejected speed is about 45.85 m/s, paired with recorded speed 0.98 m/s. The examples support retaining the 45 m/s screen, without establishing a universal false-positive rate.

Native activity totals remain authoritative even after a bad route edge is excluded. Only one source's missing-total fallback changes compared with source-break-only aggregation: excluding a 657.573-metre edge across 685 seconds lowers GPX distance from 7,577.231 to 6,919.658 metres and ascent from 75.7 to 75.5 metres. This is a continuity-limited estimate, not recovered travel through the missing interval. Reported average speed changes with that distance; supplied summaries remain unchanged.

**Recommendation:** keep Bike's 45 m/s and 5 km screens, preserve source observations and native totals, and label the fallback lineage accurately. Route cleanup must not be presented as a correction of recorded distance or speed.

## Required adjustment: interleaved observations

Twelve FIT sources have 123,462 valid GPS observations but no route part with two vertices. They alternate partial Record messages: a sensor/cumulative-distance row without coordinates followed by a GPS row with the same timestamp. Version 1 treats each missing coordinate pair as a gap, so all fixes become singleton parts. One representative retains 46,634 observations, including 23,316 GPS fixes, yet publishes no route. The database exercise confirms that this is saved behavior, not an audit-only artifact.

A non-published sensitivity experiment groups only consecutive equal supplied instants, marks a group boundary when any member declares a source break, retains every GPS observation in source order, and treats a sensor-only row as supplemental only when that same group contains GPS. It recovers route parts in all twelve sources while still applying Bike's screens. The sources also contain multiple GPS observations at some equal instants; do not deduplicate or average those positions. This experiment does not implement or approve a replacement policy.

**Recommendation, before merge/route acceptance:** define timestamp-group semantics for partial observations in the shared normalizer. Preserve all raw rows and source indexes, explicit breaks, reversed time, ambiguous/missing time and true GPS-free intervals. Save the actual source-index predecessor for derived edges when rows are skipped, so route geometry, fallback metrics and future overlays agree. Simply keeping the last GPS fix across arbitrary sensor rows would hide real dropouts. Add synthetic FIT cases for sensor-first/GPS-first groups, multiple fixes per instant, a break inside a group, an entirely GPS-free instant, unknown time and groups straddling SQL batch boundaries. Publish a versioned decision and explicitly reprocess affected retained originals; GET must not repair them.

This belongs within CreateActivitySamples and its shared decisions. It does not require another provider workflow or change the DAG ordering. Later summary, route and display stages must consume the saved decision/index relation.

## Long gaps and display continuity

Version 1 still connects 429 edges spanning at least 60 seconds across 125 sources. Of these, 136 span at least 120 seconds. Most represent little displacement, which can be a pause or position drift; the data cannot establish the path between observations. The largest retained displacement above 100 metres is 155.735 metres across 176 seconds. Bike's strict displacement >200-metre condition intentionally leaves it connected.

| Alternative screen, holding all other decisions fixed | Additional split edges | Affected sources |
| --- | --: | --: |
| At least 120 seconds, displacement >100 m | 1 | 1 |
| At least 120 seconds, displacement >50 m | 1 | 1 |
| At least 120 seconds, displacement >10 m | 13 | 10 |
| At least 120 seconds, any positive displacement | 119 | 58 |
| At least 60 seconds, displacement >200 m | 0 | 0 |
| At least 60 seconds, displacement >100 m | 1 | 1 |

**Recommendation:** do not select a universal 100-metre cutoff merely to remove one example. Keep policy 1's approved map behavior explicit, and decide a separate maximum observation interval for display/training/matching consumers before producing those outputs. A short spatial connection does not justify drawing a sensor line through many unobserved minutes, holding a heart-rate reading across that interval or declaring a complete timed traversal. Any route-policy adjustment needs a reviewed version, boundary fixtures and reprocessing, including the interleaved-row fix above.

## Elevation and speed quality

All eighteen diagnostic elevation jumps above 100 metres within at most two seconds remain on metric-continuous edges; seventeen occur within the first two incoming edges. That diagnostic is not an approved filter. The GPS policy cannot detect a vertical initialization reset while horizontal displacement is tiny.

One GPX begins with a +146.2-metre height change in one second and derives 607.2 metres of ascent. A Garmin FIT with the same start and initialization artifact retains recorded ascent of 352 metres, while its own raw positive deltas sum to 639.6 metres. These are different recordings/sample sets with a long gap in the GPX; neither the 146.2-metre jump nor a matching start alone explains or authorizes replacing the whole total.

Seven FIT sources also produce a sample-derived maximum speed of exactly 64.536 m/s. A GPS screen does not validate recorded speed samples, and this repeated value is suspicious; its meaning is not established as an invalid-value sentinel. Preserve the original and investigate the producer/schema before rejecting a numeric value or displaying it as a trustworthy peak.

**Recommendation:** keep raw elevation and native totals, but prioritize a separately versioned initialization/noise model before corrected ascent or climbs. Define sensor-quality/provenance rules for sample-derived peak speed separately from GPS acceptance. Do not copy the GPS 45 m/s threshold onto every recorded sensor or introduce a global height-jump cutoff from this corpus alone.

## Metadata and overlap

The exact Strava CSV relation enriches 1,113 decoded originals: 1,064 titles change, 17 sports change, 1,111 missing moving durations are filled and twelve gain explicit virtual context. Those twelve are also byte-identical Garmin originals; their native TCX alone does not establish virtual travel. Under the current first-canonical-descriptor rule, importing Garmin first can prevent later Strava-linked context/title/moving enrichment at the same recording version. These twelve happen to be GPS-free, so this observation does not prove a heatmap leak, but classification and summaries can depend on import order.

Sixteen Strava distances and nine Garmin start-matched candidate distances differ from native values by more than max(100 metres, 2 percent). The 1,095 Garmin summaries yield 1,076 unique start-second candidates. Start agreement is not an authoritative provider-original identity relation, and cropping/edits can explain disagreements. Native-preserving precedence is working as specified; blanket provider-wins replacement is not justified.

**Recommendation:** retain explicit provider-original associations independently of immutable native measurement snapshots, and define deterministic metadata enrichment when a verified relation arrives after another archive. Preserve user edits, owner/source foreign keys and late-version/deletion fences. Test both archive orders and conflicts. Do not guess a Garmin join or automatically replace differing originals.

## Delivery priorities

1. Fix and validate partial-row/timestamp-group continuity before accepting these routes or merging the current normalization work as ready for history use.
2. Define display/sensor interval rules and chart time-axis behavior before CreateActivityViews; investigate the repeated peak-speed value.
3. Define late linked-metadata enrichment independently of source measurement replacement, with both archive orders covered.
4. Validate separately versioned elevation correction before corrected totals or climb publication. Keep multisession, malformed legacy FIT, app-upload JSON and metadata-only publication explicitly unsupported until their adapters/models exist.

No approved thresholds, stored application data or production workflow behavior were changed by this audit. The draft PR remains reviewable with the limits above; no production deployment, backfill or merge is implied.

## Follow-up: shared normalization and plausible progress

The follow-up normalizer was audited at d7d4bc3 with parser/schema 8 and continuity/progress version 2. Its rules and shared entry points are defined in the [current normalization spec](../specs/activity-ingestion.md#shared-normalization-and-progress-policy-version-2). The version 1 route blocker above is fixed; this does not imply that future race, segment or chart screens are already connected.

The follow-up reruns all 1,313 previously decoded distinct payloads from the retained originals, including all 6,309,899 observations. The five distinct baseline unsupported payloads remain outside this projection audit; it does not claim a new adapter or full-history support.

| Result | Follow-up output |
| --- | --: |
| Interleaved FIT sources regaining route parts | 12 of 12 |
| Valid GPS observations retained in source rows | 5,890,896 |
| Suspect GPS endpoints excluded from geometry | 35 |
| Stored-output route parts / vertices | 2,138 / 5,889,349 |
| Equal-bound FIT repairs retained | 179 |
| Supplied metric values or source observations rewritten | 0 |
| Positive counter increments reduced by the plausibility model | 2,959 across 375 sources |
| Intervals using bracketing-speed estimates | 2,515 across 366 sources |
| Progress gap frames, including explicit source/timer boundaries | 3,331 across 1,138 sources |
| Previously derived 64.536 m/s peaks excluded from the new fallback | 7 |

The fourteen additional rejected GPS fixes become visible when the twelve partial-row recordings are correctly compared across their same-instant sensor rows. Source-order checks found no route edge that skipped an actual GPS-free instant, explicit break, time reversal, or policy-rejected displacement. Stored predecessor indexes correspond to the preceding accepted fix in each route part.

The model uses 6,015,824 counter increments, 162,231 connected GPS increments and 2,515 speed estimates. Its 29,520.708 metres of reductions from positive native counter increments are **policy corrections, not independently proven measurement error**. Every timed increment remains within the documented absolute/contextual support envelope, part-local progress never decreases, and subsequent counter values do not restore a discarded offset. Speed estimates and incomplete coverage remain explicit; do not represent these aggregates as a recovered exact trajectory or force their sum to equal the native distance.

The export review also caught a draft double-counting error: filling flat counter intervals from GPS while retaining a later counter catch-up overcounted movement. The final model preserves supplied zero increments. A focused quantized-counter regression pins a 0 -> 0 -> 10 -> 15 metre source sequence to 15 metres of progress, without inserting extra GPS movement. In one retained source, available progress now equals its 2,268.31-metre recorded distance while raw GPS deltas total 2,440.962 metres; agreement here is a consequence of using the source increments, not a total-rescaling rule. Other sources retain different known-interval versus native totals because of gaps and corrections.

Ten representative originals were then republished into a separate RAM-backed PostGIS database with the version 8 code. Source samples, timing/provenance, native summaries, saved continuity decisions and every generated route vertex matched the projected outputs. SQL-bounded selected-recording progress windows also matched the saved increment, source, part, status and estimated flag. The 46,634-row interleaved case now publishes 137 route parts instead of none. Summary-only and untimed outcomes remain valid.

Normal hook checks passed: Go formatting, lint with zero issues, the complete Go suite including the RAM-backed repository cases, documentation and generated contracts. Synthetic cases cover partial FIT message order, same-instant breaks, unknown/reversed time, repeated fixes, a group across the SQL batch boundary, counter jumps/resets/quantization, exact progress tolerances, subsecond intervals and saved-output ownership/deletion guards. These results do not establish deployment, a Temporal upload execution or browser/race-viewer acceptance.

The pure shared functions are internal/recording.ProjectSamples and SummarizeProjected. The selected-recording Progress repository reader supplies saved part-local progress, incoming increment/source and predecessor source index. Segment definition may normalize its own complete supported input with the shared functions; matching/playback for a saved activity must consume its saved policy version and source-indexed decisions. Do not normalize a clipped sample window independently or substitute the raw counter for corrected progress.

Remaining accuracy work includes independent calibration of the contextual tolerance, precise display interpolation for coarse/quantized counter updates, elevation initialization/noise correction, and deterministic late provider metadata. Counter plateaus are retained source evidence, not permission to invent movement. Estimated or gapped intervals cannot establish verified competitive results; the exact source-index window and route/time coverage must qualify an effort. Correction can constrain implausible updates without proving the athlete's exact movement between observations.
