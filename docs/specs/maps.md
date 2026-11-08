# Maps

## Shared rendering

- Interactive activity, segment, race and heatmap maps use MapLibre/WebGL in the browser.
- Shared defaults: Route light basemap, Fiord dark basemap, blue routes and white casing.
- Saved multipart routes preserve GPS gaps; readers never join disconnected parts or decode original files.
- [Activity ingestion](activity-ingestion.md#bounded-route-display) owns saved display geometry and its limits.

## Activity previews

- Import workers send saved route parts to the dedicated [Chromium snapshot worker](../../services/map-renderer/README.md).
- Light/dark PNG previews are saved against the owner, activity and selected recording/checksum.
- Normal ingestion reuses complete matching previews; explicit map rebuilds render replacements.
- API reads serve authorized saved images; unavailable routes/previews have explicit states.

## Heatmap today

- Preparation saves eligible per-activity routes in Web Mercator, plus geographic bounds and filter facts.
- Known indoor, virtual and non-cycling activities are excluded; disconnected route parts remain separate.
- Each tile request filters saved contributions by owner, sport and activity start time, then simplifies and clips geometry.
- The Go CPU renderer counts each activity once per pixel, regardless of repeated laps or sample density.
- Colored route strokes shrink with tile zoom: 1px at zoom 12 and below, 1.5px at zoom 14, 2px at zoom 16 and 2.5px at zoom 18 and above. Casing remains 1px on each side; clipping includes the matching stroke and soft-edge width.
- Subpixel edge coverage, reusable buffers and a 32-level coverage palette produce smooth transparent 512px PNG tiles.
- Shared casing stays beneath all colored coverage, including crossings and tile seams.
- The browser overlays tiles above basemap labels. Single-color palettes use MapLibre color transforms; Red heat requests baked density colors from dark red for rare paths through red, orange and pale yellow to near-white for the busiest paths, with dark red casing.
- Route emphasis preserves the original frequency bands by default and blends toward equal visibility or less-ridden routes. Red heat uses the same intensity controls to blend or reverse its color ramp.
- Emphasis changes request new tiles. Metadata refreshes on navigation, window focus or the explicit Refresh action, without timer polling; successful manual refreshes show a toast.
- Toolbar menus open one at a time; the refresh icon retains an accessible label and busy state.
- A saved URL camera takes precedence; otherwise browser location is attempted with the local riding area as fallback.
- Tile responses currently use `private, no-store`; there is no persistent density-tile or rendered-tile cache.
- Requests exceeding 5,000 contributions fail explicitly instead of returning a truncated heatmap.
- [Saved contributions](../../internal/storage/heatmaps/repository.go), [tile reads](../../internal/storage/heatmaps/tile.go) and [raster composition](../../internal/heatmap/raster.go) own the current pipeline.

## Scaling plan — proposed

- Cache finished tiles first; include owner, filters, coordinates, source-data identity and baked rendering settings in cache keys.
- Coalesce identical cache misses and cap rendering concurrency so cold caches cannot overwhelm PostgreSQL.
- Prepare compressed density counts and coverage in background workers; keep numeric data separate from final PNGs.
- Reuse the existing import/rebuild workflows; combine work for tiles touched repeatedly during bulk imports.
- Rebuild affected old/new route footprints after imports, edits, replacements and deletions; publish completed outputs atomically.
- Precompute common views and occupied zoom ranges; generate uncommon views on demand instead of every possible combination.
- Combine disjoint time buckets for date filters; resolve partial buckets from saved contributions.
- Consider a custom browser shader for density-to-opacity mapping so emphasis changes reuse downloaded tiles.
- Store reusable tile objects behind authorized caching/CDN delivery; partition data and workers as traffic requires.
- Public global heatmaps could share tiles across viewers; personal heatmaps remain owner-scoped and favor selective prewarming.
- Consider GPU batch rendering only after measuring remaining worker bottlenecks.

## Scaling constraints

- Preserve per-activity deduplication at each zoom; summing child-tile counts can overcount the same ride.
- Retain enough contribution/source information to rebuild after deletion; maximum coverage masks cannot simply be subtracted.
- Derive output identity from concrete saved inputs; prevent stale jobs from publishing over changed selections.
- Keep private cache objects access-controlled; changing HTTP cache headers alone does not establish safe shared caching.
- Measure database work, render/PNG time, tile size, cache misses and queue latency with realistic traffic.
- Use `mise run benchmark:heatmap` inside Docker for repeatable sparse, dense and detailed renderer measurements.
