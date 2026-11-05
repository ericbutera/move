# Activity and segment surfaces

This contract extends the [ingestion contract](activity-ingestion.md) and [segment management](segments.md). [TODO](../TODO.md) owns delivery status. Bike's components, DaisyUI layouts and interaction rules are the visual source of truth. Leaderboards and achievements are embedded in segment and activity detail (with compact activity-feed highlights), never standalone destinations. Shared card headers, data grids, Search/Clear filter bars and compact action menus preserve Bike's layout within Move's stricter component limits. Only supported Move capabilities appear in navigation; missing Bike producers remain explicit backlog items.

## Saved stages

```mermaid
flowchart TD
  Samples --> Detail --> Summary --> Route --> Select
  Select --> Signals
  Select --> Preview
  Select --> Heatmap
  Select --> MatchSegments
  MatchSegments --> EffortViews --> Standings --> Achievements
  Select --> Fitness
```

Every node is a named Temporal activity, except bounded matching/history child workflows. Activities pass owner/activity/recording/checksum references only. Native samples and native lap declarations are saved together. No GET parses, repairs, recomputes ranks or enqueues workflows. Explicit analysis rebuilds use these same activities. Independent optional failures do not hide saved activities.

## Segments, comparison and playback

Definitions remain owner-scoped and immutable. Detail reads return compact metadata and separately bounded geometry, efforts and selected-effort views. Effort IDs and sample windows identify traversals. Saved ascent and net grade use full recorded height coverage, with null for missing coverage and zero for measured flat routes. Both activity and segment tables label these as ascent and grade; they do not imply elevation correction. Only current selected, non-deleted activities contribute. Untimed efforts stay visible without ranks, awards or fabricated playback. Unusable/gapped/estimated intervals cannot create a verified timed effort. Selected comparisons accept at most eight distinct UUIDs, all authorized against the segment's owner; preserve request order.

Persist progress-aligned effort points once, bounded to 2,000 eligible GPS observations per effort, with real elapsed time, source sample indexes and nullable sensors. The existing view stage joins supplemental rows through the shared same-instant observation frames and consumes saved GPS/progress decisions; it never reclassifies source quality. Speed uses the same supported range as activity charts. Reduce by eligible point order, retain both endpoints and carry skipped continuity breaks forward. Cadence, heart rate, power, speed and elevation interpolate only when both neighboring values are present; zero remains supplied. Exact endpoints return their own values, and playback hides markers inside a saved break. Never infer constant speed between start and finish. The UI compares time at shared distance progress, interpolates only within saved continuous observations, and reports gaps from the live leader. Playback uses Bike's 0.10, 0.25, 0.5, 0.75, 1, 1.25, 1.5, 2, 3 and 4 multipliers. Cards retain selection order. Following updates center without resetting manual zoom. Selection and date filters live in the URL; other lists use shared numbered pagination. Detail and race use the shared Route light/Fiord styles.

## Standings and awards

Standings are persisted per owner-scoped definition over current valid timed efforts. Equal durations share competition rank (1,1,3); deterministic ties sort by exact effort start then effort ID. Personal leaderboards display all attempts and date-filtered attempts; these populations never imply cross-owner publication. Date filters select attempts; displayed competition ranks remain all-time. Cross-owner public sharing requires an explicit future privacy contract.

Personal awards are saved chronological first effort, personal best and matched personal best events. Each effort compares only with earlier timed efforts in that owner's segment history, so later faster efforts do not erase earned awards. Retries replace an equivalent history atomically. Deleting/replacing an input removes stale awards and rebuilds affected standings/history using the same stage. List highlights are loaded in the summary query without one request per activity.

Current personal ranks and earned events have separate badges in the shared activity/segment effort presentation. Current ranks use Bike's PR, 2nd best and 3rd best labels, then explicitly personal top-ten places. Equal durations retain the saved competition rank rather than being numbered by row position. An earned first effort, PR or matched PR remains visible beside the current result, including after an effort leaves the top ten. Compact feed highlights use saved current personal podium ranks: PR in gold, 2nd best in silver and 3rd best in bronze. The existing summary stage publishes the full podium count and at most ten references, ordered by rank and exact effort start. Historical awards remain separate on effort details. No public KOM or cross-owner podium is implied.

## Preview images and heatmaps

A dedicated Move renderer deployment reuses Bike's internal gRPC snapshot worker and pinned artifact. A separate secret protects it; it has no public ingress. Preview generation reads saved route parts, calls the worker for light/dark images and stores bytes with concrete recording/style identity. Move's worker accepts explicit disconnected parts and renders one MultiLineString over Bike's pinned light/dark basemaps, without invented bridges. API reads only current authorized cached images; unavailable previews have explicit UI states.

