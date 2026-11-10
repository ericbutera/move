# Activity reports

Reports is a main navigation menu and a shared report workspace with Summary, Average Heart Rate, Max Heart Rate, Total Activity Time, Total Distance, Cycling Activities and Total Ascent. Each destination has a stable URL under `/reports`. The report catalog drives both navigation and the shared presentation.

## Data contract

Reports read the authenticated owner's active activities and selected completed recording summaries through Ent. They never inspect originals, observations, processing files or other users' activities. User-edited activity types and titles win. Missing, stale or mismatched selected recordings produce an explicit error; reports do not quietly omit them or repair data during a read. No new producer, backfill, schema change or production data mutation is needed for these metrics.

Server-side report calculations combine saved metrics. They do not reconstruct native totals or invent missing sensor values. Missing metrics stay null and have an explicit known-activity count. Recorded zero is a known value. A partial total is accompanied by its coverage; an all-missing total is unavailable. Average distance divides known distance by the count of activities with distance, never by activities missing distance. Average HR is the arithmetic mean of saved activity average HR values, with equal activity weights. It is explicitly not a time-weighted or sample-weighted estimate. Max HR is the highest saved activity maximum. Ascent is recorded gain, without a new elevation correction.

Moving, timer and elapsed durations are separate choices, defaulting to moving time to match the yearly summary. Missing time never falls back to another basis. Cycling Activities counts all canonical cycling types, including generic, indoor and virtual rides, intersected with any selected activity types. Generic rides are not inferred to be mountain bike rides.

## Shared controls and outputs

Reports reuse the shared grid filter toolbar, DaisyUI field styling and card header. CSV export is an accessible icon button in the header action area. Report definitions, date semantics, export units, missing-value rules and metric coverage are available through the shared help icons rather than explanatory paragraphs.

The common workspace owns date presets (7 days, 4 weeks, 6 months, 1 year, all time and custom dates), previous/next equal-length date ranges, activity type multi-selection, daily/monthly/yearly graph grouping, time basis, Search/Clear, bar/line graph selection, metric coverage, tables and CSV download. Edits apply only on Search; export and data always use the same applied filters. Date bounds are inclusive local calendar dates in the browser's IANA timezone, sent explicitly to the API. Calendar boundaries account for DST. Summary always groups its table by year and defaults to all time; its graph defaults to yearly distance. Other reports default to one year and monthly graphs.

Graphs group by period and activity type. Additive metrics use stacked bars; heart-rate bars remain separate. Line charts preserve missing-value gaps. Empty periods are zero for totals/counts and unavailable for heart rate. Summary shows activities, distance, average distance per activity, ascent and selected duration for each year. Other reports show the selected metric and a numbered activity grid with detail links. Values are formatted using account unit preferences; no aggregation takes place in the browser.

Undated activities are counted separately and excluded from dated totals and grids. A date-filtered report naturally excludes them. Reports and exports reject selections above 20,000 activities or 366 graph periods rather than truncating results. Grid pagination occurs only after complete-selection aggregation. CSV exports all selected rows, independently of the visible page, with explicit SI unit headers, timezone, time basis and blank missing values. Summary exports its complete yearly table with metric coverage. Activity names are CSV-escaped and protected against spreadsheet formula interpretation. Authenticated JSON and CSV endpoints send `Cache-Control: no-store`.

## Extension

Add a report definition to the shared catalog and its server-side metric mapping; reuse the report routes, filters, graph, coverage, grid and exporter. Any metric requiring a new saved input must first gain an ingestion producer and schema contract. Do not replace that prerequisite with report-time source parsing or a plausible-looking estimate.

## Report layout

The filter toolbar uses three equal columns at desktop widths: date range with its previous/next controls, From, and Through on the first row; activity types, graph grouping, and activity time on the second. Search/Clear occupy a separate right-aligned footer. Narrow screens stack the same fields without changing their order. Summary metrics share label and value row tracks so wrapped labels do not shift neighboring values. The activity-type legend occupies a single row outside the plot, with horizontal scrolling when necessary; individual labels never wrap or reduce the plot height.
