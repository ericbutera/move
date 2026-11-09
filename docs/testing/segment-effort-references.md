# Historical segment effort references

The owner supplied five Strava leaderboard tables on November 9, 2026 and requested durable references plus a unit-test foundation before the broader matcher rewrite. [The corpus](../../data/segment-effort-references.json) preserves all **246 positive effort rows**. Every row is required to match eventually, including historical trail reroutes; these are not snapshots of whatever the current matcher returns.

| Segment                 | Required efforts | Linked native source windows |
| ----------------------- | ---------------: | ---------------------------: |
| -g                      |               43 |                            4 |
| Jam Sesh                |               69 |                            2 |
| southerly grinder grail |               30 |                            0 |
| Saplings 2.0            |               37 |                            0 |
| F-BOMB OUT              |               67 |                            1 |
| Total                   |              246 |                            7 |

F-BOMB OUT is explicitly marked critical. Dates span November 10, 2018 through August 29, 2026. A course keeps one segment identity and one all-time leaderboard across trail maintenance, reroutes, GPS drift and changes in recording devices. The original GPX remains retained provenance rather than an exact-path eligibility requirement. The matcher rewrite is tracked as **ING-33** in [TODO](../TODO.md).

## Preserved table fields

The athlete ID/name is stored once because every row names the same athlete. Each segment retains its supplied title, an internal reference key, a required-match flag, the critical flag and an existing definition-fixture link when available. Each row retains the supplied competition rank, Strava activity ID, displayed local date, speed in mph, heart rate in bpm, power in watts and elapsed time in integral seconds. Sensor dashes become null, rather than zero. The original activity link is https://www.strava.com/activities/ followed by the activity ID; the athlete link is https://www.strava.com/athletes/ followed by the athlete ID. Copied svg fragments and HTML spacing are presentation artifacts, not source values.

An effort is a row, not a unique activity or date. The two -g efforts from activity 19755555392 remain separate at 96 and 115 seconds, with different ranks, heart rates and source windows. Ties retain competition ranks. The same activity can supply different segment efforts and sensor values. Do not deduplicate by activity ID, date, rank or duration. Absence from one of these supplied tables is not a negative example.

The reported heart rate and power retain their table values without claiming that those columns are a particular native average or maximum. Strava time is a reference measurement. Move continues to calculate elapsed time from its own selected recording samples; do not rescale time or copy the provider's duration into calculated efforts. Differences require reviewed source windows, not a blanket tolerance that hides timing errors.

## Executable unit coverage

[The fixture loader](../../internal/testutil/fixtures/effort_references.go) reads the corpus independently of current matching output. [Corpus tests](../../internal/testutil/fixtures/effort_references_test.go) pin the five segment totals, all 246 rows, seven native links, required-match and critical flags, competition ordering/ties, valid activity IDs/dates, repeated attempts and nullable segment-specific sensors.

[Native-window tests](../../internal/segment/owner_effort_reference_test.go) use the existing retained-source loader and shared observation adapter. Each of the seven reviewed links is checked against an existing ride's byte/hash manifest, sample bounds, recorded local date, accepted GPS endpoints and native duration. These links are:

- -g: chickenleg's 6526–6641 (115 seconds) and 16762–16858 (96 seconds), Full_stop's 2337–2455 (118 seconds), and City Climbing's 2636–2759 (123 seconds).
- Jam Sesh: unmarked_01's 4071–4375 (304 seconds) and unmarked_02's 4759–5173 (414 seconds).
- F-BOMB OUT: unmarked_01's 3279–3746 (467 seconds). A separate test also executes the production matcher for this already-supported critical effort.

Run the normal Docker `mise run check` entry point; the existing Go hook runs these unit tests through `go test ./...`. The hook's file selection includes the reference JSON, so future table edits cannot bypass its owning Go checks. No database, live Strava call, production data export or new private ride original is needed.

**Passing these foundation tests does not establish that all 246 efforts match.** Seven native links establish source-window facts; only the explicit F-BOMB OUT case additionally checks current matcher eligibility. The other 239 table-only references still need replay inputs before they can become native matcher cases. This change contains no skipped tests, expected-failure substitutions, matcher rewrite, production repair or deployment.

## Matcher acceptance still required

The source-backed follow-up must reconcile the old strict regression matrix with this external positive corpus. In particular, unmarked_01 / Jam Sesh is the owner's 5:04 personal best, even though the current strict matrix records an empty match. That empty result is a known product failure, not a negative acceptance example.

The rewrite must recognize historical course coverage and bounded departures while retaining direction, full-course traversal, repeated efforts and reviewed shortcut/parallel-trail negatives. Evaluate actual GPS evidence separately from estimated distance, progress resets and pauses. A universal 120% distance ceiling or a single point outside a 50 m alignment corridor cannot itself define whether the historical course was completed. Keep saved samples, source windows, original geometry, stable activity/segment identities and all-time standings intact.

Use the full corpus across segments, years and devices to evaluate recognition and timing separately. Obtain explicit negative evidence; do not manufacture negatives from missing leaderboard rows. Only source-backed matcher tests and explicit saved-history replay can close ING-33. The fixed-table reader and its passing unit tests cannot close that acceptance item.