Heatmap preparation reads saved eligible continuous route parts. Known indoor, virtual and non-cycling recordings never contribute; unknown outdoor context follows Bike's current owner-private policy and is labeled in the contract. Preserve part boundaries and exclude invalid GPS; never join across gaps. Store per-activity contributions and spatial indexes. Saving or replacing the activity selection initializes its owner, recording/checksum, current sport, start date and eligibility in the same transaction. An eligible row without geometry is pending; unsupported sport, known indoor/virtual context or no source route is ineligible. Duplicate selection retries do not reset an existing contribution. The existing heatmap stage verifies the selected activity and actual recording checksum, then stores the full multipart route transformed to Web Mercator plus scalar geographic bounds. It holds only that activity selection through publication. Metadata reads saved facts without joining source records or computing geometry extents; tiles filter and clip saved map coordinates without transforming history again. Tiles count a distinct activity once per location; sample density and retry count do not add heat. Render transparent 512px thin blue centerlines with Bike's fixed count/alpha bands. Filter by canonical sport and activity start (inclusive from, exclusive to). Bound tile coordinates, metadata and viewport queries. Authorize all reads against the owner; private tile responses must not enter shared caches. Reclassification, deletion and replacement invalidate previous contributions transactionally before stale output can be served. Rebuild publication verifies selected recording/checksum and current eligibility again. Sport edits and replacement initialize the new pending/eligible facts after scoped invalidation; cosmetic edits preserve completed geometry. Deletion removes the row. Migration retains valid completed contributions and initializes missing selections as pending, with no route rebuilding or unattended replay.

## Bounded activity route display

