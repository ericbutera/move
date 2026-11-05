# Strava summary-only CSV acceptance

Rows without Filename now become retained summary sources in the existing archive import DAG. One provider-owned CSV reader serves archive metadata and summary decoding. The retained source contains the exact original header and record bytes, including quoting, line endings and any BOM. Its hash identifies the input; metadata links the provider activity ID, catalog path and retained ZIP hash. The complete ZIP remains retained too. No workflow, version counter or reconciliation mechanism was added.

The adapter accepts exactly one summary row, the inspected UTC Activity Date format and SI metrics following Filename. Duplicate display-distance columns are ignored. Elapsed, moving and timer remain distinct. Zero is preserved; absent metrics remain absent. Explicit averages and totals retain `strava/archive` provenance; calories use the shared kilocalorie-to-joule conversion. No observations, route, laps, events, local timezone or offset are fabricated. Malformed summaries fail as individual entries in the existing report. Manual uploads and generic archive-original discovery still exclude CSV.

## Verification

The normal documentation and generated-contract hooks passed. After correcting style and error-comparison diagnostics, the affected Go hook passed formatting, lint with zero issues and the full mocked unit suite. The separate full SQL suite passed on the committed PostgreSQL/PostGIS container with a 512 MiB RAM filesystem. SQL fixtures verify saved stage/API round trips, empty routes and stable retries; unit execution never enables database tests.

On 2026-11-05, the owner's read-only Strava export supplied its five rows without Filename. A private subset ZIP kept the exact original header and those exact records. It was uploaded through authenticated tus into an isolated Compose stack using the real API, workers, Temporal and RAM-backed PostgreSQL. The primary local stack and private archive were unchanged. Private source rows, generated ZIP, tokens and detailed comparisons remained outside Git.

- All five activities completed: five processed, zero failed, zero skipped.
- Native date, elapsed, moving, distance, ascent and average-speed values matched saved API values, including real zeros and absent ascent. Declared elapsed determined each end bound. The export's UTC date convention was independently checked against both app-upload original timestamps.
- All five retained CSV sources matched the exact header-plus-record bytes and SHA-256; metadata retained the provider identity and archive relation.
- Signals, matches, effort views and laps completed empty. Climbs and heart-rate zones reported unavailable with absent supporting observations. Routes were empty; no GPS or sensor samples were invented.
- Temporal history showed five imports, one enclosing finalizer and one `fitness.publish-days` Activity, with zero Activity or workflow-task failures in the initial run.
- Retained-source replay completed all five again with unchanged recording IDs, source hashes and normalized checksums, still only five recordings. Saved detail, analysis and route reads worked with both workers stopped.

This is native acceptance of the five metadata-only rows, not a full-history run or a new browser/UI-parity claim. App-upload JSON has its [separate native acceptance](strava-app-upload-acceptance.md). Garmin summary association and multisession inputs remain separate checklist slices.