The activity map and preview consume the saved route availability: ready, empty or unavailable. A ready simplified route is labeled; an unavailable route explains whether it exceeds the point or separate-part display limit and confirms that the original is retained. The existing route producer owns the display geometry, preserving full source geometry and disconnected parts. The same bounded read supplies map snapshots. See the [ingestion display contract](activity-ingestion.md#bounded-route-display) for limits and simplification policy.

## Shared activity presentation

All human-readable dates use the shared formatDateTime function: January 5, 2026 7:05pm. Recorded offsets are applied when supplied; other timestamps use UTC consistently across server and browser rendering. Calendar-only facts use the same function without inventing a time; native date input values remain ISO dates.

Activity list and summary tiles prefer recorded moving time, then timer time, then elapsed time. The label identifies the selected measurement, and zero remains a valid measurement. The fallback never fills missing persisted moving time.

Activity maps use Bike's in-map basemap picker and navigation Layers control. Segments are initially visible and climbs hidden; checkbox changes preserve the viewport and selection. Missing matches remain empty rather than fabricated overlays. Heart-rate zones require dated user thresholds and usable timed readings; unavailable results link to account settings and explicit analysis rebuilding.

## Yearly segment bests

The existing standings stage selects each UTC effort year's fastest dated, valid timed attempt from the same saved facts it already reads. Exact start time and stable effort ID break equal-duration ties. It saves the winner, source links and improvements against the previous recorded year and first recorded year atomically with standings and the segment summary. Missing years are omitted; the first year's previous-year improvement is absent. Fractional seconds are preserved.

The owner-authorized yearly-best endpoint reads these saved results in pages of 25, newest first, and resolves current activity titles only for the displayed page. It does not calculate winners or changes on GET. No summary publication remains distinct from completed empty history. Effort deletion/replacement cascades only the affected winner; the existing finalizer republishes remaining years. Segment detail reuses the shared card, data grid, pagination and date formatter, with a chronological line chart for the current page. Segment-result invalidation refreshes the yearly view after publication. No additional workflow or coordination system is introduced.

## Splits and theoretical best

Effort-view production computes 5, 10 and 20 equal-distance-progress sections from full accepted observations before playback reduction. The shared trace retains normalization and continuity decisions. Boundary time is linearly interpolated between adjacent continuous observations; stationary time belongs to the next section, and any stationary tail remains in the final section. Sections conserve the effort's elapsed duration. Missing timing, reversals, breaks and incomplete progress cannot supply splits. Fractional times are preserved.

The enclosing segment finalizer invokes the named CreateSplitBests activity once per definition after matching and effort views settle. It reads generated split facts, selects each section's fastest times, saves the sum as theoretical best, and saves each effort's total and per-section available time. It retains three section leaders, breaking ties by exact start and stable effort ID. This stage is independent of standings and historical awards; it does not rebuild fitness or load native observations again.

Split facts, per-effort totals, section winners and the aggregate summary have direct source/owner references and indexed activity/recording links. Source deletion cascades only its own results. If a winning section disappears before finalization, the bounded read reports pending rather than serving a partial theoretical best. Retry replaces only the owned outputs; there are no versions, reconciliation jobs or additional coordinating workflows.

The owner-scoped endpoint reads one split count, at most twenty sections and three leaders per section, and at most one selected effort. It resolves current titles only for these bounded references and uses a repeatable-read snapshot. Missing aggregate publication, completed empty history, selected effort still processing and selected effort without usable split data remain distinct. The UI selects the first explicitly chosen effort, or the fastest analyzable effort by default. Shared map controls, geometry interpolation, cards and data grids support section selection across the map, available-time chart and table. UI geometry clipping is display work; timing and performance differences are saved DAG outputs.

## Configured-zone training load

The existing heart-rate-zone stage now settles before activity load publication, independently of optional maps, charts and climbs. Matching runs alongside it. Failed zone generation records zone and load failures and cannot publish a fallback as though configured data were unavailable. Completed unavailable zones retain the existing summary-HR or duration-only estimate. Aggregate fitness history still publishes once per enclosing import, backfill or explicit rebuild.

Load prefers moving duration, then native timer duration, then elapsed duration. Bike's zone intensity coefficients are 0.55, 0.65, 0.75, 0.85 and 0.95; their duration-weighted average is squared and scaled by 100 points per hour. Fractional seconds remain intact. This is still an estimate, identified by the saved heart-rate-zones method. Fitness/fatigue retain their 42/7-day recurrence.

The zone producer uses full observations once and saves the whole-recording distribution plus separate zero-based native-session distributions. A session_no of -1 identifies the whole recording. Activity detail reads only that distribution. Multisport load uses only each cycling leg's own duration and zones, never another sport's intensity. Conflicting native bounds cannot supply zone evidence; existing summary estimates remain available. Saved applied thresholds remain authoritative until explicit analysis rebuilding. Load publication reads saved distributions under the existing recording/selection lock and never rereads samples or original files.

No API shape or generated contract changes are needed. Unit/workflow fixtures and isolated SQL cases have been added but are not executed under the current no-check instruction. Existing history requires explicit analysis rebuilding to refresh zone facts and loads; serving requests do not repair it.

## Segment export

The shared segment action menu exposes Bike's Download segment action on both the list and detail page. On demand, the generated query client fetches the existing owner-authorized fixed segment-route endpoint. GPX serialization preserves saved point order, coordinate/elevation precision and genuine zero elevations, omits missing elevation and introduces no timestamps or sensor readings. XML text is escaped, filenames use the segment ID, and browser object URLs are released after download. Invalid or incomplete geometry and failed reads display a retryable error instead of downloading a partial file. No API, schema, workflow or matching changes are required. Segment creation uses the bounded source-point selection described below; display-reduced activity geometry is not authoritative input.

## Creating a segment from an activity

The activity actions menu opens Bike's segment builder layout. A source endpoint reads one saved continuous part at a time, using existing route-part counts and accepted normalized samples; it does not parse files or rebuild analysis. Reads use a repeatable-read snapshot and owner/selected-recording checks. Point windows are bounded by the existing full-route display limit; oversized parts are explicitly unavailable. Multipart navigation never joins disconnected points. The UI selects exact source sample boundaries with sliders and one-point arrows, preserves the camera while changing the crop, and uses shared map controls, cards, pagination and error presentation. Display distance respects saved progress continuity and labels estimated values.

Creation supplies the displayed recording ID/checksum, continuous part and inclusive sample bounds. The server rejects a changed selection, absent endpoints, cross-part ranges and invalid titles. It reads the chosen native points in one snapshot, serializes deterministic GPX with optional elevations and source identity, and passes it through the existing decoder, retained-original storage and segment publication. No timestamps or sensor readings are invented. The saved definition and builder origin commit together. Identical crop/source/title bytes reuse the existing source hash and retry behavior; matching remains the existing segment workflow with one enclosing aggregate publication.

The accepted source snapshot remains the creation input if a concurrent activity replacement happens after the crop read; immutable originals are retained and the exact origin is stored. Creation does not silently switch to the newer source. GET performs no matching, normalization, timing or grade calculations. Reopening and replacing existing builder-created definitions remains a separate outstanding slice; creation does not mutate another segment. Tests and SQL fixtures are written but unexecuted at the user's request.
